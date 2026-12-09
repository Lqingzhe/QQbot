package memorydao

import (
	"context"
	"errors"
	"net/http"
	"qqbot/internal/dao"
	"qqbot/internal/model"
	"strings"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	"gorm.io/gorm/clause"
)

func (i *MemoryInfo) GetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (info *MemoryInfo, exist bool, err error) {
	DB := dbContext.GetClient().PgVector
	Data := i.Data[0]
	middle := DB.Client.WithContext(ctx).Model(&Data)
	if Data.SessionID != 0 {
		middle = middle.Where("session_id = ? AND is_private = ?", Data.SessionID, Data.IsPrivate)
	} else {
		return nil, false, newerror.MakeError(newerror.CodeInternalError, errors.New("UserID And SessionID Is Empty"), newerror.LevelError).
			SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	result := middle.Select("*, 1 - (vector <=> ? :: vector) AS vector_similarity", Data.Vector).
		Where("vector <=> ?::vector < ?", Data.Vector, DB.VectorSimilarLimit).Clauses(clause.OrderBy{
		Expression: clause.Expr{
			SQL: "vector <=> ?",
			Vars: []any{
				Data.Vector,
			},
		},
	}).Limit(int(DB.MemoryLimit)).Find(&i.GotInfo)
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return nil, false, err2
	}
	if len(i.GotInfo) == 0 {
		return nil, false, nil
	}
	return i, true, nil
}

func (i *MemoryInfo) SetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DB := dbContext.GetClient().PgVector
	result := DB.Client.WithContext(ctx).Model(&i.Data[0]).CreateInBatches(i.Data, int(DB.CreateInBatchesLimit))
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return err2
	}
	return nil
}

func (i *MemoryInfo) DeleteDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DB := dbContext.GetClient().PgVector
	middle := DB.Client.WithContext(ctx)
	for size, data := range i.Data {
		if size == 0 {
			middle = middle.Where("(session_id = ? AND is_private = ? AND memory_id = ?)", data.SessionID, data.IsPrivate, data.MemoryID)
		} else {
			middle = middle.Or("(session_id = ? AND is_private = ? AND memory_id = ?)", data.SessionID, data.IsPrivate, data.MemoryID)
		}
	}
	result := middle.Delete(&model.MemoryModel{})
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return err2
	}
	return nil
}

func (i *MemoryInfo) UpdateDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (exist bool, err error) {
	DB := dbContext.GetClient().PgVector
	middle := DB.Client.WithContext(ctx).Model(&i.GotInfo[0])
	var caseSQL strings.Builder
	args := make([]any, 0, len(i.Data)*5)
	caseSQL.WriteString("UPDATE memory_models SET catch_times = CASE")
	for _, data := range i.Data {
		caseSQL.WriteString(" WHEN session_id = ? AND is_private = ? AND memory_id = ? THEN ?::bigint")
		args = append(args, data.SessionID, data.IsPrivate, data.MemoryID, data.CatchTimes)
	}
	caseSQL.WriteString(" END WHERE (session_id, is_private, memory_id) IN (")
	for size, data := range i.Data {
		if size > 0 {
			caseSQL.WriteString(",")
		}
		caseSQL.WriteString("(?,?,?)")
		args = append(args, data.SessionID, data.IsPrivate, data.MemoryID)
	}
	caseSQL.WriteString(")")
	result := middle.Exec(caseSQL.String(), args...)
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return false, err2
	}
	if result.RowsAffected == 0 {
		return false, nil
	}
	return true, nil
}
