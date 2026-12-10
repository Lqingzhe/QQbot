package pingtest

import (
	"context"
	"qqbot/internal/model"
	until "qqbot/internal/tool"
	"time"

	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/bytedance/sonic"
)

func PingTest(ctx context.Context, Config *model.Config, logger newlog.Logger, sendCh chan<- model.WebsocketMessage) {
	ticker := time.NewTicker(8 * time.Hour)
	now := time.Now()
	for {
		select {
		case <-ctx.Done():
			logger.AddOperation("退出ping test").AddLatencyAndTime(now).AddLevel(newerror.LevelInfo).Log()
			return
		case <-ticker.C:
			data, _ := sonic.Marshal(until.MakePrivateMessage(Config.Service.ManagerQQ, "pingTest", []*model.MessageSegment{until.MakeTextMessageSegment("ping")}))
			sendCh <- until.MakeTextWebsocketMessage(data)
		}
	}
}
