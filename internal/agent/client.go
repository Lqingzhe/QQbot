package agent

import (
	"context"
	"fmt"
	"sync"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

const maxHistoryRounds = 30

var (
	chatModel    model.ChatModel
	historyStore *HistoryStore
)

type HistoryStore struct {
	mu       sync.RWMutex
	historys map[string][]*schema.Message
}

func NewHistoryStore() *HistoryStore {
	return &HistoryStore{
		historys: make(map[string][]*schema.Message),
	}
}

func (h *HistoryStore) Get(sessionID string) []*schema.Message {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.historys[sessionID]
}

func (h *HistoryStore) Append(sessionID string, msgs ...*schema.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.historys[sessionID] = append(h.historys[sessionID], msgs...)
	// maxHistoryRounds rounds, each round has user + assistant = 2 messages
	maxMsgs := maxHistoryRounds * 2
	if len(h.historys[sessionID]) > maxMsgs {
		h.historys[sessionID] = h.historys[sessionID][len(h.historys[sessionID])-maxMsgs:]
	}
}

func (h *HistoryStore) Clear(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.historys, sessionID)
}

func init() {
	historyStore = NewHistoryStore()
	chatModel = mustCreateChatModel()
}

func mustCreateChatModel() model.ChatModel {
	m, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		Model:   ModelName,
		APIKey:  APIKey,
		BaseURL: APIURL,
	})
	if err != nil {
		panic("agent: failed to create chat model: " + err.Error())
	}
	return m
}

func BuildSessionID(isPrivate bool, targetID int64) string {
	prefix := "group"
	if isPrivate {
		prefix = "private"
	}
	return fmt.Sprintf("%s_%d", prefix, targetID)
}

func CallLLM(ctx context.Context, sessionID string, userMessage string) (string, error) {
	userMsg := schema.UserMessage(userMessage)

	history := historyStore.Get(sessionID)
	msgs := make([]*schema.Message, 0, len(history)+2)
	msgs = append(msgs, schema.SystemMessage(Prompt))
	msgs = append(msgs, history...)
	msgs = append(msgs, userMsg)

	resp, err := chatModel.Generate(ctx, msgs)
	if err != nil {
		return "", err
	}

	historyStore.Append(sessionID, userMsg, resp)

	return resp.Content, nil
}