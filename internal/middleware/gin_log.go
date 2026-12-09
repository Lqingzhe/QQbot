package middleware

import (
	"time"

	"uuid"

	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/gin-gonic/gin"
)

func Log(rawLogger newlog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		beginTime := time.Now()
		trace := uuid.NewV7().String()

		logger := rawLogger.AddTraceID(trace).AddIp(c.ClientIP())
		path := c.FullPath()
		if path == "" {
			logger = logger.AddOperation("访问根路径")
		} else {
			logger = logger.AddOperation("访问: " + path)
		}
		c.Set("logger", logger)
		c.Set("trace_id", trace)

		c.Next()
		logger = c.MustGet("logger").(newlog.Logger)

		logger.AddLatencyAndTime(beginTime).Log()
	}
}
