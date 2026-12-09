package handlemessage

import (
	"context"
	"qqbot/internal/model"

	newerror "github.com/Lqingzhe/go-common-tool/error"
)

//func (o *OfficialPlug) (ctx context.Context, sendCh chan model.WebsocketMessage, Event *model.Event)

func HeartBeat(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:HeartBeat")
		}()
		return nil
	}
}
func LifeCycleConnect(operator *Operator) Operate {
	return func(_ context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) (err error) {
		defer func() {
			err = newerror.TranslateError(err).AddErrorTrace("handlemessage:LifeCycleConnect")
		}()
		return nil
	}
}
