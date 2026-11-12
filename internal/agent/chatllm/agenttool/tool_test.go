package agenttool

import (
	"qqbot/internal/model"
	"testing"

	newlog "github.com/Lqingzhe/go-common-tool/log"
)

func Test_NewTool(t *testing.T) {
	tool := NewTool(&model.DBContext{}, newlog.InitLog("task-NewTool", 1))

	t.Log(tool)
}
