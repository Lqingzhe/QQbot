package handler

import (
	"context"
	"errors"
	"fmt"
	"qqbot/internal/middleware"
	"qqbot/internal/model"
	"qqbot/internal/service"
	"uuid"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/bytedance/sonic"
	"github.com/gorilla/websocket"
)

type Websocket struct {
	logger  newlog.Logger
	conn    *websocket.Conn
	cancel  context.CancelFunc
	SendCh  chan model.WebsocketMessage
	service *service.Service
}

func NewWebsocket(URL string, logger newlog.Logger, Service *service.Service) (newHandler *Websocket, err error) {
	conn, resp, err := websocket.DefaultDialer.Dial(URL, nil)
	if err != nil {
		if resp != nil {
			err = newerror.MakeError(newerror.CodeWebSocketUpgradeFailed, err, newerror.LevelError).SetHttpError(resp.StatusCode, "websocket dial error")
			resp.Body.Close()
			return nil, err
		}
		return nil, newerror.MakeError(newerror.CodeWebSocketUpgradeFailed, err, newerror.LevelError).SetHttpError(-1, "tcp connect error")
	}
	newlog.SetLabel("Lack Config To limit Channel Capacity")
	ch := make(chan model.WebsocketMessage, 100)
	Service.SetSendCh(ch)
	return &Websocket{
		logger:  logger,
		conn:    conn,
		SendCh:  ch,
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
func (h *Websocket) Run() {
	if h.conn == nil {
		h.logger.AddOperation("handler websocket").
			AddError(errors.New("connect is nil"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
		return
	}
	if h.service == nil {
		h.logger.AddOperation("handler websocket").
			AddError(errors.New("service is nil"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
		return
	}
	if h.SendCh == nil {
		h.logger.AddOperation("handler websocket").
			AddError(errors.New("sendCh is nil"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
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
	go h.Write(ctx, errCh)
	go h.Read(ctx, errCh)
	fmt.Scanln()
}
func (h *Websocket) Write(ctx context.Context, errCh chan error) {
	defer h.logger.AddOperation("handler websocket write exit").AddLevel(newerror.LevelInfo).Log()
	defer h.service.SayBye(h.conn)
	h.service.SayHello(h.conn)
	for {
		select {
		case <-ctx.Done():
			return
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
	defer h.logger.AddOperation("handler websocket read exit").AddLevel(newerror.LevelInfo).Log()
	for {
		messageType, message, err := h.conn.ReadMessage()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				errCh <- newerror.MakeError(newerror.CodeWebSocketReadError, err, newerror.LevelError)
				h.Close()
				return
			}
		}
		var oneBotResp *model.OneBotResp
		if err = sonic.Unmarshal(message, &oneBotResp); err != nil {
			errCh <- newerror.MakeError(newerror.CodeInvalidJSON, fmt.Errorf("%w: %s", err, message), newerror.LevelError)
			continue
		}
		traceID := uuid.NewV7().String()
		logger := middleware.WebBeginLog(h.logger, traceID)
		if messageType == websocket.TextMessage {
			h.service.DistributeMessage(logger, traceID, oneBotResp)
		}
		if messageType == websocket.BinaryMessage {
			errCh <- newerror.MakeError(newerror.CodeUnsupportedMedia, errors.New("recive binary message"), newerror.LevelInfo)
		}
	}
}
