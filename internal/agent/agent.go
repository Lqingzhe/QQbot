package agent

import (
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"io"
	"net/http"
	"qqbot/internal/agent/chatllm"
	"qqbot/internal/agent/embedding"
	"qqbot/internal/agent/isrepeat"
	"qqbot/internal/agent/memory"
	"qqbot/internal/dao"
	chatcache "qqbot/internal/dao/chatcontextcache"
	"qqbot/internal/dao/chatcontextdb"
	memorydao "qqbot/internal/dao/memory"
	messagedao "qqbot/internal/dao/message"
	"qqbot/internal/model"
	until "qqbot/internal/tool"
	"time"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	newlog "github.com/Lqingzhe/go-common-tool/log"
	"github.com/bwmarrin/snowflake"
	"github.com/cloudwego/eino/schema"
	"github.com/pgvector/pgvector-go"
)

//func init() {
//	gob.Register(&schema.Message{})
//}

type Agent struct {
	Config      *model.Config
	Logger      newlog.Logger
	Snowflake   *snowflake.Node
	DBContext   *dao.DBContext
	ChatLLM     *chatllm.LLM
	Embedding   *embedding.EmbeddingModel
	Memory      *memory.MemoryManager
	JudgeRepeat *isrepeat.RepeatModel
}

func NewAgent(config *model.Config, logger newlog.Logger, dbContext *dao.DBContext, snowFlake *snowflake.Node, chatLLM *chatllm.LLM, embedding *embedding.EmbeddingModel, memoryManager *memory.MemoryManager, isRepeat *isrepeat.RepeatModel) *Agent {
	return &Agent{
		Config:      config,
		Logger:      logger,
		Snowflake:   snowFlake,
		DBContext:   dbContext,
		ChatLLM:     chatLLM,
		Embedding:   embedding,
		Memory:      memoryManager,
		JudgeRepeat: isRepeat,
	}
}

func (i *Agent) ResetMemory(ctx context.Context, sessionID int64, isPrivate bool) (*chatcontextdb.ContextInfo, bool, error) {
	var finalErr error
	contextDB := chatcontextdb.NewContextInfo()
	if isPrivate {
		contextDB = contextDB.GetPrivateData(sessionID)
	} else {
		contextDB = contextDB.GetGroupData(sessionID)
	}
	contextDB, exist, err := commondao.Get(ctx, i.DBContext, contextDB)
	if newerror.WhetherInterrupt(err, &finalErr) {
		return nil, false, finalErr
	}
	if !exist {
		return nil, false, nil
	}
	return contextDB, exist, nil
} //从postgreSQL中重新获取上下文

