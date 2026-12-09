package webcontrol

import "github.com/gin-gonic/gin"

func (i *Manager) AgentGet(c *gin.Context) {}

//chatLLm

func (i *Manager) AgentChatLLMGet(c *gin.Context)                {}
func (i *Manager) AgentChatLLMSetMainConfig(c *gin.Context)      {}
func (i *Manager) AgentChatLLMSetSpareConfig(c *gin.Context)     {}
func (i *Manager) AgentChatLLMDeleteSpareConfig(c *gin.Context)  {}
func (i *Manager) AgentChatLLMSetMaxThinkStep(c *gin.Context)    {}
func (i *Manager) AgentChatLLMSetPrompt(c *gin.Context)          {}
func (i *Manager) AgentChatLLMMaxTokenLimit(c *gin.Context)      {}
func (i *Manager) AgentChatLLMSetMaxMessageCount(c *gin.Context) {}

//embedding

func (i *Manager) AgentEmbeddingGet(c *gin.Context)       {}
func (i *Manager) AgentEmbeddingSetConfig(c *gin.Context) {}

//memory

func (i *Manager) AgentMemoryGet(c *gin.Context)                    {}
func (i *Manager) AgentMemorySetMainConfig(c *gin.Context)          {}
func (i *Manager) AgentMemorySetSpareConfig(c *gin.Context)         {}
func (i *Manager) AgentMemoryDeleteSpareConfig(c *gin.Context)      {}
func (i *Manager) AgentMemorySetCompressPrompt(c *gin.Context)      {}
func (i *Manager) AgentMemorySetDistillPrompt(c *gin.Context)       {}
func (i *Manager) AgentMemorySetDeadlineChooseScore(c *gin.Context) {}
func (i *Manager) AgentMemorySetTimeoutScore(c *gin.Context)        {}

//repeat

func (i *Manager) AgentRepeatGet(c *gin.Context)                    {}
func (i *Manager) AgentRepeatSetMainConfig(c *gin.Context)          {}
func (i *Manager) AgentRepeatSetSpareConfig(c *gin.Context)         {}
func (i *Manager) AgentRepeatDeleteConfig(c *gin.Context)           {}
func (i *Manager) AgentRepeatSetPrompt(c *gin.Context)              {}
func (i *Manager) AgentRepeatSetDeadlineRepeatScore(c *gin.Context) {}
