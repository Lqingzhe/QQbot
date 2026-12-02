package chatllm

import (
	"context"
	"errors"
	"net/http"
	"qqbot/internal/agent/chatllm/agenttool"
	"qqbot/internal/model"
	until "qqbot/internal/tool"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/cloudwego/eino/adk"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type LLM struct {
	AgentTool *agenttool.Tool
	Runner    *adk.Runner
	config    *model.Config
}

func NewLLM(config *model.Config, logger newlog.Logger, tool *agenttool.Tool) (*LLM, error) {
	newLLM := &LLM{}
	newLLM.AgentTool = tool
	err := newLLM.NewRunner(config, logger)
	if err != nil {
		return nil, err
	}
	newLLM.config = config
	return newLLM, nil
}
func (i *LLM) NewRunner(Config *model.Config, logger newlog.Logger) error {
	mainModel, err := until.NewModel(Config.Agent.ChatLLM.URL, Config.Agent.ChatLLM.APIKey, Config.Agent.ChatLLM.ModelName)
	if err != nil {
		return err
	}
	var ModelFailoverConfig *adk.ModelFailoverConfig[*schema.Message]
	if Config.Agent.ChatLLM.SpareURL != "" {
		spareModel, err := until.NewModel(Config.Agent.ChatLLM.SpareURL, Config.Agent.ChatLLM.SpareAPIKey, Config.Agent.ChatLLM.SpareModelName)
		if err != nil {
			return err
		}
		ModelFailoverConfig = &adk.ModelFailoverConfig[*schema.Message]{
			MaxRetries: 1,
			ShouldFailover: func(ctx context.Context, msg *schema.Message, err error) bool {
				return !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
			},
			GetFailoverModel: func(ctx context.Context, fc *adk.FailoverContext[*schema.Message]) (einomodel.BaseChatModel, []*schema.Message, error) {
				traceID, ok := ctx.Value("trace_id").(string)
				if !ok {
					logger.AddOperation("更换模型").AddError(errors.New("Ctx Lack TraceID"), newerror.CodeInternalError).AddLevel(newerror.LevelError).Log()
				}
				logger.AddOperation("更换模型").AddTraceID(traceID).AddLevel(newerror.LevelError).Log()
				return spareModel, nil, nil // nil 表示沿用原始输入
			},
		}
	}
	tool, err := i.AgentTool.GetTool()
	if err != nil {
		return err
	}
	agent, err := adk.NewChatModelAgent(context.Background(), &adk.ChatModelAgentConfig{
		Instruction: Config.Agent.ChatLLM.Prompt,
		Model:       mainModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: tool, // 注册工具
			},
		},
		MaxIterations:       int(Config.Agent.ChatLLM.MaxThinkStep),
		ModelFailoverConfig: ModelFailoverConfig,
	})
	if err != nil {
		return newerror.MakeError(newerror.CodeInvalidParam, err, newerror.LevelError).SetHttpError(http.StatusBadRequest, "Agent Config Error")
	}
	runner := adk.NewRunner(context.Background(), adk.RunnerConfig{Agent: agent})
	i.Runner = runner
	return nil
}

func (i *LLM) GenerateChat(ctx context.Context, history []*schema.Message) (aiMessage string, newHistory []*schema.Message, addMessageCount int64, addTokenCount int64, err error) {
	var addCount int64
	var addToken int64
	iter := i.Runner.Run(ctx, history)
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return "", nil, 0, 0, newerror.MakeError(newerror.CodeThirdPartyError, event.Err, newerror.LevelError)
		}
		message := event.Output.MessageOutput
		if message == nil || message.Message == nil {
			continue
		}
		switch message.Role {
		case schema.Assistant:
			if len(message.Message.ToolCalls) > 0 {
				for _, tc := range message.Message.ToolCalls {
					if i.AgentTool.IsReturnTool(tc.Function.Name) {
						addCount++
						addToken += until.EstimateTextTokens(tc.Function.Name) + until.EstimateTextTokens(tc.Function.Arguments)
						history = append(history, message.Message)
					}
				}
			} else {
				addCount++
				addToken += until.EstimateTextTokens(message.Message.Content)
				history = append(history, message.Message)
				aiMessage = message.Message.Content
			}
		case schema.Tool:
			if i.AgentTool.IsReturnTool(message.ToolName) {
				addCount++
				addToken += until.EstimateTextTokens(message.ToolName) + until.EstimateTextTokens(message.Message.Content)
				history = append(history, message.Message)
			}
		}
	}
	return aiMessage, history, addCount, addToken, nil
}
