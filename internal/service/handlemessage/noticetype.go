package handlemessage

import (
	"context"
	"demo/internal/model"
)

func Poke(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}

func ClientStatus(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}

func FriendRecall(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}
func GroupRecall(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}

func GroupBan(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}
func GroupListBan(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}

func GroupIncrease(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}
func GroupKickMe(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}

func GroupSetAdmin(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}
func GroupUnsetAdmin(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	return nil
}