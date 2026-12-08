package returntool

import "qqbot/internal/agent/chatllm/agenttool"

func RegisterReturnToolPlug(toolList *agenttool.Tool) error {
	var err error
	_ = err
	//err=toolList.RegisterReturnTool()
	//if err!=nil{
	//	return err
	//}
	return nil
}
