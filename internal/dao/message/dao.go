package message

import (
	"context"
	"qqbot/internal/dao"
	"qqbot/internal/model"
	"time"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
)

type MessageInfo struct {
	model.MessageData
	GotInfo []*model.MessageData
}

func NewMessageInfo() *MessageInfo {
	return &MessageInfo{}
}
func (i *MessageInfo) SetGroupMessage(groupID int64, messageID int64, sendUserID int64, content string) *MessageInfo {
	i.SessionID = groupID
	i.IsPrivate = false
	i.MessageID = messageID
	i.SendUserID = sendUserID
	i.Content = content
	return i
}
func (i *MessageInfo) SetPrivateMessage(sessionID int64, messageID int64, content string) *MessageInfo {
	i.SessionID = sessionID
	i.IsPrivate = true
	i.MessageID = messageID
	i.SendUserID = sessionID
	i.Content = content
	return i
}
func (i *MessageInfo) GetWithCreateAt(timeLimit time.Time) *MessageInfo {
	i.CreatedAt = timeLimit
	return i
}
func (i *MessageInfo) SetInfo(_ ...*MessageInfo) {}
func (i *MessageInfo) Get(ctx context.Context, dbContext *dao.DBContext) (info *MessageInfo, exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Message:Get")
	}()
	if i.GotInfo == nil {
		i.GotInfo = make([]*model.MessageData, 0)
	}
	exist, err = commondao.GetWithoutCache(ctx, dbContext, i)
	return i, exist, err
}
func (i *MessageInfo) Set(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Message:Set")
	}()
	return commondao.SetWithoutCache(ctx, dbContext, i)
}
func (i *MessageInfo) Delete(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Message:Delete")
	}()
	return commondao.DeleteWithoutCache(ctx, dbContext, i)
}
