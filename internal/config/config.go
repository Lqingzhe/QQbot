package config

import "demo/internal/model"

func GetConfig() *model.Config {
	return &model.Config{
		Global: model.GlobalConfig{
			DeviceID: 1,
		},
		Api: model.ApiConfig{
			ListenerPort: 3001,
		},
		Handler: model.HandlerConfig{
			ChannelLength: 100,
		},
		Service: model.ServiceConfig{
			ChannelLength: 100,
			TimeoutSec:    30,
		},
		ResponserList: []model.Responser{
			{
				QQid:      410082155,
				IsPrivate: true,
			},
			{
				QQid:      1576874749,
				IsPrivate: true,
			},
		},
	}
}
