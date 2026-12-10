package goldenquote

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	"github.com/bytedance/sonic"
)

type Model struct {
	match *regexp.Regexp
}

func New() *Model {
	return &Model{
		match: regexp.MustCompile(`/每日亿句`),
	}
}
func (i *Model) GetCatchMessage() string {
	return "/每日亿句"
}
func (i *Model) GetDescription() string {
	return "获取一个句子，反正你试试就知道了"
}
func (i *Model) WhetherChoose(message string) bool {
	return i.match.MatchString(message)
}

type resp struct {
	ID         int64           `json:"id"`
	Hitokoto   string          `json:"hitokoto"`
	Type       string          `json:"type"`
	Length     int64           `json:"length"`
	CreatedAt  string          `json:"created_at"`
	From       string          `json:"from"`
	FromWho    string          `json:"from_who"`
	RawMessage json.RawMessage `json:"raw_message"`
}

func (i *Model) Repeat(ctx context.Context, sessionID int64, isPrivate bool, message string) (repeat string, err error) {
	responser, err := http.Get("https://v1.hitokoto.cn")
	if err != nil {
		return "", newerror.MakeError(newerror.CodeThirdPartyError, err, newerror.LevelWarn)
	}
	body, err := io.ReadAll(responser.Body)
	if err != nil {
		return "", newerror.MakeError(newerror.CodeThirdPartyError, err, newerror.LevelWarn)
	}
	responser.Body.Close()
	var Resp resp
	err = sonic.Unmarshal(body, &Resp)
	if err != nil {
		return "", newerror.MakeError(newerror.CodeInvalidJSON, err, newerror.LevelWarn)
	}
	var output string
	if Resp.FromWho == "" {
		output = fmt.Sprintf("\"%s\"\n—— %s", Resp.Hitokoto, Resp.From)
	} else {
		output = fmt.Sprintf("\"%s\"\n—— %s\n%s", Resp.Hitokoto, Resp.From, Resp.FromWho)
	}
	return output, nil
}
