package api

import (
	"context"
	"net/http"
	"qqbot/internal/middleware"
	"qqbot/internal/model"
	"qqbot/internal/service/webcontrol"
	"strconv"

	"github.com/Lqingzhe/go-common-tool/closer"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/gin-gonic/gin"
)

type WebControl struct {
	Config *model.Config
	logger newlog.Logger
	Closer *closer.Manager
}

func NewWebControl(Config *model.Config, Closer *closer.Manager, logger newlog.Logger) *WebControl {
	return &WebControl{
		Config: Config,
		Closer: Closer,
		logger: logger,
	}
}
func (c *WebControl) Run(ctx context.Context, webManager *webcontrol.Manager) {
	g := gin.New()
	gin.SetMode(gin.ReleaseMode)

	i := webManager

	g.Use(gin.Recovery(), middleware.Cors(), middleware.WithContext(ctx), middleware.Log(c.logger))
	g.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/api/help")
	})
	g.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code": newerror.CodeSuccess,
			"msg":  "pong",
			"data": gin.H{},
		})
	})

	{
		apiGroup := g.Group("/api")
		apiGroup.GET("/close", i.Close) //终止程序
		apiGroup.GET("/help", i.Help)   //获取路由表及对应功能
		{
			apiConfigGroup := apiGroup.Group("/config")
			apiConfigGroup.GET("/get-all")
			{
				apiConfigGlobalGroup := apiConfigGroup.Group("/global")
				apiConfigGlobalGroup.GET("/get", i.GlobalGet)
				apiConfigGlobalGroup.POST("/set-device-id", i.GlobalSetDeviceID)
				apiConfigGlobalGroup.POST("/set-login-token", i.GlobalSetLoginToken)
			}
			{
				apiConfigHandlerGroup := apiConfigGroup.Group("/handler")
				apiConfigHandlerGroup.GET("/get", i.HandlerGet)
				{
					apiConfigHandlerWebsocketGroup := apiConfigHandlerGroup.Group("/websocket")
					apiConfigHandlerWebsocketGroup.POST("/set-napcat-token", i.HandlerWebsocketSetNapcatToken)
				}
			}
			{
				apiConfigServiceGroup := apiConfigGroup.Group("/service")
				apiConfigServiceGroup.GET("/get", i.ServiceGet)
				apiConfigServiceGroup.POST("/set-self-qq", i.ServiceSetSelfQQ)
				apiConfigServiceGroup.POST("/set-manager-qq", i.ServiceSetManagerQQ)
				{
					apiConfigServiceReplyMessageGroup := apiConfigServiceGroup.Group("/reply-message-hub")
					apiConfigServiceReplyMessageGroup.GET("/get", i.ServiceGet)
					apiConfigServiceReplyMessageGroup.POST("/set-poke-message", i.ServiceReplySetPokeMessage)
					apiConfigServiceReplyMessageGroup.POST("/set-hello-message", i.ServiceReplySetHelloMessage)
					apiConfigServiceReplyMessageGroup.POST("/set-bye-message", i.ServiceReplySetByeMessage)
				}
				apiConfigServiceGroup.POST("/set-db-chose-vector-similar", i.ServiceSetDBChoseVectorSimilar)
			}
			{
				apiConfigDBGroup := apiConfigGroup.Group("/db")
				apiConfigDBGroup.GET("/get", i.DBGet)
				{
					apiConfigDBPgvectorGroup := apiConfigDBGroup.Group("/pgvector")
					apiConfigDBPgvectorGroup.GET("/get", i.DBPgGet)
					apiConfigDBPgvectorGroup.POST("/set-username", i.DBPgSetUsername)
					apiConfigDBPgvectorGroup.POST("/set-password", i.DBPgSetPassword)
					apiConfigDBPgvectorGroup.POST("/set-host", i.DBPgSetHost)
					apiConfigDBPgvectorGroup.POST("/set-port", i.DBPgSetPort)
				}
				{
					apiConfigDBRedisGroup := apiConfigGroup.Group("/redis")
					apiConfigDBRedisGroup.GET("/get", i.DBRedisGet)
					apiConfigDBRedisGroup.POST("/set-host", i.DBRedisSetHost)
					apiConfigDBRedisGroup.POST("/set-port", i.DBRedisSetPort)
					apiConfigDBRedisGroup.POST("/set-password", i.DBRedisSetPassword)
				}
			}
			{
				apiConfigAgentGroup := apiConfigGroup.Group("/agent")
				apiConfigAgentGroup.GET("/get", i.AgentGet)
				{
					apiConfigAgentChatLLMGroup := apiConfigAgentGroup.Group("/chat-llm")
					apiConfigAgentChatLLMGroup.GET("/get", i.AgentChatLLMGet)
					apiConfigAgentChatLLMGroup.POST("/set-main-config", i.AgentChatLLMSetMainConfig)
					apiConfigAgentChatLLMGroup.POST("/set-spare-config", i.AgentChatLLMSetSpareConfig)
					apiConfigAgentChatLLMGroup.DELETE("/delete-spare-config", i.AgentChatLLMDeleteSpareConfig)
					apiConfigAgentChatLLMGroup.POST("/set-max-think-step", i.AgentChatLLMSetMaxThinkStep)
					apiConfigAgentChatLLMGroup.POST("/set-prompt", i.AgentChatLLMSetPrompt)
					apiConfigAgentChatLLMGroup.POST("/set-max-token-limit", i.AgentChatLLMMaxTokenLimit)
					apiConfigAgentChatLLMGroup.POST("/set-max-message-count", i.AgentChatLLMSetMaxMessageCount)
				}
				{
					apiConfigAgentEmbeddingGroup := apiConfigAgentGroup.Group("/embedding")
					apiConfigAgentEmbeddingGroup.GET("/get", i.AgentEmbeddingGet)
					apiConfigAgentEmbeddingGroup.POST("/set-config", i.AgentEmbeddingSetConfig)
				}
				{
					apiConfigAgentMemoryGroup := apiConfigAgentGroup.Group("/memory")
					apiConfigAgentMemoryGroup.GET("/get", i.AgentMemoryGet)
					apiConfigAgentMemoryGroup.POST("/set-main-config", i.AgentMemorySetMainConfig)
					apiConfigAgentMemoryGroup.POST("/set-spare-config", i.AgentMemorySetSpareConfig)
					apiConfigAgentMemoryGroup.DELETE("/delete-spare-config", i.AgentMemoryDeleteSpareConfig)
					apiConfigAgentMemoryGroup.POST("/set-compress-prompt", i.AgentMemorySetCompressPrompt)
					apiConfigAgentMemoryGroup.POST("/set-distill-prompt", i.AgentMemorySetDistillPrompt)
					apiConfigAgentMemoryGroup.POST("/set-deadline-choose-score", i.AgentMemorySetDeadlineChooseScore)
					apiConfigAgentMemoryGroup.POST("/set-timeout-score", i.AgentMemorySetTimeoutScore)
				}
				{
					apiConfigAgentRepeatGroup := apiConfigAgentGroup.Group("/repeat")
					apiConfigAgentRepeatGroup.GET("/get", i.AgentRepeatGet)
					apiConfigAgentRepeatGroup.POST("/set-main-config", i.AgentRepeatSetMainConfig)
					apiConfigAgentRepeatGroup.POST("/set-spare-config", i.AgentRepeatSetSpareConfig)
					apiConfigAgentRepeatGroup.DELETE("/delete-spare-config", i.AgentRepeatDeleteConfig)
					apiConfigAgentRepeatGroup.POST("/set-prompt", i.AgentRepeatSetPrompt)
					apiConfigAgentRepeatGroup.POST("/set-deadline-repeat-score", i.AgentRepeatSetDeadlineRepeatScore)
				}
			}
			{
				apiConfigResponserListGroup := apiConfigGroup.Group("/responser-list")
				apiConfigResponserListGroup.GET("/get", i.ResponserListGet)
				apiConfigResponserListGroup.POST("/add", i.ResponserListAdd)
				apiConfigResponserListGroup.POST("/delete", i.ResponserListDelete)
			}
		}
	}
	go g.Run(":" + strconv.FormatInt(c.Config.Api.ListenerPost, 10))
	<-c.Closer.Wait()
}
