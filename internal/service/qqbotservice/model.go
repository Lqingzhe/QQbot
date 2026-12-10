package qqbotservice

import (
	"qqbot/internal/agent"
	"qqbot/internal/model"
	"qqbot/internal/service/qqbotservice/handlemessage"

	"github.com/Lqingzhe/go-common-tool/closer"
	newlog "github.com/Lqingzhe/go-common-tool/log"
)

type Service struct {
	logCh        chan newlog.Logger
	sendCh       chan model.WebsocketMessage
	config       *model.Config
	closer       *closer.Manager
	operatorHub  *handlemessage.Operator
	scheduleTask *TaskHub
	agent        *agent.Agent
}

func NewService(config *model.Config, Closer *closer.Manager, operatorHub *handlemessage.Operator, taskHub *TaskHub, agent *agent.Agent, SendCh chan model.WebsocketMessage) *Service {
	return &Service{
		logCh:        make(chan newlog.Logger, config.Service.ChannelLength),
		sendCh:       SendCh,
		config:       config,
		closer:       Closer,
		operatorHub:  operatorHub,
		scheduleTask: taskHub,
		agent:        agent,
	}
}

//func (s *Service) SetSendCh(sendCh chan model.WebsocketMessage) {
//	s.sendCh = sendCh
//}
