package main

import (
	"fmt"
	"log"
	"qqbot/internal/agent"
	"qqbot/internal/agent/chatllm"
	"qqbot/internal/agent/embedding"
	"qqbot/internal/agent/isrepeat"
	"qqbot/internal/agent/memory"
	"qqbot/internal/config"
	"qqbot/internal/dao"
	"qqbot/internal/handler"
	"qqbot/internal/plug"
	"qqbot/internal/service"
	"qqbot/internal/service/handlemessage"
	"time"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/bwmarrin/snowflake"
)

//	func main() {
//		// 1. 连接 NapCat 的正向 WS 服务端
//		conn, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:3001?access_token=token", nil)
//		if err != nil {
//			log.Fatal("连接失败:", err)
//		}
//		defer conn.Close()
//
//		// 2. 发消息的辅助函数
//		send := func(action string, params map[string]interface{}) {
//			req := map[string]interface{}{
//				"action": action,
//				"params": params,
//				"echo":   "req-1", // 用于匹配响应
//			}
//			data, _ := json.Marshal(req)
//			conn.WriteMessage(websocket.TextMessage, data)
//		}
//
//		// 3. 开一个协程持续读消息
//		go func() {
//			for {
//				messagetype, msg, err := conn.ReadMessage()
//				if err != nil {
//					log.Println("读取结束:", err)
//					return
//				}
//
//				// 先解析出 post_type，判断是事件还是 API 响应
//				var raw map[string]any
//				json.Unmarshal(msg, &raw)
//				fmt.Println("messagetype:", messagetype)
//				fmt.Println("raw message1: ", raw)
//				var resp model.OneBotResp
//				json.Unmarshal(msg, &resp)
//				fmt.Println("resp2: ", resp)
//				// API 响应（含 echo 字段）
//				if echo, ok := raw["echo"].(string); ok {
//					fmt.Printf("[API响应]3 echo=%s status=%v\n", echo, raw["status"])
//					continue
//				}
//
//				// 事件推送（含 post_type 字段）
//				if postType, ok := raw["post_type"].(string); ok {
//					fmt.Printf("[事件]4 post_type=%s\n", postType)
//
//					// 如果是私聊消息，回复一句话
//					if postType == "message" {
//						if msgType, _ := raw["message_type"].(string); msgType == "private" {
//							userID := int64(raw["user_id"].(float64))
//							fmt.Printf("  5收到私聊消息，来自 %d，内容: %v\n", userID, raw["raw_message"])
//							send("send_private_msg", map[string]any{
//								"user_id": userID,
//								"message": "Hello from Go!",
//							})
//						}
//					}
//				}
//			}
//		}()
//
//		// 4. 主动调用一次 API 测试（获取登录信息）
//		send("get_login_info", map[string]any{})
//
//		// 5. 阻塞主协程
//		fmt.Scanln()
//		fmt.Println("退出")
//	}
func main() {
	newlog.SetDebugModel()

	Config, err := config.GetConfig("./config.yaml")
	if err != nil {
		log.Fatalln("Read Config Error: ", err.Error())
	}

	logger := newlog.InitLog("QQbot", Config.Global.DeviceID)

	defer func() {
		sleepTime := 3 * time.Second
		for {
			err2 := config.SetConfig(Config, "./config.yaml")
			if err2 != nil {
				logger.AddError(err2, newerror.CodeInternalError).AddOperation("Set Config").AddLevel(newerror.LevelError).Log()
				time.Sleep(sleepTime)
				if sleepTime < 5*time.Minute {
					sleepTime += 10 * time.Second
				}
			}
			break
		}
	}()

	snowflakeNode, err := snowflake.NewNode(0)
	if err != nil {
		logger.LogInitFatal(err, "snowflakeNode create fail")
	} else {
		logger.LogInitInfo("snowflakeNode create success")
	}

	dbContext, err := dao.NewDBContext(Config)
	if err != nil {
		logger.LogInitFatal(err, "dbContext create fail")
	} else {
		logger.LogInitInfo("dbContext create success")
	}

	eventOperatorHub, scheduleTask, agentTool, err := plug.RegisterPlug(Config, dbContext, logger)
	if err != nil {
		logger.LogInitFatal(err, "plug register failed")
	} else {
		logger.LogInitInfo("plug register success")
	}

	chatLLM, err := chatllm.NewLLM(Config, logger, agentTool)
	if err != nil {
		logger.LogInitFatal(err, "chatLLM create fail")
	} else {
		logger.LogInitInfo("chatLLM create success")
	}

	embeddingModel, err := embedding.NewEmbeddingModel(Config)
	if err != nil {
		logger.LogInitFatal(err, "embedding create fail")
	} else {
		logger.LogInitInfo("embedding create success")
	}

	memoryManager, err := memory.NewMemoryManager(Config, logger, dbContext)
	if err != nil {
		logger.LogInitFatal(err, "memoryManager create fail")
	} else {
		logger.LogInitInfo("memoryManager create success")
	}

	judgeRepeat, err := isrepeat.NewRepeatModel(Config)
	if err != nil {
		logger.LogInitFatal(err, "isRepeatModel create fail")
	} else {
		logger.LogInitInfo("isRepeatModel create success")
	}
	Agent := agent.NewAgent(Config, logger, dbContext, snowflakeNode, chatLLM, embeddingModel, memoryManager, judgeRepeat)
	eventOperator, err := handlemessage.NewEventOperator(eventOperatorHub, dbContext, logger, Config, Agent)
	if err != nil {
		logger.LogInitFatal(err, "handlemessage create fail")
	} else {
		logger.LogInitInfo("handlemessage create success")
	}

	Service := service.NewService(Config, eventOperator, scheduleTask, Agent)

	Handler, err := handler.NewWebsocket(Config, logger, Service)
	if err != nil {
		logger.LogInitFatal(err, "handler create fail")
	} else {
		logger.LogInitInfo("handler create success")
	}

	Service.Run(Config, logger)
	Handler.Run()

	fmt.Scanln() //回车触发优雅退出

}
