package service

import (
	"context"
	"demo/internal/model"
	newlog "demo/pkg/log"
	"sync"
)

type Service struct {
	logCh       chan newlog.Logger
	config      *model.Config
	operatorHub *operator
	sendCh      chan model.Message
	selfQQ      int64
	privateList map[int64]struct{}
	groupList   map[int64]struct{}
	mu          sync.RWMutex
}

func NewService(config *model.Config, operatorHub *operator) *Service {
	privateList := make(map[int64]struct{})
	groupList := make(map[int64]struct{})
	for _, info := range config.ResponserList {
		if info.IsPrivate {
			privateList[info.QQid] = struct{}{}
		} else {
			groupList[info.QQid] = struct{}{}
		}
	}
	return &Service{
		logCh:       make(chan newlog.Logger, config.Service.ChannelLength),
		config:      config,
		operatorHub: operatorHub,
		sendCh:      make(chan model.Message, config.Service.ChannelLength),
		privateList: privateList,
		groupList:   groupList,
	}
}

func (s *Service) GetSendCh() chan model.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sendCh
}

func (s *Service) SetSendCh(ch chan model.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sendCh = ch
	if s.operatorHub != nil {
		s.operatorHub.sendCh = ch
	}
}

func (s *Service) SetSelfQQ(qq int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.selfQQ = qq
}

func (s *Service) GetSelfQQ() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.selfQQ
}

func (s *Service) IsInPrivateList(qqID int64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.privateList[qqID]
	return ok
}

func (s *Service) IsInGroupList(groupID int64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.groupList[groupID]
	return ok
}

func (s *Service) Do(ctx context.Context, key string, event *model.Event) error {
	return s.operatorHub.do(ctx, key, event)
}

func (s *Service) GetLogCh() chan newlog.Logger {
	return s.logCh
}
