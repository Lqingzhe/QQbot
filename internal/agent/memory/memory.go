package memory

import (
	"context"
	"net/http"
	"qqbot/internal/dao"
	"qqbot/internal/model"
	"qqbot/internal/tool"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	jsonrepair "github.com/RealAlexandreAI/json-repair"
	"github.com/bytedance/sonic"
	"github.com/cloudwego/eino-ext/libs/acl/openai"
	"github.com/cloudwego/eino/schema"
)

type MemoryManager struct {
	Config     *model.Config
	logger     newlog.Logger
	DBContext  *dao.DBContext
	MainModel  *openai.Client
	SpareModel *openai.Client
}

func NewMemoryManager(Config *model.Config, logger newlog.Logger, dbContext *dao.DBContext) (*MemoryManager, error) {
	mainModel, err := myutil.NewModel(Config.Agent.Memory.URL, Config.Agent.Memory.APIKey, Config.Agent.Memory.ModelName)
	if err != nil {
		return nil, err
	}
	var spareModel *openai.Client
	if Config.Agent.ChatLLM.SpareURL != "" {
		spareModel, err = myutil.NewModel(Config.Agent.Memory.SpareURL, Config.Agent.Memory.SpareAPIKey, Config.Agent.Memory.SpareModelName)
		if err != nil {
			return nil, err
		}
	}

	return &MemoryManager{
		Config:     Config,
		logger:     logger,
		DBContext:  dbContext,
		MainModel:  mainModel,
		SpareModel: spareModel,
	}, nil
}

func (m *MemoryManager) Compress(ctx context.Context, message []*schema.Message) (newHistory []*schema.Message, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("memory:Compress")
	}()
	message = append([]*schema.Message{schema.SystemMessage(m.Config.Agent.Memory.CompressPrompt)}, message...)
	outMessage, err := m.MainModel.Generate(ctx, message)
	if err != nil {
		if m.SpareModel != nil {
			var err2 error
			outMessage, err2 = m.SpareModel.Generate(ctx, message)
			if err2 != nil {
				return nil, newerror.MakeError(newerror.CodeThirdPartyError, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM All Service Error")
			}
			return []*schema.Message{schema.UserMessage(outMessage.Content)}, newerror.MakeError(newerror.CodeDataInconsistent, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Main Service Error").WithContinueError()
		}
		return nil, newerror.MakeError(newerror.CodeDataInconsistent, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Main Service Error")
	}
	return []*schema.Message{schema.UserMessage(outMessage.Content)}, nil
}

func (m *MemoryManager) Distill(ctx context.Context, message []*schema.Message, retryNumber int) ([]*model.MemoryModel, error) {
	var finalErr error
	config := m.Config.Agent.Memory
	newMessage := append([]*schema.Message{schema.SystemMessage(config.DistillPrompt)}, message...)
	outMessage, err := m.MainModel.Generate(ctx, newMessage)
	var err2 error
	if newerror.WhetherInterrupt(err, &finalErr) {
		if m.SpareModel != nil {
			outMessage, err2 = m.SpareModel.Generate(ctx, newMessage)
			if err2 != nil {
				return nil, newerror.MakeError(newerror.CodeThirdPartyError, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM All Service Error")
			}
			finalErr = newerror.MakeError(newerror.CodeDataInconsistent, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Main Service Error").WithContinueError()
		} else {
			return nil, newerror.MakeError(newerror.CodeDataInconsistent, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Main Service Error")
		}
	}
	data, err3 := m.outMessageToMemoryModel(outMessage)
	if newerror.WhetherInterrupt(err3, &finalErr) {
		if retryNumber > 0 {
			data, err4 := m.Distill(ctx, message, retryNumber-1)
			if newerror.WhetherInterrupt(err4, &finalErr) {
				return nil, finalErr
			}
			return data, newerror.TranslateError(err4).WithContinueError()
		}
		return nil, finalErr
	}
	return data, finalErr
}
func (m *MemoryManager) outMessageToMemoryModel(message *schema.Message) ([]*model.MemoryModel, error) {
	data := make([]*model.MemoryModel, 0)
	err := sonic.Unmarshal([]byte(message.Content), &data)
	if err != nil {
		//降级，尝试修复
		content, err2 := jsonrepair.RepairJSON(message.Content)
		if err2 != nil {
			return nil, newerror.MakeError(newerror.CodeInvalidJSON, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM Message Invalid")
		}
		err2 = sonic.Unmarshal([]byte(content), &data)
		if err2 != nil {
			return nil, newerror.MakeError(newerror.CodeInvalidJSON, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM Message Invalid")
		}
		return data, newerror.MakeError(newerror.CodeInvalidJSON, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Message Invalid").WithContinueError()
	}
	return data, nil
}
