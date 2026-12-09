package model

import "time"

type Config struct {
	Global        GlobalConfig  `yaml:"global"`
	Api           ApiConfig     `yaml:"api"`
	Handler       HandlerConfig `yaml:"handler"`
	Service       ServiceConfig `yaml:"service"`
	Dao           DBConfig      `yaml:"dao"`
	Agent         AgentConfig   `yaml:"agent"`
	ResponserList []Responser   `yaml:"responserList"`
}

type GlobalConfig struct {
	DeviceID   int    `yaml:"deviceID"`
	LoginToken string `yaml:"loginToken"`
}

type ApiConfig struct {
	ListenerPost int64 `yaml:"listenerPost"`
}

type HandlerConfig struct {
	MessageCacheLength int64           `yaml:"messageCacheLength"`
	Websocket          WebsocketConfig `yaml:"websocket"`
}
type WebsocketConfig struct {
	Host  string `yaml:"host"`
	Port  string `yaml:"port"`
	Token string `yaml:"token"`
}

type ServiceConfig struct {
	SelfQQ               int64           `yaml:"selfQQ"`
	ManagerQQ            int64           `yaml:"managerQQ"`
	ChannelLength        int64           `yaml:"channelLength"`
	TimeoutSec           int64           `yaml:"timeoutSec"`
	ReplyMessageHub      ReplyMessageHub `yaml:"replyMessageHub"`
	DBChoseVectorSimilar float32         `yaml:"dbChoseVectorSimilar"`
}
type ReplyMessageHub struct {
	Poke         []string `yaml:"poke"`
	HelloMessage string   `yaml:"helloMessage"`
	ByeMessage   string   `yaml:"byeMessage"`
}

type DBConfig struct {
	PgConfig    PgVectorConfig `yaml:"pgConfig"`
	RedisConfig RedisConfig    `yaml:"redisConfig"`
}
type PgVectorConfig struct {
	Username          string `yaml:"username"`
	Password          string `yaml:"password"`
	Host              string `yaml:"host"`
	Port              string `yaml:"port"`
	MessageCreateList int64  `yaml:"messageCreateList"`
	MemoryLimit       int64  `yaml:"memoryLimit"`
}
type RedisConfig struct {
	Host      string        `yaml:"host"`
	Port      string        `yaml:"port"`
	Password  string        `yaml:"password"`
	CacheTime time.Duration `yaml:"cacheTime"`
}

type AgentConfig struct {
	ChatLLM   ChatLLMConfig   `yaml:"chatLLM"`
	Embedding EmbeddingConfig `yaml:"embedding"`
	Memory    MemoryConfig    `yaml:"memory"`
	Repeat    RepeatConfig    `yaml:"repeat"`
}
type ChatLLMConfig struct {
	URL             string `yaml:"url"`
	APIKey          string `yaml:"apiKey"`
	ModelName       string `yaml:"modelName"`
	SpareURL        string `yaml:"spareURL"`
	SpareAPIKey     string `yaml:"spareAPIKey"`
	SpareModelName  string `yaml:"spareModelName"`
	MaxThinkStep    int64  `yaml:"maxThinkStep"`
	Prompt          string `yaml:"prompt"`
	MaxTokenLimit   int64  `yaml:"maxTokenLimit"`
	MaxMessageCount int64  `yaml:"maxMessageCount"`
}
type EmbeddingConfig struct {
	URL         string        `yaml:"url"`
	APIKey      string        `yaml:"apiKey"`
	ModelName   string        `yaml:"modelName"`
	HttpTimeout time.Duration `yaml:"httpTimeout"`
}
type MemoryConfig struct {
	URL            string `yaml:"url"`
	APIKey         string `yaml:"apiKey"`
	ModelName      string `yaml:"modelName"`
	SpareURL       string `yaml:"spareURL"`
	SpareAPIKey    string `yaml:"spareAPIKey"`
	SpareModelName string `yaml:"spareModelName"`
	CompressPrompt string `yaml:"compressPrompt"`
	DistillPrompt  string `yaml:"distillPrompt"`
	//MaxThinkStep        int64
	DeadlingChooseScore float64 `yaml:"deadlingChooseScore"`
	TimeoutScore        float64 `yaml:"timeoutScore"`
}
type RepeatConfig struct {
	URL                 string  `yaml:"url"`
	APIKey              string  `yaml:"apiKey"`
	ModelName           string  `yaml:"modelName"`
	SpareURL            string  `yaml:"spareURL"`
	SpareAPIKey         string  `yaml:"spareAPIKey"`
	SpareModelName      string  `yaml:"spareModelName"`
	JudgeRepeatPrompt   string  `yaml:"judgeRepeatPrompt"`
	DeadlingRepeatScore float64 `yaml:"deadlingRepeatScore"`
}

type Responser struct {
	QQid      int64 `yaml:"qqid"`
	IsPrivate bool  `yaml:"isPrivate"`
}
