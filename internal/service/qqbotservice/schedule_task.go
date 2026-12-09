package qqbotservice

import (
	"context"
	"errors"
	"log"
	"qqbot/internal/model"
	until "qqbot/internal/tool"
	"sync"
	"time"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/bytedance/sonic"
)

type Task func(context.Context, *model.Config, newlog.Logger, chan<- model.WebsocketMessage)
type TaskHub struct {
	taskInfo map[string]Task
	ctxHub   map[string]context.CancelFunc
	mutex    sync.Mutex
}

func (t *TaskHub) Do(ctx context.Context, Config *model.Config, logger newlog.Logger, sendCh chan model.WebsocketMessage) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	for taskName, task := range t.taskInfo {
		ctx, cancel := context.WithCancel(ctx)
		go task(ctx, Config, logger, sendCh)
		t.ctxHub[taskName] = cancel
	}
}

func NewScheduleTaskHub() *TaskHub {
	newTaskHub := &TaskHub{
		taskInfo: make(map[string]Task),
		ctxHub:   make(map[string]context.CancelFunc),
	}
	newTaskHub.registerBasicScheduleTask("pingTest", func(ctx context.Context, config *model.Config, logger newlog.Logger, sendCh chan<- model.WebsocketMessage) {
		ticker := time.NewTicker(8 * time.Hour)
		now := time.Now()
		for {
			select {
			case <-ctx.Done():
				logger.AddOperation("退出ping test").AddLatencyAndTime(now).AddLevel(newerror.LevelInfo).Log()
				return
			case <-ticker.C:
				data, _ := sonic.Marshal(until.MakePrivateMessage(config.Service.ManagerQQ, "pingTest", []*model.MessageSegment{until.MakeTextMessageSegment("ping")}))
				sendCh <- until.MakeTextWebsocketMessage(data)
			}
		}
	})

	return newTaskHub
}

func (t *TaskHub) RegisterScheduleTask(taskName string, task Task) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	_, ok := t.taskInfo[taskName]
	if ok {
		return errors.New("The Schedule Task Name is Exist: " + taskName)
	}
	t.taskInfo[taskName] = task
	return nil
}
func (t *TaskHub) registerBasicScheduleTask(taskName string, task Task) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	_, ok := t.taskInfo[taskName]
	if ok {
		log.Println("scheduleTask已覆盖原实现：" + taskName)
	}
	t.taskInfo[taskName] = task
}
