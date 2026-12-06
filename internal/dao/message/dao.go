package messagedao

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
func (i *MessageInfo) SetMessage(sessionID int64, messageID int64, isPrivate bool, sendUser int64, isBotSelf bool, requestID string, content string, isNeedLLMConsumer bool) *MessageInfo {
	var zeroTime time.Time
	i.CreatedAt = zeroTime
	i.UpdatedAt = zeroTime

	i.SessionID = sessionID
	i.IsPrivate = isPrivate
	i.RequestID = requestID
	i.IsNeedLLMConsumer = isNeedLLMConsumer
	i.IsBotSelf = isBotSelf
	i.MessageID = messageID
	i.SendUserID = sendUser
	i.Content = content
	return i
}
func (i *MessageInfo) GetWithCreateAt(sessionID int64, isPrivate bool, timeLimit time.Time) *MessageInfo {
	i.SessionID = sessionID
	i.IsPrivate = isPrivate
	i.CreatedAt = timeLimit
	return i
}
func (i *MessageInfo) UpdateMessageID(messageID int64, requestID string, isBotSelf bool) *MessageInfo {
	i.MessageID = messageID
	i.RequestID = requestID
	i.IsBotSelf = isBotSelf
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
func (i *MessageInfo) Update(ctx context.Context, dbContext *dao.DBContext) (exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Message:Update")
	}()
	return commondao.UpdateWithoutCache(ctx, dbContext, i)
}
