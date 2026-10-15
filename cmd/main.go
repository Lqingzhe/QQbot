package main

import (
	"demo/internal/config"
	"demo/internal/handler"
	"demo/internal/service"
	newlog "demo/pkg/log"
	"fmt"
	"os"
	"os/signal"
)

/*
func main() {
	newlog.SetDebugModel()

	Config := config.GetConfig()
	logger := newlog.InitLog("QQbot", Config.Global.DeviceID)
	Service := service.NewService(logger)
	newlog.SetLabel("通过配置文件配置access_token字段")
	Handler, err := handler.NewWebsocket("ws://127.0.0.1:3001?access_token=token", logger, Service)
	if err != nil {
		logger.LogInitFatal(err, "handler create fail")
	}
	Service.Run(Config)
	Handler.Run()

}
*/

func main() {
	newlog.SetDebugModel()

	cfg := config.GetConfig()
	logger := newlog.InitLog("QQbot", cfg.Global.DeviceID)

	operator := service.SetOperatorHub(nil, 0)
	svc := service.NewService(cfg, operator)
	svc.Run(cfg)

	url := fmt.Sprintf("ws://127.0.0.1:%d?access_token=token", cfg.Api.ListenerPort)
	handler, err := handler.NewWebsocket(url, logger, svc)
	if err != nil {
		logger.LogInitFatal(err, "handler create fail")
	}

	svc.SetSendCh(handler.SendCh)

	go handler.Run()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	<-sigCh
	handler.Close()
}
