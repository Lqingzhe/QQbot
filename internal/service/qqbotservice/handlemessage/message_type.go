package handlemessage

import (
	"context"
	"errors"
	"fmt"
	messagedao "qqbot/internal/dao/message"
	"qqbot/internal/model"
	"qqbot/internal/tool"
	"strconv"
	"strings"
	"time"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	"github.com/bytedance/sonic"
)

// func(context.Context, chan model.Message,*model.Event) error
func (o *Operator) handleMessage(ctx context.Context, messageID int64, sendUserID int64, isBeenAt bool, message string) messageConsume {
	return func(sessionID int64, isPrivate bool, SendCh chan<- model.WebsocketMessage) (traceID string, err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("messageType:handleMessage")
		}()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Duration(o.config.Service.TimeoutSec)*time.Second)
		defer cancel()
		traceID = ctx.Value("trace_id").(string)
		if traceID == "" {
			return "", newerror.MakeError(newerror.CodeInternalError, errors.New("Ctx Lack TraceID"), newerror.LevelError)
		}
		var finalErr error
		var repeatMessage string

		repeatMessage, isMatch:=o.Filter.Filter(ctx, sessionID, isPrivate, message)


		if !isMatch {
			repeatMessage, err = o.agent.Chat(ctx, message, sessionID, isPrivate, isBeenAt)
			if newerror.WhetherInterrupt(err, &finalErr) {
				return traceID, finalErr
			}
		}
		messageSegment := myutil.MakeTextMessageSegment(repeatMessage)

		messageDao := messagedao.NewMessageInfo().SetMessage(sessionID, messageID, isPrivate, sendUserID, false, traceID, message, !isMatch)
		err = commondao.Set(ctx, o.dbContext, messageDao)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return traceID, finalErr
		}
		if repeatMessage != "" {
			messageDao = messageDao.SetMessage(sessionID, 0, isPrivate, o.operateHub.GetSelfQQ(), true, traceID, repeatMessage, !isMatch)
			err = commondao.Set(ctx, o.dbContext, messageDao)
			if newerror.WhetherInterrupt(err, &finalErr) {
				return traceID, finalErr
			}
			var data []byte
			var err2 error
			if isPrivate {
				data, err2 = sonic.Marshal(myutil.MakePrivateMessage(sessionID, traceID, []*model.MessageSegment{messageSegment}))
			} else {
				data, err2 = sonic.Marshal(myutil.MakeGroupMessage(sessionID, traceID, []*model.MessageSegment{messageSegment}))
			}
			if err2 != nil {
				return traceID, newerror.MakeError(newerror.CodeInternalError, err2, newerror.LevelError)
			}
			SendCh <- myutil.MakeTextWebsocketMessage(data)
		}
		return traceID, finalErr
	}
}
func (o *Operator) consumeMessage(SendCh chan model.WebsocketMessage, workCh <-chan messageConsume, sessionID int64, isPrivate bool) {
	defer o.Closer.Done()
	o.SayHello(SendCh, sessionID, isPrivate)
	defer o.SayBye(SendCh, sessionID, isPrivate)
	for work := range workCh {
		now := time.Now()
		traceID, err := work(sessionID, isPrivate, SendCh)
		logger := o.logger.AddOperation("consume message").AddTraceID(traceID).AddLatencyAndTime(now)
		if err != nil {
			err2 := newerror.TranslateError(err)
			logger.AddError(err2, err2.StatusCode).AddLevel(err2.LogLevel).Log()
		}
		logger.AddLevel(newerror.LevelInfo).Log()
	}
}

