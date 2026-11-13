package memery

import (
	"context"
	"qqbot/internal/dao"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
)

func (i *MemeryInfo) GetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (info *MemeryInfo, exist bool, err error) {

}

func (i *MemeryInfo) SetDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {
	DB := dbContext.GetClient().PgVector
	result := DB.Client.WithContext(ctx).CreateInBatches(i.Data, int(DB.CreateInBatchesLimit))
	if err2 := newerror.IsPostgresqlError(result); err2 != nil {
		return err2
	}
}

func (i *MemeryInfo) DeleteDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (err error) {

}

func (i *MemeryInfo) UpdateDB(ctx context.Context, dbContext commondao.DBContextInterface[dao.DBContext]) (exist bool, err error) {

}
