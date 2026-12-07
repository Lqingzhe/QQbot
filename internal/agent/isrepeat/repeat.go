package isrepeat

import (
	"context"
	"net/http"
	"qqbot/internal/model"
	myutil "qqbot/internal/tool"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	jsonrepair "github.com/RealAlexandreAI/json-repair"
	"github.com/bytedance/sonic"
	"github.com/cloudwego/eino-ext/libs/acl/openai"
	"github.com/cloudwego/eino/schema"
)

type RepeatModel struct {
	Config     *model.Config
	MainModel  *openai.Client
	SpareModel *openai.Client
}

func NewRepeatModel(Config *model.Config) (*RepeatModel, error) {
	rConfig := Config.Agent.Memory
	mainModel, err := myutil.NewModel(rConfig.URL, rConfig.APIKey, rConfig.ModelName)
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

	return &RepeatModel{
		Config:     Config,
		MainModel:  mainModel,
		SpareModel: spareModel,
	}, nil

}

func (i *RepeatModel) IsNeedRepeat(ctx context.Context, message []*schema.Message) (isNeedRepeat bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("repeat:IsNeedRepeat")
	}()
	outMessage, err := i.MainModel.Generate(ctx, message)
	if err != nil {
		if i.SpareModel != nil {
			var err2 error
			outMessage, err2 = i.SpareModel.Generate(ctx, message)
			if err2 != nil {
				return false, newerror.MakeError(newerror.CodeThirdPartyError, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM All Service Error")
			}
			err = newerror.MakeError(newerror.CodeDataInconsistent, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Main Service Error").WithContinueError()
		} else {
			return false, newerror.MakeError(newerror.CodeDataInconsistent, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Main Service Error")
		}
	}
	score, err := i.outMessageToRepeatScore(outMessage)
	if newerror.WhetherInterrupt(err, &err) {
		return false, err
	}
	return score >= i.Config.Agent.Repeat.DeadlingRepeatScore, err
}

func (i *RepeatModel) outMessageToRepeatScore(message *schema.Message) (float64, error) {
	data := struct {
		Score float64 `json:"score"`
	}{}
	newlog.LogBluef("IsRepeatOutMessage: %s", true, message.Content)
	err := sonic.Unmarshal([]byte(message.Content), &data)
	if err != nil {
		//降级，尝试修复
		content, err2 := jsonrepair.RepairJSON(message.Content)
		if err2 != nil {
			return 0, newerror.MakeError(newerror.CodeInvalidJSON, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM Message Invalid")
		}
		err2 = sonic.Unmarshal([]byte(content), &data)
		if err2 != nil {
			return 0, newerror.MakeError(newerror.CodeInvalidJSON, err2, newerror.LevelError).SetHttpError(http.StatusInternalServerError, "LLM Message Invalid")
		}
		return data.Score, newerror.MakeError(newerror.CodeInvalidJSON, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "LLM Message Invalid").WithContinueError()
	}
	return data.Score, nil
}
