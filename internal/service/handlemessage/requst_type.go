package handlemessage

import (
	"context"
	"qqbot/internal/model"
)

func GroupApplyReq(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) error {

		return nil
	}
}
func GroupInviteReq(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) error {

		return nil
	}
}
