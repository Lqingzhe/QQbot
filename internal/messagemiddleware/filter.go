package messagemiddleware

import (
	"context"
	"qqbot/internal/dao"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
)

type MessageFilter interface {
	GetDescription() string
	WhetherChoose(message string) bool
	Filter(ctx context.Context, sessionID int64, isPrivate bool, message string) (repeat string, err error)
}
type FilterModel struct {
	dbContext *dao.DBContext
	logger    newlog.Logger
	filterHub []MessageFilter
}

func NewFilter(dbContext *dao.DBContext, logger newlog.Logger) *FilterModel {
	return &FilterModel{
		dbContext: dbContext,
		logger:    logger,
		filterHub: make([]MessageFilter, 0),
	}
}

func (i *FilterModel) RegisterFilter(filter MessageFilter) {
	i.filterHub = append(i.filterHub, filter)
}

func (i *FilterModel) Filter(ctx context.Context, sessionID int64, isPrivate bool, message string) (string, bool) {
	for _, filter := range i.filterHub {
		if filter.WhetherChoose(message) {
			repeatMessage, err := filter.Filter(ctx, sessionID, isPrivate, message)
			if err != nil {
				err2 := newerror.TranslateError(err)
				i.logger.AddOperation("filter message").
					AddTraceID(ctx.Value("trace_id").(string)).
					AddLevel(err2.LogLevel).
					AddError(err2, err2.StatusCode).
					Log()
				return "", false
			}
			return repeatMessage, true
		}
	}
	return "", false
}
