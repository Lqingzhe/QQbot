package handlemessage

import (
	"context"
	"qqbot/internal/model"

	newerror "github.com/Lqingzhe/go-common-tool/error"
)

func GroupApplyReq(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupApplyReq")
		}()
		return nil
	}
}
func GroupInviteReq(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:GroupInviteReq")
		}()
		return nil
	}
}
