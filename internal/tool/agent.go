package myutil

import (
	"context"
	"math"
	"net/http"
	"time"
	"unicode"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	"github.com/cloudwego/eino-ext/libs/acl/openai"
)

func NewModel(URl string, ApiKey string, ModelName string) (*openai.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	aiModel, err := openai.NewClient(ctx, &openai.Config{
		BaseURL: URl,
		Model:   ModelName,
		APIKey:  ApiKey,
	})
	if err != nil {
		return nil, newerror.MakeError(newerror.CodeDownstreamError, err, newerror.LevelError).SetHttpError(http.StatusBadRequest, "Invalid Model Config")
	}
	return aiModel, nil
}
func WhetherChooseMemory(vectorSimilarity float32, typeBaseWeight float32, decayRate float32, updateTime time.Time, catchTimes int64) float64 {
	return 0.6*float64(vectorSimilarity) + 0.4*(float64(typeBaseWeight)*math.Pow(math.E, -1*float64(decayRate)*float64(int64(time.Since(updateTime).Hours())/24)))*(1+math.Log(float64(catchTimes+1)))
}

func EstimateTextTokens(text string) int64 {
	if text == "" {
		return 0
	}
	var cjk, other int64
	cjk, other = 0, 0
	for _, r := range text {
		if isCJK(r) {
			cjk++
		} else {
			other++
		}
	}
	// 非 CJK 部分按 3 字符/token，向上取整
	otherTokens := (other + 2) / 3
	return cjk + otherTokens
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || // 汉字
		unicode.Is(unicode.Hiragana, r) || // 平假名
		unicode.Is(unicode.Katakana, r) || // 片假名
		unicode.Is(unicode.Hangul, r) || // 韩文
		(r >= 0x3000 && r <= 0x303F) || // CJK 标点
		(r >= 0xFF00 && r <= 0xFFEF) // 全角字符
}
