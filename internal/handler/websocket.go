package handler

import (
	"context"
	"errors"
	"fmt"
	"qqbot/internal/middleware"
	"qqbot/internal/model"
	"qqbot/internal/service/qqbotservice"
	"time"
	"uuid"

	"github.com/Lqingzhe/go-common-tool/closer"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/gorilla/websocket"
)

type Websocket struct {
	logger  newlog.Logger
	Closer  *closer.Manager
	conn    *websocket.Conn
	cancel  context.CancelFunc
	SendCh  chan model.WebsocketMessage
	service *qqbotservice.Service
}

func NewWebsocket(Config *model.Config, Closer *closer.Manager, logger newlog.Logger, Service *qqbotservice.Service, SendCh chan model.WebsocketMessage) (newHandler *Websocket, err error) {
	URL := "ws://" + Config.Handler.Websocket.Host + ":" + Config.Handler.Websocket.Port + "?access_token=" + Config.Handler.Websocket.Token
	conn, resp, err := websocket.DefaultDialer.Dial(URL, nil)
	if err != nil {
		if resp != nil {
			err = newerror.MakeError(newerror.CodeWebSocketUpgradeFailed, err, newerror.LevelError).SetHttpError(resp.StatusCode, "websocket dial error")
			resp.Body.Close()
			return nil, err
		}
		return nil, newerror.MakeError(newerror.CodeWebSocketUpgradeFailed, err, newerror.LevelError).SetHttpError(-1, "tcp connect error")
	}
	return &Websocket{
		logger:  logger,
		Closer:  Closer,
		conn:    conn,
		SendCh:  SendCh,
		service: Service,
	}, nil
}

//	func (h *Websocket) SendCloseMessage() error {
//		err := h.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
//		if err != nil {
//
//		}
//	}
func (h *Websocket) Close() error {
	if h.cancel != nil {
		h.cancel()
	}
	return h.conn.Close()
}
func (h *Websocket) Run(ctx context.Context) {
	if h.conn == nil {
		h.logger.AddOperation("handler websocket").
			AddError(errors.New("connect is nil"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
		h.Closer.Close()
		return
	}
	if h.service == nil {
		h.logger.AddOperation("handler websocket").
			AddError(errors.New("service is nil"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
		h.Closer.Close()
		return
	}
	if h.SendCh == nil {
		h.logger.AddOperation("handler websocket").
			AddError(errors.New("sendCh is nil"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
		h.Closer.Close()
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	h.cancel = cancel
	defer cancel()
	errCh := make(chan error, 100)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case logger := <-h.service.GetLogCh():
				middleware.WebEndLog(logger)
			}
		}
	}()
	go func() {
		var err error
		for {
			select {
			case <-ctx.Done():
				return
			case err = <-errCh:
				err2 := newerror.TranslateError(err)
				h.logger.AddOperation("handler websocket").
					AddLevel(err2.LogLevel).
					AddError(err2, err2.StatusCode).
					Log()
			}
		}
	}()
	h.Closer.Add()
	go h.Write(ctx, errCh)
	h.Closer.Add()
	go h.Read(ctx, errCh)
	<-h.Closer.Wait()
}
func (h *Websocket) Write(ctx context.Context, errCh chan error) {
	defer h.Closer.Done()
	defer func() {
		time.Sleep(time.Second)
		h.Close()
	}()
	defer h.logger.AddOperation("handler websocket write exit").AddLevel(newerror.LevelInfo).Log()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("handler websocket write exit")
			for {
				select {
				case msg := <-h.SendCh:
					err := h.conn.WriteMessage(msg.MessageType, msg.Message)
					if err != nil {
						errCh <- newerror.MakeError(newerror.CodeWebSocketWriteError, err, newerror.LevelError)
						return
					}
				default:
					time.Sleep(time.Millisecond * 500)
					if len(h.SendCh) == 0 {
						return
					}
				}
			}
		case msg := <-h.SendCh:
			err := h.conn.WriteMessage(msg.MessageType, msg.Message)
			if err != nil {
				errCh <- newerror.MakeError(newerror.CodeWebSocketWriteError, err, newerror.LevelError)
				return
			}
		}
	}
}
func (h *Websocket) Read(ctx context.Context, errCh chan error) {
	defer h.Closer.Done()
	defer h.logger.AddOperation("handler websocket read exit").AddLevel(newerror.LevelInfo).Log()
	for {
		messageType, message, err := h.conn.ReadMessage()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				errCh <- newerror.MakeError(newerror.CodeWebSocketReadError, err, newerror.LevelError)
				return
			}
		}
		traceID := uuid.NewV7().String()
		if messageType == websocket.TextMessage {
			h.service.DistributeMessage(h.logger, traceID, message)
		}
		if messageType == websocket.BinaryMessage {
			errCh <- newerror.MakeError(newerror.CodeUnsupportedMedia, errors.New("recive binary message"), newerror.LevelInfo)
		}
	}
}
