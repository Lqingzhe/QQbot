package myutil

import (
	"qqbot/internal/model"
	"strconv"
)

func MakeAtMessageSegment(atQQID int64) *model.MessageSegment {
	return &model.MessageSegment{
		Type: "at",
		Data: map[string]any{
			"qq": atQQID,
		},
	}
}
func MakeAllAtMessageSegment() *model.MessageSegment {
	return &model.MessageSegment{
		Type: "at",
		Data: map[string]any{
			"qq": "all",
		},
	}
}
func MakeReplyMessageSegment(messageID int64) *model.MessageSegment {
	return &model.MessageSegment{
		Type: "reply",
		Data: map[string]any{
			"id": messageID,
		},
	}
}
func MakeTextMessageSegment(message string) *model.MessageSegment {
	return &model.MessageSegment{
		Type: "text",
		Data: map[string]any{
			"text": message,
		},
	}
}
func MakeFaceMessageSegment(faceID int64) *model.MessageSegment {
	return &model.MessageSegment{
		Type: "face",
		Data: map[string]any{
			"id": strconv.FormatInt(faceID, 10),
		},
	}
}
func MakeImageMessageSegment(url string) *model.MessageSegment {
	return &model.MessageSegment{
		Type: "image",
		Data: map[string]any{
			"file": url,
		},
	}
}

func MakePrivateMessage(goalUserID int64, requestID string, message []*model.MessageSegment) model.Message {
	return model.Message{
		Action: "send_private_msg",
		Params: map[string]any{
			"user_id": goalUserID,
			"message": message,
		},
		Echo: requestID,
	}
}
func MakeGroupMessage(groupID int64, requestID string, message []*model.MessageSegment) model.Message {
	return model.Message{
		Action: "send_group_msg",
		Params: map[string]any{
			"group_id": groupID,
			"message":  message,
		},
		Echo: requestID,
	}
}

func MakeSetGroupBanMessage(goalUserID int64, groupID int64, requestID string, banTimeSecond int64) model.Message {
	if banTimeSecond <= 0 {
		banTimeSecond = 1
	}
	return model.Message{
		Action: "set_group_ban",
		Params: map[string]any{
			"group_id": groupID,
			"user_id":  goalUserID,
			"duration": banTimeSecond,
		},
		Echo: requestID,
	}
}
func MakeReleaseGroupBanMessage(goalUserID int64, groupID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_ban",
		Params: map[string]any{
			"group_id": groupID,
			"user_id":  goalUserID,
			"duration": 0,
		},
		Echo: requestID,
	}
}
func MakeSetGroupWholeBan(groupID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_whole_ban",
		Params: map[string]any{
			"group_id": groupID,
			"enable":   true,
		},
		Echo: requestID,
	}
}
func MakeReleaseGroupWholeBan(groupID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_whole_ban",
		Params: map[string]any{
			"group_id": groupID,
			"enable":   false,
		},
		Echo: requestID,
	}
}
func MakeGroupKick(groupID int64, goalUserID int64, requestID string, rejectAddRequest bool) model.Message {
	return model.Message{
		Action: "set_group_kick",
		Params: map[string]any{
			"group_id":           groupID,
			"user_id":            goalUserID,
			"reject_add_request": rejectAddRequest,
		},
		Echo: requestID,
	}
}
func MakeSetGroupAdmin(groupID int64, goalUserID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_admin",
		Params: map[string]any{
			"group_id": groupID,
			"user_id":  goalUserID,
			"enable":   true,
		},
		Echo: requestID,
	}
}
func MakeRemoveGroupAdmin(groupID int64, goalUserID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_admin",
		Params: map[string]any{
			"group_id": groupID,
			"user_id":  goalUserID,
			"enable":   false,
		},
		Echo: requestID,
	}
}
func MakeSetGroupCard(groupID int64, goalUserID int64, requestID string, cardContent string) model.Message {
	return model.Message{
		Action: "set_group_card",
		Params: map[string]any{
			"group_id": groupID,
			"user_id":  goalUserID,
			"card":     cardContent,
		},
		Echo: requestID,
	}
}

func MakeReleaseGroupCard(groupID int64, goalUserID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_card",
		Params: map[string]any{
			"group_id": groupID,
			"user_id":  goalUserID,
			"card":     "",
		},
		Echo: requestID,
	}
}
func MakeSetGroupName(groupID int64, groupName string, requestID string) model.Message {
	return model.Message{
		Action: "set_group_name",
		Params: map[string]any{
			"group_id":   groupID,
			"group_name": groupName,
		},
		Echo: requestID,
	}
}
func MakeLeaveGroup(groupID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_leave",
		Params: map[string]any{
			"group_id":   groupID,
			"is_dismiss": false,
		},
		Echo: requestID,
	}
}
func MakeDisbandGroup(groupID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_leave",
		Params: map[string]any{
			"group_id":   groupID,
			"is_dismiss": true,
		},
		Echo: requestID,
	}
}
func MakeSetGroupSpecialTitle(groupID int64, goalUserID int64, requestID string, title string, durationSec int64) model.Message {
	if durationSec <= 0 {
		durationSec = -1
	}
	return model.Message{
		Action: "set_group_special_title",
		Params: map[string]any{
			"group_id":      groupID,
			"user_id":       goalUserID,
			"special_title": title,
			"duration":      durationSec,
		},
		Echo: requestID,
	}
}
func MakeLeaveGroupSpecialTitle(groupID int64, goalUserID int64, requestID string) model.Message {
	return model.Message{
		Action: "set_group_special_title",
		Params: map[string]any{
			"group_id":      groupID,
			"user_id":       goalUserID,
			"special_title": "",
		},
		Echo: requestID,
	}
}
func MakeSetGroupAddRequest(flag string, subType model.SubType, approve bool, reason string) model.Message {
	params := map[string]any{
		"flag":     flag,
		"sub_type": subType.String(),
		"approve":  approve,
	}
	if reason != "" {
		params["reason"] = reason
	}
	return model.Message{
		Action: "set_group_add_request",
		Params: params,
	}
}
func MakeFriendAddRequest(flag string, approve bool) model.Message {
	return model.Message{
		Action: "set_friend_add_request",
		Params: map[string]any{
			"flag":    flag,
			"approve": approve,
		},
	}
}
func MakeSetFriendRemark(goalUserID int64, requestID string, remark string) model.Message {
	return model.Message{
		Action: "set_friend_remark",
		Params: map[string]any{
			"user_id": goalUserID,
			"remark":  remark,
		},
		Echo: requestID,
	}
}
func MakeDeleteMessage(messageID int64, requestID string) model.Message {
	return model.Message{
		Action: "delete_message",
		Params: map[string]any{
			"message_id": messageID,
		},
		Echo: requestID,
	}
}
func MakeGetMessage(messageID int64, requestID string) model.Message {
	return model.Message{
		Action: "get_message",
		Params: map[string]any{
			"message_id": messageID,
		},
		Echo: requestID,
	}
}
