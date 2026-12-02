package memery

import (
	"context"
	"errors"
	"net/http"
	"qqbot/internal/dao"
	"qqbot/internal/model"

	newerror "github.com/Lqingzhe/go-common-tool/error"
)

//	type MemeryInfo struct {
//		model.MemeryModel
//		IsPrivate bool
//		GotInfo []model.MemeryModel
//	}
//
//	func NewMemeryInfo() *MemeryInfo {
//		return &MemeryInfo{}
//	}
//
//	func (i *MemeryInfo)SetGroupInfo(sessionID int64,content string,vector []float32) *MemeryInfo {
//		i.SessionID = sessionID
//		i.UserID =0
//		i.Content = content
//		i.Vector = vector
//		return i
//	}
//
//	func (i *MemeryInfo)SetUserInfo(userID int64,content string,vector []float32) *MemeryInfo {
//		i.SessionID = 0
//		i.UserID = userID
//		i.Content = content
//		i.Vector = vector
//		return i
//	}
//
// 缺少置信度部分的构建函数
//
//	func (i *MemeryInfo)GetWithUser(UserID int64)*MemeryInfo {
//		i.MemeryModel.UserID = UserID
//		i.IsPrivate=true
//		return i
//	}
//
//	func (i *MemeryInfo)GetWithGroup(GroupID int64)*MemeryInfo{
//		i.MemeryModel.SessionID=GroupID
//		i.IsPrivate=false
//		return i
//	}
//
// func (i *MemeryInfo)SetInfo(_ ...*MemeryInfo){}
//
//	func (i *MemeryInfo) Get(ctx context.Context, dbContext *model.DBContext) (info *MemeryInfo, exist bool, err error) {
//		if i.GotInfo==nil{
//			i.GotInfo=make([]model.MemeryModel,0)
//		}
//		exist,err=commondao.GetWithoutCache(ctx,dbContext,i)
//		return i, exist, err
//	}
//
//	func (i *MemeryInfo) Set(ctx context.Context, dbContext *model.DBContext) (err error) {
//		return commondao.SetWithoutCache(ctx,dbContext,i)
//	}
//
//	func (i *MemeryInfo) Delete(ctx context.Context, dbContext *model.DBContext) (err error) {
//		return commondao.DeleteWithoutCache(ctx,dbContext,i)
//	}
//
//	func (i *MemeryInfo) Update(ctx context.Context, dbContext *model.DBContext) (exist bool, err error) {
//		if i.GotInfo==nil{
//			i.GotInfo=make([]model.MemeryModel,0)
//		}
//		return commondao.UpdateWithoutCache(ctx, dbContext, i)
//	}
type MemeryInfo struct {
	Data         []*model.MemeryModel
	IsGetPrivate bool
	GotInfo      []*model.MemeryModel
}

func NewMemeryInfo() *MemeryInfo {
	return &MemeryInfo{}
}
func (i *MemeryInfo) MakeData(sessionID int64, IsPrivate bool, Content string, Vector []float32, TypeBaseWeight float32, CatchTimes int64) *model.MemeryModel {
	newModel := &model.MemeryModel{
		Content:        Content,
		SessionID:      sessionID,
		IsPrivate:      IsPrivate,
		Vector:         Vector,
		TypeBaseWeight: TypeBaseWeight,
		CatchTimes:     CatchTimes,
	}
	return newModel
}
func (i *MemeryInfo) SetInfo(data []*model.MemeryModel) *MemeryInfo {
	i.Data = data
	return i
}

func (i *MemeryInfo) GetInfo(sessionID int64, IsPrivate bool, Vector []float32) *MemeryInfo {
	newModel := &model.MemeryModel{
		SessionID: sessionID,
		IsPrivate: IsPrivate,
		Vector:    Vector,
	}
	i.Data = []*model.MemeryModel{newModel}
	i.IsGetPrivate = IsPrivate
	i.GotInfo = make([]*model.MemeryModel, 0)
	return i
}

func (i *MemeryInfo) Get(ctx context.Context, dbContext *dao.DBContext) (gotInfo *MemeryInfo, exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memery:Get")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return nil, false, newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.GetDB(ctx, dbContext)
}
func (i *MemeryInfo) Set(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memery:Set")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.SetDB(ctx, dbContext)
}

func (i *MemeryInfo) Delete(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memery:Delete")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.DeleteDB(ctx, dbContext)
}
func (i *MemeryInfo) Update(ctx context.Context, dbContext *dao.DBContext) (exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memery:Update")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return false, newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.UpdateDB(ctx, dbContext)
}
