package scheduletaskplug

import (
	"qqbot/internal/plug/scheduletaskplug/scheduletaskexample"
	"qqbot/internal/service/qqbotservice"
)

func RegisterScheduleTask() (*qqbotservice.TaskHub, error) {
	scheduleTaskHub := qqbotservice.NewScheduleTaskHub()
	var err error
	//注册只需：scheduleTaskHub.RegisterScheduleTask(taskName,taskFunc)
	//其中taskFunc的签名为type Task func(context.Context, *model.Config, newlog.Logger, chan<- model.WebsocketMessage)
	//
	err = scheduleTaskHub.RegisterScheduleTask("example", scheduletaskexample.Example)
	if err != nil {
		return nil, err
	} //官方例子

	return scheduleTaskHub, nil
}
