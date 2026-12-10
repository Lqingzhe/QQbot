package main

import (
	"context"
	"fmt"
	"log"
	"qqbot/internal/agent"
	"qqbot/internal/agent/chatllm"
	"qqbot/internal/agent/embedding"
	"qqbot/internal/agent/isrepeat"
	"qqbot/internal/agent/memory"
	"qqbot/internal/api"
	"qqbot/internal/config"
	"qqbot/internal/dao"
	"qqbot/internal/handler"
	"qqbot/internal/handler/ginhandler"
	"qqbot/internal/model"
	"qqbot/internal/plug"
	"qqbot/internal/service/qqbotservice"
	"qqbot/internal/service/qqbotservice/handlemessage"
	"time"

	"github.com/Lqingzhe/go-common-tool/closer"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/bwmarrin/snowflake"
)

func main() {
	newlog.SetDebugModel()

	Closer := closer.NewManager()

	ctx, cancel := context.WithCancel(context.Background())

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

	eventOperatorHub, scheduleTask, messageFilter, agentTool, err := plug.RegisterPlug(Config, dbContext, logger)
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

	messageSendCh := make(chan model.WebsocketMessage, Config.Handler.MessageCacheLength)

	eventOperator, err := handlemessage.NewEventOperator(eventOperatorHub, messageFilter, dbContext, logger, Config, Closer, messageSendCh, Agent)
	if err != nil {
		logger.LogInitFatal(err, "handlemessage create fail")
	} else {
		logger.LogInitInfo("handlemessage create success")
	}

	Service := qqbotservice.NewService(Config, Closer, eventOperator, scheduleTask, Agent, messageSendCh)
	WebManager := ginhandler.NewControl(Config, Closer, Service)

	Handler, err := handler.NewWebsocket(Config, Closer, logger, Service, messageSendCh)
	if err != nil {
		logger.LogInitFatal(err, "handler create fail")
	} else {
		logger.LogInitInfo("handler create success")
	}

	WebControlApi := api.NewWebControl(Config, Closer, logger)

	go Service.Run(ctx, Config, logger)
	go Handler.Run(ctx)
	go WebControlApi.Run(ctx, WebManager)

	go func() {
		fmt.Scanln()
		Closer.Close()
	}() //依旧通过终端的换行触发退出

	Closer.WaitAll(cancel)

}
