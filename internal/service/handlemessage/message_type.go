package handlemessage

import (
	"context"
	"qqbot/internal/model"
	until "qqbot/internal/tool"
)

// func(context.Context, chan model.Message,*model.Event) error
func (o *Operator) handleMessage(ctx context.Context, sendCh chan model.WebsocketMessage, sessionID int64, isPrivate bool, message string) {

}

var m = map[int]string{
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

func Private(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan model.WebsocketMessage, event *model.Event) error {
		ch, ok := operator.operateHub.getPrivateMessageCh(event.UserID)
		if !ok {
			return nil
		}

		if event.Sender.UserID == 410082155 {
			message := make([]*model.MessageSegment, 0)
			for i := range 213 {
				face, ok := m[i]
				if !ok {
					continue
				}
				message = append(message, until.MakeTextMessageSegment(face))
			}
			//fmt.Printf("RawMessage: %v\nMessage: %v\n", event.RawMessage, event.Message)
			//segments, ok := event.Message.([]any)
			//if !ok {
			//	fmt.Printf("translate to []any failed\n")
			//	return nil
			//}
			//for _, seg := range segments {
			//	m := seg.(map[string]any)
			//	switch m["type"] {
			//	case "text":
			//		data := m["data"].(map[string]any)
			//		text := data["text"].(string)
			//		fmt.Printf("text: %s\n", text)
			//		// 使用 text
			//	case "face":
			//		data := m["data"].(map[string]any)
			//		id := data["id"] // 只要 id，忽略 data["raw"]
			//		fmt.Printf("faceID: %v\n", id)
			//		// 替换成 [表情]
			//	default:
			//		fmt.Printf("unknown message type: %v\n", m["type"])
			//	}
			//}
		}
		_ = ch
		return nil
		//message.NewMessageInfo().SetPrivateMessage(event.Sender.UserID,event.MessageID,event.)
	}
}
func Group(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan model.WebsocketMessage, event *model.Event) error {
		ch, ok := operator.operateHub.getGroupMessageCh(event.UserID)
		if !ok {
			return nil
		}
		_ = ch
		return nil
	}
}