func (i *Agent) Chat(ctx context.Context, message string, sessionID int64, isPrivate bool, isMustReply bool) (repeatMessage string, err error) {
	defer func() {
		err = newerror.TranslateError(err).AddErrorTrace("agent:Chat")
	}()
	var finalErr error
	var chatContext *model.ChatCacheModel
	var IsNeedWriteBackDB bool
	var IsNeedWriteBackCache bool
	ChatContextCache := chatcache.NewContextInfo()
	if isPrivate {
		ChatContextCache = ChatContextCache.GetPrivateData(sessionID)
	} else {
		ChatContextCache = ChatContextCache.GetGroupData(sessionID)
	}
	_, exist, err := commondao.Get(ctx, i.DBContext, ChatContextCache)
	var isNeedReadBackMessageDB bool
	if err != nil {
		finalErr = err
		//发生错误,回源
		IsNeedWriteBackDB = true
		ChatContextDB, exist, err := i.ResetMemory(ctx, sessionID, isPrivate)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		isNeedReadBackMessageDB = true
		if exist {
			//缓存挂了，数据库的二进制数据不完整
			chatContext = ChatContextDB.GotInfo
		} else {
			//缓存挂了，数据库无数据，未触发压缩
			chatContext = &model.ChatCacheModel{
				SessionID:  sessionID,
				IsPrivate:  isPrivate,
				Data:       make([]byte, 0),
				TokenCount: 0,
			}
		}
	} else if !exist {
		IsNeedWriteBackCache = true
		ChatContextDB, exist, err := i.ResetMemory(ctx, sessionID, isPrivate)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		isNeedReadBackMessageDB = true
		if exist {
			chatContext = ChatContextDB.GotInfo
		} else {
			chatContext = &model.ChatCacheModel{
				SessionID:  sessionID,
				IsPrivate:  isPrivate,
				Data:       make([]byte, 0),
				TokenCount: 0,
			}
		}
	} else {
		IsNeedWriteBackCache = true
		chatContext = ChatContextCache.GotInfo
	}
	var messageContext []*schema.Message
	buf := bytes.NewBuffer(chatContext.Data)
	err = gob.NewDecoder(buf).Decode(&messageContext)
	if err != nil {
		if errors.Is(err, io.EOF) {
			messageContext = make([]*schema.Message, 0)
		} else {
			return "", newerror.MakeError(newerror.CodeInternalError, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "Internal Error")
		}
	}
	if messageContext == nil {
		messageContext = make([]*schema.Message, 0)
	}
	if isNeedReadBackMessageDB {
		messageDao := messagedao.NewMessageInfo().GetWithCreateAt(sessionID, isPrivate, chatContext.UpdatedAt)
		_, exist, err = commondao.Get(ctx, i.DBContext, messageDao)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		if exist {
			for _, data := range messageDao.GotInfo {
				if !data.IsNeedLLMConsumer {
					continue
				}
				if data.IsBotSelf {
					messageContext = append(messageContext, schema.AssistantMessage(data.Content, nil))
				} else {
					messageContext = append(messageContext, schema.UserMessage(data.Content))
				}
				chatContext.TokenCount += until.EstimateTextTokens(data.Content)
			}
		}
	}
	chatContext.TokenCount += until.EstimateTextTokens(message)
	messageContext = append(messageContext, schema.UserMessage(message))
	rawMessageLen := len(messageContext)
	//判断是否需要回复
	isNeedReply := true
	if !isMustReply {
		isNeedReply, err = i.JudgeRepeat.IsNeedRepeat(ctx, messageContext)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
	}
	//处理消息回复的逻辑
	if isMustReply || isNeedReply {
		//调用长期记忆检索记忆，拼入上下文
		vectors, err := i.Embedding.StringToVector(ctx, []string{message})
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}

		memoryInfo := memorydao.NewMemoryInfo().GetInfo(sessionID, isPrivate, until.F64ToF32(vectors[0]))
		_, exist, err = commondao.Get(ctx, i.DBContext, memoryInfo)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		var memoryCount int64
		if exist {
			//根据公式筛选记忆
			usefulMemory := make([]*model.MemoryModel, 0, len(memoryInfo.GotInfo)/2)
			memoryContext := make([]*schema.Message, 0, len(memoryInfo.GotInfo)/2)
			unUsefulMemory := make([]*model.MemoryModel, 0, len(memoryInfo.GotInfo)/2)
			for _, data := range memoryInfo.GotInfo {
				if score := until.WhetherChooseMemory(data.VectorSimilarity, data.TypeBaseWeight, memory.TypeBaseWeight(data.TypeBaseWeight).DecayRate(), data.UpdatedAt, data.CatchTimes); score > i.Config.Agent.Memory.DeadlingChooseScore {
					memoryCount++
					memoryContext = append(memoryContext, schema.SystemMessage(data.Content))
					data.CatchTimes++
					usefulMemory = append(usefulMemory, data)
				} else if score < i.Config.Agent.Memory.TimeoutScore {
					unUsefulMemory = append(unUsefulMemory, data)
				}
			}
			go i.cleanTimeMemory(ctx, unUsefulMemory) //异步清理过期记忆
			messageContext = append(memoryContext, messageContext...)
			if len(usefulMemory) > 0 {
				memoryInfo.SetInfo(usefulMemory)
				_, err = commondao.Update(ctx, i.DBContext, memoryInfo) //更新记忆的获取次数
				if newerror.WhetherInterrupt(err, &finalErr) {
					return "", finalErr
				}
			}
		}
		var addMessageCount, addTokenCount int64
		repeatMessage, messageContext, addMessageCount, addTokenCount, err = i.ChatLLM.GenerateChat(ctx, messageContext)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		rawMessageLen += int(addMessageCount)
		//处理token计数
		chatContext.TokenCount += addTokenCount
		//从上下文中剔除长期记忆部分
		newMessageContext := make([]*schema.Message, 0, int64(rawMessageLen)+1+addMessageCount)
		newMessageContext = append(newMessageContext, messageContext[memoryCount:]...)
		messageContext = newMessageContext
	}
	//处理记忆压缩
	if chatContext.TokenCount > i.Config.Agent.ChatLLM.MaxTokenLimit || int64(rawMessageLen) > i.Config.Agent.ChatLLM.MaxMessageCount {
		IsNeedWriteBackDB = true
		//提取长期记忆
		datas, err := i.Memory.Distill(ctx, messageContext, 3)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		messages := make([]string, len(datas))
		for size := range datas {
			data := datas[size]
			data.TypeBaseWeight = memory.StringToTypeBaseWeight(data.Type).F32()
			data.IsPrivate = isPrivate
			data.SessionID = sessionID
			data.MemoryID = i.Snowflake.Generate().Int64()
			messages[size] = data.Content
		}
		vectors, err := i.Embedding.StringToVector(ctx, messages)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		if len(vectors) != len(messages) {
			return "", newerror.MakeError(newerror.CodeInvalidParam, errors.New("Embedding Vectors Number Is Wrong"), newerror.LevelError)
		}
		for size := range messages {
			datas[size].Vector = pgvector.NewVector(until.F64ToF32(vectors[size]))
		}
		memoryInfo := memorydao.NewMemoryInfo().SetInfo(datas)
		err = commondao.Set(ctx, i.DBContext, memoryInfo)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		//压缩记忆
		outMessage, err := i.Memory.Compress(ctx, messageContext)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
		messageContext = outMessage
		chatContext.TokenCount = until.EstimateTextTokens(outMessage[0].Content)
	}
	//gob序列化
	buf = new(bytes.Buffer)
	enc := gob.NewEncoder(buf)
	err = enc.Encode(messageContext)
	if err != nil {
		return "", newerror.MakeError(newerror.CodeInternalError, err, newerror.LevelWarn).SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	//更新chatContext的数据
	chatContext.Data = buf.Bytes()
	if IsNeedWriteBackDB {
		chatContextDB := chatcontextdb.NewContextInfo().SetData(*chatContext)
		err = i.setBackDB(ctx, chatContextDB)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
	}
	if IsNeedWriteBackCache {
		chatContextCache := chatcache.NewContextInfo().SetData(*chatContext)
		err = i.setBackCache(ctx, chatContextCache)
		if newerror.WhetherInterrupt(err, &finalErr) {
			return "", finalErr
		}
	}
	return repeatMessage, nil
} //传入message，调用LLM生成消息

