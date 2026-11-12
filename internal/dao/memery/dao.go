package memery

import (
	"context"
	"qqbot/internal/model"

	"github.com/Lqingzhe/go-common-tool/commondao"
)

type MemeryInfo struct {
	model.MemeryModel
	IsPrivate bool
	GotInfo []model.MemeryModel
}

func NewMemeryInfo() *MemeryInfo {
	return &MemeryInfo{}
}
func (i *MemeryInfo)SetGroupInfo(sessionID int64,content string,vector []float32) *MemeryInfo {
	i.SessionID = sessionID
	i.UserID =0
	i.Content = content
	i.Vector = vector
	return i
}
func (i *MemeryInfo)SetUserInfo(userID int64,content string,vector []float32) *MemeryInfo {
	i.SessionID = 0
	i.UserID = userID
	i.Content = content
	i.Vector = vector
	return i
}
缺少置信度部分的构建函数

func (i *MemeryInfo)GetWithUser(UserID int64)*MemeryInfo {
	i.MemeryModel.UserID = UserID
	i.IsPrivate=true
	return i
}
func (i *MemeryInfo)GetWithGroup(GroupID int64)*MemeryInfo{
	i.MemeryModel.SessionID=GroupID
	i.IsPrivate=false
	return i
}

func (i *MemeryInfo)SetInfo(_ ...*MemeryInfo){}
func (i *MemeryInfo) Get(ctx context.Context, dbContext *model.DBContext) (info *MemeryInfo, exist bool, err error) {
	if i.GotInfo==nil{
		i.GotInfo=make([]model.MemeryModel,0)
	}
	exist,err=commondao.GetWithoutCache(ctx,dbContext,i)
	return i, exist, err
}
func (i *MemeryInfo) Set(ctx context.Context, dbContext *model.DBContext) (err error) {
	return commondao.SetWithoutCache(ctx,dbContext,i)
}
func (i *MemeryInfo) Delete(ctx context.Context, dbContext *model.DBContext) (err error) {
	return commondao.DeleteWithoutCache(ctx,dbContext,i)
}
func (i *MemeryInfo) Update(ctx context.Context, dbContext *model.DBContext) (exist bool, err error) {
	if i.GotInfo==nil{
		i.GotInfo=make([]model.MemeryModel,0)
	}
	return commondao.UpdateWithoutCache(ctx, dbContext, i)
}
