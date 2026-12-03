package handlemessage

import (
	"context"
	"qqbot/internal/model"
)

//func (o *OfficialPlug) (ctx context.Context, sendCh chan model.WebsocketMessage, Event *model.Event)

func HeartBeat(operator *Operator) Operate {
	return func(ctx context.Context, sendCh chan<- model.WebsocketMessage, event *model.Event) error {
		//fmt.Println("HeartBeat")
		return nil
	}
}
