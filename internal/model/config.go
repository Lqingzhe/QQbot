package model

import "time"

type Config struct {
	Global        GlobalConfig
	Api           ApiConfig
	Handler       HandlerConfig
	Service       ServiceConfig
	Dao           DBConfig
	Agent         AgentConfig
	ResponserList []Responser
}
type Responser struct {
	QQid      int64
	IsPrivate bool
}
type ServiceConfig struct {
	SelfQQ               int64
	ChannelLength        int64
	TimeoutSec           int64
	ReplyMessageHub      ReplyMessageHub
	DBChoseVectorSimilar float32
}
type ReplyMessageHub struct {
	Poke []string
}
type HandlerConfig struct {
	ChannelLength int64
	Websocket     WebsocketConfig
}
type WebsocketConfig struct {
	Host  string
	Port  string
	Token string
}
type ApiConfig struct {
	ListenerPost int64
}
type GlobalConfig struct {
	DeviceID int
}
type DBConfig struct {
	PgConfig    PgVectorConfig
	RedisConfig RedisConfig
}
type PgVectorConfig struct {
	Username    string
	Password    string
	Host        string
	Port        string
	MessageList int64
}
type RedisConfig struct {
	Host      string
	Port      string
	Password  string
	CacheTime time.Duration
}

type AgentConfig struct {
	ChatLLM   ChatLLMConfig
	Embedding EmbeddingConfig
}
type ChatLLMConfig struct {
	URL            string
	APIKey         string
	ModelName      string
	SpareURL       string
	SpareAPIKey    string
	SpareModelName string
	MaxThinkStep   int
	Promote        string
}
type EmbeddingConfig struct {
	URL       string
	APIKey    string
	ModelName string
}
