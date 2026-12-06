package messagedao

import (
	"context"
	"qqbot/internal/dao"
	"qqbot/internal/model"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
)

func (i *MessageInfo) GetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (gotInfo *MessageInfo, exist bool, err error) {
	DB := dbContext.GetClient().PgVector
	result := DB.Client.WithContext(ctx).Model(&i.MessageData).Where("session_id = ? AND is_private = ?", i.SessionID, i.IsPrivate).Where("created_at > ?", i.CreatedAt).Order("created_at").Find(&i.GotInfo)
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return nil, false, err2
	}
	if result.RowsAffected == 0 {
		return nil, false, nil
	}
	return i, true, nil
}
func (i *MessageInfo) SetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DB := dbContext.GetClient().PgVector
	result := DB.Client.WithContext(ctx).Model(&i.MessageData).Create(&i.MessageData)
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return err2
	}
	return nil
}
func (i *MessageInfo) DeleteDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DB := dbContext.GetClient().PgVector
	result := DB.Client.WithContext(ctx).Model(&i.MessageData).Where("session_id = ? AND is_private = ? AND message_id = ?", i.SessionID, i.IsPrivate, i.MessageID).Delete(&model.MessageData{})
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return err2
	}
	return nil
}
func (i *MessageInfo) UpdateDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (exist bool, err error) {
	DB := dbContext.GetClient().PgVector
	result := DB.Client.WithContext(ctx).Model(&i.MessageData).Where("request_id = ? AND message_id = ? AND is_bot_self = ?", i.RequestID, 0, i.IsBotSelf).Update("message_id", i.MessageID)
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return false, err2
	}
	if result.RowsAffected == 0 {
		return false, nil
	}
	return true, nil
}
