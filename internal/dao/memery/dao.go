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
func (i *MemeryInfo) MakeData(sessionID int64, IsPrivate bool, Content string, Vector []float32, CatchTimes int64) *model.MemeryModel {
	newModel := &model.MemeryModel{
		Content:    Content,
		Vector:     Vector,
		CatchTimes: CatchTimes,
	}
	if IsPrivate {
		newModel.UserID = sessionID
	} else {
		newModel.SessionID = sessionID
	}
	return newModel
}
func (i *MemeryInfo) SetInfo(data []*model.MemeryModel) *MemeryInfo {
	i.Data = data
	return i
}

func (i *MemeryInfo) GetInfo(sessionID int64, IsPrivate bool, Vector []float32) *MemeryInfo {
	newModel := &model.MemeryModel{
		Vector: Vector,
	}
	if IsPrivate {
		newModel.UserID = sessionID
	} else {
		newModel.SessionID = sessionID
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
	DB := dbContext.GetClient().PgVector
	Data := i.Data[0]
	middle := DB.Client.WithContext(ctx)
	if Data.UserID != 0 {
		middle = middle.Where("user_id=?", Data.UserID)
	} else if Data.SessionID == 0 {
		middle = middle.Where("session_id=?", Data.SessionID)
	} else {
		return nil, false, newerror.MakeError(newerror.CodeInternalError, errors.New("UserID And SessionID Is Empty"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	result := middle.Where("vector <=> ?::vector < ?",Data.Vector, DB.VectorSimilarLimit).
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return nil, false, err2
	}
	return i.GetDB(ctx, dbContext)
}
func (i *MemeryInfo) Set(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memery:Set")
	}()
	return i.SetDB(ctx, dbContext)
}

// func (i *MemeryInfo)Delete(ctx context.Context,dbContext *dao.DBContext)(err error){
//
// }
func (i *MemeryInfo) Update(ctx context.Context, dbContext *dao.DBContext) (exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memery:Update")
	}()
	return i.UpdateDB(ctx, dbContext)
}