func (i *Agent) cleanTimeMemory(ctx context.Context, data []*model.MemoryModel) {
	if data == nil || len(data) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second*10)
	defer cancel()
	traceID, ok := ctx.Value("trace_id").(string)
	if !ok {
		i.Logger.
			AddOperation("Clean Timeout Memory").
			AddError(errors.New("trace_id not found in context"), newerror.CodeInternalError).
			AddLevel(newerror.LevelError).
			Log()
	}
	memoryDao := memorydao.NewMemoryInfo().SetInfo(data)
	err := commondao.Delete(ctx, i.DBContext, memoryDao)
	if err != nil {
		i.Logger.
			AddOperation("Clean Timeout Memory").
			AddError(err, newerror.CodeDatabaseError).
			AddLevel(newerror.LevelWarn).
			AddTraceID(traceID).
			Log()
		return
	}
}
func (i *Agent) setBackDB(ctx context.Context, data *chatcontextdb.ContextInfo) error {
	exist, err := commondao.Update(ctx, i.DBContext, data)
	if err != nil {
		return err
	}
	if !exist {
		err = commondao.Set(ctx, i.DBContext, data)
		if err != nil {
			return err
		}
	}
	return nil
}
func (i *Agent) setBackCache(ctx context.Context, data *chatcache.ContextInfo) error {
	err := commondao.Set(ctx, i.DBContext, data)
	if err != nil {
		return err
	}
	return nil
}
