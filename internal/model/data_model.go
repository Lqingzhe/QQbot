package model

import (
	"time"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

type WebsocketMessage struct {
	MessageType int
	Message     []byte
}
type MemoryModel struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	SessionID int64 `gorm:"index:session_id;column:session_id"`
	IsPrivate bool  `gorm:"index:session_id;column:is_private"`

	MemoryID         int64           `gorm:"column:memory_id"`
	Content          string          `gorm:"type:text;column:content"`
	Vector           pgvector.Vector `gorm:"type:vector(768)"`
	CatchTimes       int64           `gorm:"column:catch_times"`
	TypeBaseWeight   float32         `gorm:"type:float;column:type_base_weight"`
	Type             string          `gorm:"-"`
	VectorSimilarity float32         `gorm:"column:vector_similarity;->"`
}

func (_ *MemoryModel) TableName() string {
	return "memory_models"
}

type MessageData struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	SessionID         int64  `gorm:"index:session_id;column:session_id"`
	MessageID         int64  `gorm:"column:message_id"`
	RequestID         string `gorm:"index:request_id;column:request_id"`
	IsPrivate         bool   `gorm:"index:session_id;column:is_private"`
	IsNeedLLMConsumer bool   `gorm:"column:is_need_llm_consumer"`
	IsBotSelf         bool   `gorm:"column:is_bot_self"`
	SendUserID        int64  `gorm:"column:send_user_id"`
	Content           string `gorm:"type:text;column:content"`
}

func (_ *MessageData) TableName() string {
	return "message_datas"
}

type ChatCacheModel struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	SessionID  int64  `gorm:"index:session_id;column:session_id"`
	IsPrivate  bool   `gorm:"index:session_id;column:is_private;"`
	Data       []byte `gorm:"type:bytes;serializer:gob;column:data"`
	TokenCount int64  `gorm:"column:token_count"`
	//LastMessageID int64
}

func (_ *ChatCacheModel) TableName() string {
	return "chat_cache_models"
}
