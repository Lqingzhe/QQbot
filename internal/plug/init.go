package plug

import (
	"qqbot/internal/agent/chatllm/agenttool"
	"qqbot/internal/dao"
	"qqbot/internal/model"
	"qqbot/internal/plug/agenttoolplug"
	"qqbot/internal/plug/eventplug"
	"qqbot/internal/plug/scheduletaskplug"
	"qqbot/internal/service/qqbotservice"
	"qqbot/internal/service/qqbotservice/handlemessage"

	newlog "github.com/Lqingzhe/go-common-tool/log"
)

func RegisterPlug(config *model.Config, dbContext *dao.DBContext, logger newlog.Logger) (*handlemessage.OperateHub, *qqbotservice.TaskHub, *agenttool.Tool, error) {
	eventOperator := eventplug.RegisterEventPlug(config)
	scheduleTaskHub, err := scheduletaskplug.RegisterScheduleTask()
	if err != nil {
		return nil, nil, nil, err
	}
	tool, err := agenttoolplug.RegisterAgentToolPlug(dbContext, logger)
	if err != nil {
		return nil, nil, nil, err
	}
	return eventOperator, scheduleTaskHub, tool, nil
}
