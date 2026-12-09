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
		return nil, false, newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Data"), newerror.LevelError).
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
		return newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Data"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.SetDB(ctx, dbContext)
}

func (i *MemoryInfo) Delete(ctx context.Context, dbContext *dao.DBContext) (err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memory:Delete")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Data"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.DeleteDB(ctx, dbContext)
}
func (i *MemoryInfo) Update(ctx context.Context, dbContext *dao.DBContext) (exist bool, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("Memory:Update")
	}()
	if i.Data == nil || len(i.Data) == 0 || i.Data[0] == nil {
		return false, newerror.MakeError(newerror.CodeInternalError, errors.New("Do Not Set Data"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return i.UpdateDB(ctx, dbContext)
}
