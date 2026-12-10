package messagefilter

import (
	"qqbot/internal/dao"
	"qqbot/internal/messagemiddleware"

	newlog "github.com/Lqingzhe/go-common-tool/log"
)

func RegisterMessageFilter(dbContext *dao.DBContext, logger newlog.Logger)*messagemiddleware.FilterModel {
	filter:=messagemiddleware.NewFilter(dbContext,logger)

	return filter
}
