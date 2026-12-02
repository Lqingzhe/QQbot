package chatcache

import (
	"context"
	"qqbot/internal/dao"
	"qqbot/internal/model"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
)

type ContextInfo struct {
	model.ChatCacheModel
	GotInfo *model.ChatCacheModel //model
}

func NewContextInfo() *ContextInfo {
	return &ContextInfo{}
}
func (i *ContextInfo) SetGroupData(groupID int64, data []byte) *ContextInfo {
	i.SessionID = groupID
	i.IsPrivate = false
	//i.LastMessageID = LastMessageID
	i.Data = data
	return i
}
func (i *ContextInfo) SetPrivateData(userID int64, data []byte) *ContextInfo {
	i.SessionID = userID
	i.IsPrivate = true
	//i.LastMessageID = LastMessageID
	i.Data = data
	return i
}
func (i *ContextInfo) SetData(data model.ChatCacheModel) *ContextInfo {
	i.ChatCacheModel = data
	return i
}
func (i *ContextInfo) GetGroupData(groupID int64) *ContextInfo {
	i.SessionID = groupID
	i.IsPrivate = false
	return i
}
func (i *ContextInfo) GetPrivateData(userID int64) *ContextInfo {
	i.SessionID = userID
	i.IsPrivate = true
	return i
}
func (i *ContextInfo) SetInfo(_ ...*ContextInfo) {}
func (i *ContextInfo) Get(ctx context.Context, dbContext *dao.DBContext) (info *ContextInfo, exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("ChatContextCache:Get")
	}()
	if i.GotInfo == nil {
		i.GotInfo = &model.ChatCacheModel{}
	}
	exist, err = commondao.GetWithoutCache(ctx, dbContext, i)
	return i, exist, err
}
func (i *ContextInfo) Set(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("ChatContextCache:Set")
	}()
	return commondao.SetWithoutCache(ctx, dbContext, i)
}

func (i *ContextInfo) Delete(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("ChatContextCache:Delete")
	}()
	return commondao.DeleteWithoutCache(ctx, dbContext, i)
}

//func (i *ContextInfo) Update(ctx context.Context, dbContext *dao.DBContext) (exist bool, err error) {
//
//}
