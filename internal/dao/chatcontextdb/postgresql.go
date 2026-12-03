package chatcontextdb

import (
	"context"
	"qqbot/internal/dao"
	"qqbot/internal/model"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
)

func (i *ContextInfo) GetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (info *ContextInfo, exist bool, err error) {
	DBContext := dbContext.GetClient().PgVector
	data := new(model.ChatCacheModel)
	result := DBContext.Client.WithContext(ctx).Where("session_id = ? AND is_private = ?", i.SessionID, i.IsPrivate).First(data)
	if err = newerror.IsPostgresqlError(result); err != nil {
		return nil, false, err
	}
	if data.SessionID == 0 {
		return nil, false, nil
	}
	i.GotInfo = data
	return i, true, nil
}
func (i *ContextInfo) SetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DBContext := dbContext.GetClient().PgVector
	result := DBContext.Client.WithContext(ctx).Create(&i.ChatCacheModel)
	if err = newerror.IsPostgresqlError(result); err != nil {
		return err
	}
	return nil
}
func (i *ContextInfo) DeleteDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DBContext := dbContext.GetClient().PgVector
	result := DBContext.Client.WithContext(ctx).Where("session_id = ? AND is_private = ?", i.SessionID, i.IsPrivate).Delete(&i.ChatCacheModel)
	if err = newerror.IsPostgresqlError(result); err != nil {
		return err
	}
	return nil
}
func (i *ContextInfo) UpdateDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (exist bool, err error) {
	DBContext := dbContext.GetClient().PgVector
	result := DBContext.Client.WithContext(ctx).Where("session_id = ? AND is_private = ?", i.SessionID, i.IsPrivate).Updates(i.ChatCacheModel)
	if result.Error == nil && result.RowsAffected == 0 {
		return false, nil
	}
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return false, err2
	}
	return true, nil
}
