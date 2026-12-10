package messagemiddleware

import (
	"context"
	"qqbot/internal/dao"
	"regexp"
	"strings"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
)

type MessageFilter interface {
	GetCatchMessage() string
	GetDescription() string
	WhetherChoose(message string) bool
	Repeat(ctx context.Context, sessionID int64, isPrivate bool, message string) (repeat string, err error)
}
type FilterModel struct {
	dbContext *dao.DBContext
	logger    newlog.Logger
	match     *regexp.Regexp
	filterHub []MessageFilter
}

func NewFilter(dbContext *dao.DBContext, logger newlog.Logger) *FilterModel {
	newModel := &FilterModel{
		dbContext: dbContext,
		logger:    logger,
		match:     regexp.MustCompile(`/help`),
		filterHub: make([]MessageFilter, 0),
	}
	newModel.RegisterFilter(newModel)
	return newModel
}

func (i *FilterModel) RegisterFilter(filter MessageFilter) {
	i.filterHub = append(i.filterHub, filter)
}

func (i *FilterModel) GetCatchMessage() string {
	return "/help"
}
func (i *FilterModel) GetDescription() string {
	return "获取命令列表"
}
func (i *FilterModel) WhetherChoose(message string) bool {
	return i.match.MatchString(message)
}
func (i *FilterModel) Repeat(ctx context.Context, sessionID int64, isPrivate bool, message string) (repeat string, err error) {
	var builder strings.Builder
	for _, filter := range i.filterHub {
		builder.WriteString(filter.GetCatchMessage())
		builder.WriteString("  ")
		builder.WriteString(filter.GetDescription())
		builder.WriteString("\n")
	}
	return builder.String(), nil
}

func (i *FilterModel) Filter(ctx context.Context, sessionID int64, isPrivate bool, message string) (string, bool) {
	for _, filter := range i.filterHub {
		if filter.WhetherChoose(message) {
			repeatMessage, err := filter.Repeat(ctx, sessionID, isPrivate, message)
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
