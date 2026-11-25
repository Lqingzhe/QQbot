package model

import (
	"time"

	"gorm.io/gorm"
)

type WebsocketMessage struct {
	MessageType int
	Message     []byte
}
type MemeryModel struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	SessionID int64
	IsPrivate bool //联合索引

	Content    string
	Vector     []float32
	CatchTimes int64
	//缺少置信度部分
}

func (_ *MemeryModel) TableName() string {
	return "memery_models"
}

type MessageData struct {
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	SessionID  int64
	MessageID  int64
	IsPrivate  bool
	SendUserID int64
	Content    string
}

func (_ *MessageData) TableName() string {
	return "message_datas"
}

type ChatCacheModel struct {
	SessionID     int64
	IsPrivate     bool
	Data          []byte
	TokenCount    int64
	LastMessageID int64
}

func (_ *ChatCacheModel) TableName() string {
	return "chat_cache_models"
}
