package handlemessage

import (
	"context"
	"demo/internal/agent"
	"demo/internal/model"
	"encoding/json"
)

func Private(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	userMsg := Event.RawMessage
	if userMsg == "" {
		return nil
	}

	sessionID := agent.BuildSessionID(true, Event.UserID)
	reply, err := agent.CallLLM(ctx, sessionID, userMsg)
	if err != nil {
		return err
	}

	msgSeg := model.MessageSegment{
		Type: "text",
		Data: map[string]any{
			"text": reply,
		},
	}

	sendMsg := model.Message{
		MessageType: 1,
	}

	action := map[string]any{
		"action": "send_private_msg",
		"params": map[string]any{
			"user_id": Event.UserID,
			"message": []model.MessageSegment{msgSeg},
		},
		"echo": "private-reply-" + string(rune(Event.MessageID)),
	}

	data, err := json.Marshal(action)
	if err != nil {
		return err
	}

	sendMsg.Message = data
	sendCh <- sendMsg
	return nil
}

func Group(ctx context.Context, sendCh chan model.Message, Event *model.Event) error {
	userMsg := Event.RawMessage
	if userMsg == "" {
		return nil
	}

	sessionID := agent.BuildSessionID(false, Event.GroupID)
	reply, err := agent.CallLLM(ctx, sessionID, userMsg)
	if err != nil {
		return err
	}

	msgSeg := model.MessageSegment{
		Type: "text",
		Data: map[string]any{
			"text": reply,
		},
	}

	sendMsg := model.Message{
		MessageType: 1,
	}

	action := map[string]any{
		"action": "send_group_msg",
		"params": map[string]any{
			"group_id": Event.GroupID,
			"message":  []model.MessageSegment{msgSeg},
		},
		"echo": "group-reply-" + string(rune(Event.MessageID)),
	}

	data, err := json.Marshal(action)
	if err != nil {
		return err
	}

	sendMsg.Message = data
	sendCh <- sendMsg
	return nil
}