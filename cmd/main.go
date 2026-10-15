package main

import (
	"context"
	"demo/internal/config"
	"demo/internal/model"
	"demo/internal/service"
	newlog "demo/pkg/log"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"

	"github.com/gorilla/websocket"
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

type MessageSender struct {
	conn   *websocket.Conn
	sendCh chan model.Message
	mu     sync.Mutex
}

func NewMessageSender(conn *websocket.Conn) *MessageSender {
	return &MessageSender{
		conn:   conn,
		sendCh: make(chan model.Message, 100),
	}
}

func (s *MessageSender) SendCh() chan model.Message {
	return s.sendCh
}

func (s *MessageSender) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-s.sendCh:
			s.mu.Lock()
			err := s.conn.WriteMessage(msg.MessageType, msg.Message)
			s.mu.Unlock()
			if err != nil {
				log.Printf("Failed to send message: %v", err)
			}
		}
	}
}

func main() {
	newlog.SetDebugModel()

	cfg := config.GetConfig()
	logger := newlog.InitLog("QQbot", cfg.Global.DeviceID)

	url := fmt.Sprintf("ws://127.0.0.1:%d?access_token=token", cfg.Api.ListenerPort)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		logger.LogInitFatal(err, "websocket connect fail")
	}
	defer conn.Close()

	sender := NewMessageSender(conn)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		sender.Run(ctx)
	}()

	operator := service.SetOperatorHub(sender.SendCh(), 0)

	svc := service.NewService(cfg, operator)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-svc.GetLogCh():
				msg.Log()
			}
		}
	}()

	go func() {
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Printf("Read error: %v", err)
				cancel()
				return
			}

			var oneBotResp model.OneBotResp
			if err := json.Unmarshal(message, &oneBotResp); err != nil {
				log.Printf("Unmarshal error: %v", err)
				continue
			}

			if oneBotResp.Echo != "" || oneBotResp.Status != "" {
				continue
			}

			traceID := "trace-" + fmt.Sprintf("%d", oneBotResp.Time)
			_ = context.WithValue(ctx, "trace_id", traceID)
			svc.DistributeMessage(logger, traceID, &oneBotResp)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	<-sigCh

	cancel()
	wg.Wait()
	log.Println("Shutdown complete")
}
