package agenttoolplug

import (
	"qqbot/internal/agent/chatllm/agenttool"
	"qqbot/internal/dao"
	"qqbot/internal/plug/agenttoolplug/returntool"
	"qqbot/internal/plug/agenttoolplug/timelinelesstool"

	newlog "github.com/Lqingzhe/go-common-tool/log"
)

func RegisterAgentToolPlug(dbContext *dao.DBContext, logger newlog.Logger) (*agenttool.Tool, error) {
	tool := agenttool.NewTool(dbContext, logger)
	if err := returntool.RegisterReturnToolPlug(tool); err != nil {
		return nil, err
	}
	if err := timelinelesstool.RegisterTimelineLessToolPlug(tool); err != nil {
		return nil, err
	}
	return tool, nil
}
