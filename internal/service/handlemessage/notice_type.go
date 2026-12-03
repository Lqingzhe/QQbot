package handlemessage

import (
	"context"
	"fmt"
	"math/rand"
	"qqbot/internal/model"
	"qqbot/internal/tool"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	"github.com/bytedance/sonic"
)

func Poke(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:Poke")
		}()
		var isPrivate bool
		if event.GroupID == 0 {
			isPrivate = true
			if !operator.operateHub.IsInPrivate(event.UserID) {
				return nil
			}
		} else {
			isPrivate = false
			if !operator.operateHub.IsInGroup(event.GroupID) {
				return nil
			}
		}
		fmt.Printf("get poke:\nisPrivate: %v\ngroupID:%d userID:%d\n\n", isPrivate, event.GroupID, event.UserID)
		replyMessageHub := operator.operateHub.config.Service.ReplyMessageHub.Poke
		message := []*model.MessageSegment{myutil.MakeAtMessageSegment(event.UserID), myutil.MakeTextMessageSegment(" "), myutil.MakeTextMessageSegment(replyMessageHub[rand.Int()%len(replyMessageHub)])}
		var data []byte
		var err error
		if isPrivate {
			webMessage := myutil.MakePrivateMessage(event.UserID, message)
			data, err = sonic.Marshal(webMessage)
			if err != nil {
				return newerror.MakeError(newerror.CodeInternalError, err, newerror.LevelError)
			}
		} else {
			webMessage := myutil.MakeGroupMessage(event.GroupID, message)
			data, err = sonic.Marshal(webMessage)
			if err != nil {
				return newerror.MakeError(newerror.CodeInternalError, err, newerror.LevelError)
			}
		}
		fmt.Println(string(data))
		sendCh <- myutil.MakeTextWebsocketMessage(data)
		return nil
	}
}

func ClientStatus(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:ClientStatus")
		}()
		return nil
	}
}

func FriendRecall(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:FriendRecall")
		}()
		return nil
	}
}
func GroupRecall(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupRecall")
		}()
		return nil
	}
}

func GroupBan(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupBan")
		}()
		return nil
	}
}
func GroupListBan(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupListBan")
		}()
		return nil
	}
}

func GroupIncrease(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupIncrease")
		}()
		return nil
	}
}
func GroupKickMe(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupKickMe")
		}()
		return nil
	}
}

func GroupSetAdmin(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupSetAdmin")
		}()
		return nil
	}
}
func GroupUnsetAdmin(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupUnsetAdmin")
		}()
		return nil
	}
}
