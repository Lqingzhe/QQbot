package api

import (
	"qqbot/internal/middleware"
	"qqbot/internal/model"

	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/gin-gonic/gin"
)

type Config struct {
	config *model.Config
	logger newlog.Logger
}

func NewConfig(logger newlog.Logger) *Config {
	return &Config{
		logger: logger,
	}
}
func (c *Config) Run() {

	g := gin.New()
	g.Use(gin.Recovery(), middleware.Cors(), middleware.Log())

}
