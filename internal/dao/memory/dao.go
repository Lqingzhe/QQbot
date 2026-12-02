package memorydao

import (
	"context"
	"errors"
	"net/http"
	"qqbot/internal/dao"
	"qqbot/internal/model"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	"github.com/pgvector/pgvector-go"
)

//	type MemoryInfo struct {
//		model.MemoryModel
//		IsPrivate bool
//		GotInfo []model.MemoryModel
//	}
//
//	func NewMemoryInfo() *MemoryInfo {
//		return &MemoryInfo{}
//	}
//
//	func (i *MemoryInfo)SetGroupInfo(sessionID int64,content string,vector []float32) *MemoryInfo {
//		i.SessionID = sessionID
//		i.UserID =0
//		i.Content = content
//		i.Vector = vector
//		return i
//	}
//
//	func (i *MemoryInfo)SetUserInfo(userID int64,content string,vector []float32) *MemoryInfo {
//		i.SessionID = 0
//		i.UserID = userID
//		i.Content = content
//		i.Vector = vector
//		return i
//	}
//
// 缺少置信度部分的构建函数
//
//	func (i *MemoryInfo)GetWithUser(UserID int64)*MemoryInfo {
//		i.MemoryModel.UserID = UserID
//		i.IsPrivate=true
//		return i
//	}
//
//	func (i *MemoryInfo)GetWithGroup(GroupID int64)*MemoryInfo{
//		i.MemoryModel.SessionID=GroupID
//		i.IsPrivate=false
//		return i
//	}
//
// func (i *MemoryInfo)SetInfo(_ ...*MemoryInfo){}
//
//	func (i *MemoryInfo) Get(ctx context.Context, dbContext *model.DBContext) (info *MemoryInfo, exist bool, err error) {
//		if i.GotInfo==nil{
//			i.GotInfo=make([]model.MemoryModel,0)
//		}
//		exist,err=commondao.GetWithoutCache(ctx,dbContext,i)
//		return i, exist, err
//	}
//
//	func (i *MemoryInfo) Set(ctx context.Context, dbContext *model.DBContext) (err error) {
//		return commondao.SetWithoutCache(ctx,dbContext,i)
//	}
//
//	func (i *MemoryInfo) Delete(ctx context.Context, dbContext *model.DBContext) (err error) {
//		return commondao.DeleteWithoutCache(ctx,dbContext,i)
//	}
//
//	func (i *MemoryInfo) Update(ctx context.Context, dbContext *model.DBContext) (exist bool, err error) {
//		if i.GotInfo==nil{
//			i.GotInfo=make([]model.MemoryModel,0)
//		}
//		return commondao.UpdateWithoutCache(ctx, dbContext, i)
//	}
type MemoryInfo struct {
	Data         []*model.MemoryModel
	IsGetPrivate bool
	GotInfo      []*model.MemoryModel
}

func NewMemoryInfo() *MemoryInfo {
	return &MemoryInfo{}
}
func (i *MemoryInfo) MakeData(sessionID int64, IsPrivate bool, memoryID int64, Content string, Vector []float32, TypeBaseWeight float32, CatchTimes int64) *model.MemoryModel {
	newModel := &model.MemoryModel{
		Content:        Content,
		SessionID:      sessionID,
		IsPrivate:      IsPrivate,
		MemoryID:       memoryID,
		Vector:         pgvector.NewVector(Vector),
		TypeBaseWeight: TypeBaseWeight,
		CatchTimes:     CatchTimes,
	}
	return newModel
}
func (i *MemoryInfo) SetInfo(data []*model.MemoryModel) *MemoryInfo {
	i.Data = data
	return i
}

func (i *MemoryInfo) GetInfo(sessionID int64, IsPrivate bool, Vector []float32) *MemoryInfo {
	newModel := &model.MemoryModel{
		SessionID: sessionID,
		IsPrivate: IsPrivate,
		Vector:    pgvector.NewVector(Vector),
	}
	i.Data = []*model.MemoryModel{newModel}
	i.IsGetPrivate = IsPrivate
	i.GotInfo = make([]*model.MemoryModel, 0)
	return i
}

func (i *MemoryInfo) Get(ctx context.Context, dbContext *dao.DBContext) (gotInfo *MemoryInfo, exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memory:Get")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return nil, false, newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	if i.GotInfo == nil {
		i.GotInfo = make([]*model.MemoryModel, 0)
	}
	return i.GetDB(ctx, dbContext)
}
func (i *MemoryInfo) Set(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memory:Set")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.SetDB(ctx, dbContext)
}

func (i *MemoryInfo) Delete(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memory:Delete")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.DeleteDB(ctx, dbContext)
}
func (i *MemoryInfo) Update(ctx context.Context, dbContext *dao.DBContext) (exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memory:Update")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return false, newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Got Info"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.UpdateDB(ctx, dbContext)
}
