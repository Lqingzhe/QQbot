package plug

import (
	"qqbot/internal/agent/chatllm/agenttool"
	"qqbot/internal/dao"
	"qqbot/internal/messagemiddleware"
	"qqbot/internal/model"
	"qqbot/internal/plug/agenttoolplug"
	"qqbot/internal/plug/eventplug"
	"qqbot/internal/plug/messagefilter"
	"qqbot/internal/plug/scheduletaskplug"
	"qqbot/internal/service/qqbotservice"
	"qqbot/internal/service/qqbotservice/handlemessage"

	newlog "github.com/Lqingzhe/go-common-tool/log"
)

func RegisterPlug(config *model.Config, dbContext *dao.DBContext, logger newlog.Logger) (*handlemessage.OperateHub, *qqbotservice.TaskHub, *messagemiddleware.FilterModel, *agenttool.Tool, error) {
	eventOperator := eventplug.RegisterEventPlug(config)

	scheduleTaskHub, err := scheduletaskplug.RegisterScheduleTask()
	if err != nil {
		return nil, nil,nil, nil, err
	}

	messageFilter:=messagefilter.RegisterMessageFilter(dbContext, logger)

	tool, err := agenttoolplug.RegisterAgentToolPlug(dbContext, logger)
	if err != nil {
		return nil, nil, nil,nil, err
	}

	return eventOperator, scheduleTaskHub, messageFilter,tool, nil
}