func Private(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err2 := recover()
			if err2 != nil {
				err = newerror.MakeError(newerror.CodeInternalError, fmt.Errorf("panic: %v", err2), newerror.LevelError)
			}
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:Private")
		}()
		ch, ok := operator.operateHub.getPrivateMessageCh(event.UserID)
		if !ok {
			return nil
		}
		segments, ok := event.Message.([]any)
		if !ok {
			return newerror.MakeError(newerror.CodeParamValueInvalid, errors.New("event's message analyse error"), newerror.LevelWarn)
		}
		var builder strings.Builder
		for _, seg := range segments {
			m := seg.(map[string]any)
			data, ok := m["data"].(map[string]any)
			if !ok {
				return newerror.MakeError(newerror.CodeParamValueInvalid, errors.New("event's message analyse error"), newerror.LevelWarn)
			}
			switch m["type"] {
			case "text":
				text := data["text"].(string)
				builder.WriteString(text)
			case "face":
				//id := data["id"].(string) // 只要 id，忽略 data["raw"]
				builder.WriteString("[表情]")
			case "image":
				url := data["url"].(string)
				//filename := data["file"].(string)
				builder.WriteString("[图片](")
				builder.WriteString(url)
				builder.WriteString(")")
			case "record":
				url := data["url"].(string)
				//filename := data["file"].(string)
				builder.WriteString("[音频](")
				builder.WriteString(url)
				builder.WriteString(")")
			case "video":
				url := data["url"].(string)
				//filename := data["file"].(string)
				builder.WriteString("[视频](")
				builder.WriteString(url)
				builder.WriteString(")")
			default:
				operator.logger.AddOperation("analyse private segmessage").AddError(fmt.Errorf("unknown message type: %v\n", m["type"]), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelWarn).Log()
			}
		}
		message := builder.String()
		ch <- operator.handleMessage(ctx, event.MessageID, event.Sender.UserID, false, message)
		return nil
		//message.NewMessageInfo().SetPrivateMessage(event.Sender.UserID,event.MessageID,event.)
	}
}
func Group(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err2 := recover()
			if err2 != nil {
				err = newerror.MakeError(newerror.CodeInternalError, fmt.Errorf("panic: %v", err2), newerror.LevelError)
			}
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:Group")
		}()
		ch, ok := operator.operateHub.getGroupMessageCh(event.GroupID)
		if !ok {
			return nil
		}
		segments, ok := event.Message.([]any)
		if !ok {
			return newerror.MakeError(newerror.CodeParamValueInvalid, errors.New("event's message analyse error"), newerror.LevelWarn)
		}
		var builder strings.Builder
		builder.WriteString(strconv.FormatInt(event.Sender.UserID, 10) + ": ")
		isAtBot := false
		for _, seg := range segments {
			m := seg.(map[string]any)
			data, ok := m["data"].(map[string]any)
			if !ok {
				return newerror.MakeError(newerror.CodeParamValueInvalid, errors.New("event's message analyse error"), newerror.LevelWarn)
			}
			switch m["type"] {
			case "text":
				text := data["text"].(string)
				builder.WriteString(text)
			case "face":
				//id := data["id"].(string) // 只要 id，忽略 data["raw"]
				builder.WriteString("[表情]")
			case "at":
				rawID := data["qq"].(string)
				if rawID == "all" {
					isAtBot = true
					builder.WriteString(" @所有人 ")
					break
				}
				id, err := strconv.Atoi(rawID)
				if err != nil {
					operator.logger.AddOperation("analyse group segmessage").AddError(fmt.Errorf("unknown at message: %v\n", rawID), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelWarn).Log()
					break
				}
				if int64(id) == event.SelfID {
					isAtBot = true
				}
				builder.WriteString(" @" + rawID + " ")
			case "image":
				url := data["url"].(string)
				//filename := data["file"].(string)
				builder.WriteString("[图片](")
				builder.WriteString(url)
				builder.WriteString(")")
			case "record":
				url := data["url"].(string)
				//filename := data["file"].(string)
				builder.WriteString("[音频](")
				builder.WriteString(url)
				builder.WriteString(")")
			case "video":
				url := data["url"].(string)
				//filename := data["file"].(string)
				builder.WriteString("[视频](")
				builder.WriteString(url)
				builder.WriteString(")")
			default:
				operator.logger.AddOperation("analyse group segmessage").AddError(fmt.Errorf("unknown message type: %v\n", m["type"]), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelWarn).Log()
			}
		}
		message := builder.String()
		ch <- operator.handleMessage(ctx, event.MessageID, event.Sender.UserID, isAtBot, message)
		return nil
	}
}

var faceM = map[int]string{
	0:   "😲",  // 惊讶
	1:   "😒",  // 撇嘴
	2:   "😍",  // 色
	3:   "😳",  // 发呆
	4:   "😎",  // 得意
	5:   "😭",  // 流泪
	6:   "😊",  // 害羞 (近似)
	7:   "🤐",  // 闭嘴
	8:   "😴",  // 睡
	9:   "😭",  // 大哭
	11:  "😡",  // 发怒
	12:  "😜",  // 调皮
	13:  "😁",  // 呲牙
	14:  "🙂",  // 微笑 (QQ 的“微笑”表情，Unicode 近似用 🙂)
	16:  "😎",  // 酷
	18:  "😫",  // 抓狂
	21:  "🥰",  // 可爱 (近似)
	22:  "🙄",  // 白眼
	23:  "😤",  // 傲慢
	24:  "😋",  // 饥饿
	26:  "😨",  // 惊恐
	27:  "😓",  // 流汗
	28:  "😄",  // 憨笑
	29:  "😌",  // 悠闲
	39:  "👋",  // 再见
	41:  "🥶",  // 发抖 (近似)
	42:  "💗",  // 爱情
	49:  "🤗",  // 拥抱
	63:  "🌹",  // 玫瑰
	66:  "❤️", // 爱心
	74:  "☀️", // 太阳
	76:  "👍",  // 赞
	78:  "🤝",  // 握手
	85:  "😘",  // 飞吻
	98:  "😏",  // 抠鼻 (近似用得意/坏笑类)
	99:  "👏",  // 鼓掌
	100: "😅",  // 糗大了
	101: "😏",  // 坏笑
	102: "😤",  // 左哼哼
	103: "😤",  // 右哼哼
	104: "🥱",  // 哈欠
	106: "🥺",  // 委屈
	111: "🥺",  // 可怜
	124: "👌",  // OK
	129: "👋",  // 挥手
	182: "😂",  // 笑哭
	212: "🤔",  // 托腮
}
