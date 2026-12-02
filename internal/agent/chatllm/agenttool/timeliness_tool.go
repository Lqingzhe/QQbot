package agenttool

import (
	"context"
	"errors"
	"qqbot/internal/dao"
	"time"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

func (i *Tool) RegisterTimelinessTool(toolName string, tool einotool.InvokableTool) error {
	if _, ok := i.TimelinessToolHub[toolName]; !ok {
		i.TimelinessToolHub[toolName] = tool
		return nil
	} else {
		return newerror.MakeError(newerror.CodeResourceDuplicate, errors.New("ReturnTool名字重复: "+toolName), newerror.LevelFatal)
	}
}
func (i *Tool) registerOfficialTimelinessTool(dbContext *dao.DBContext, logger newlog.Logger) {
	var err error
	defer func() {
		if err != nil {
			err2 := newerror.TranslateError(err)
			logger.AddOperation("注册Timeliness工具").AddLevel(err2.LogLevel).AddError(err2, err2.StatusCode).Log()
			return
		}
	}()
	err = i.RegisterTimelinessTool("get-time-now", NewGetTimeNow(logger))
	if err != nil {
		return
	}
	//err = i.RegisterTimelinessTool("set-long-term-memory", NewSetLongTermMemory(dbContext, logger))
}

type GetTimeNow struct {
	logger newlog.Logger
}

func NewGetTimeNow(logger newlog.Logger) *GetTimeNow {
	return &GetTimeNow{
		logger: logger,
	}
}
func (*GetTimeNow) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "get-time-now",
		Desc: `获取当前系统时间。当用户询问"现在几点"、"当前时间"、"现在是什么时候"等问题时调用此工具。`,
	}, nil
}

func (g *GetTimeNow) InvokableRun(ctx context.Context, _ string, _ ...einotool.Option) (result string, err error) {
	traceID, ok := ctx.Value("trace_id").(string)
	if !ok {
		g.logger.AddOperation("Tool Call").AddLevel(newerror.LevelError).AddError(errors.New("Ctx Lack TraceID"), newerror.CodeInternalError).Log()
	}
	g.logger.AddTraceID(traceID).AddLevel(newerror.LevelInfo).AddOperation("tool:GetTimeNow").Log()
	return time.Now().String(), nil
}

//type SetLongTermMemory struct {
//	logger    newlog.Logger
//	dbContext *dao.DBContext
//} //用于模型生成长期记忆
//
//func NewSetLongTermMemory(dbContext *dao.DBContext, logger newlog.Logger) *SetLongTermMemory {
//	return &SetLongTermMemory{
//		logger:    logger,
//		dbContext: dbContext,
//	}
//}
//func (i *SetLongTermMemory) Info(_ context.Context) (*schema.ToolInfo, error) {
//	return nil, nil
//}
//func (i *SetLongTermMemory) InvokableRun(ctx context.Context, _ string, _ ...einotool.Option) (result string, err error) {
//	return "", nil
//}
