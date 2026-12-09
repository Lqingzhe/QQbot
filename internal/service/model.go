package service

import (
	"qqbot/internal/agent"
	"qqbot/internal/model"
	"qqbot/internal/service/handlemessage"

	newlog "github.com/Lqingzhe/go-common-tool/log"
)

type Service struct {
	logCh        chan newlog.Logger
	sendCh       chan model.WebsocketMessage
	config       *model.Config
	operatorHub  *handlemessage.Operator
	scheduleTask *TaskHub
	agent        *agent.Agent
}

func NewService(config *model.Config, operatorHub *handlemessage.Operator, taskHub *TaskHub, agent *agent.Agent) *Service {
	return &Service{
		logCh:        make(chan newlog.Logger, config.Service.ChannelLength),
		config:       config,
		operatorHub:  operatorHub,
		scheduleTask: taskHub,
		agent:        agent,
	}
}
func (s *Service) SetSendCh(sendCh chan model.WebsocketMessage) {
	s.sendCh = sendCh
}
