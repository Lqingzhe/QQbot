package ginhandler

import (
	"net/http"
	"qqbot/internal/model"
	"qqbot/internal/service/qqbotservice"

	"github.com/Lqingzhe/go-common-tool/closer"
	newerror "github.com/Lqingzhe/go-common-tool/error"
	"github.com/gin-gonic/gin"
)

// 用于后台修改bot运行时的行为
type Manager struct {
	Config     *model.Config
	Closer     *closer.Manager
	botService *qqbotservice.Service
}

func NewControl(config *model.Config, Closer *closer.Manager, botService *qqbotservice.Service) *Manager {
	return &Manager{
		Config:     config,
		Closer:     Closer,
		botService: botService,
	}
}

func (i *Manager) Close(c *gin.Context) {

}
func (i *Manager) Help(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":    newerror.CodeSuccess,
		"message": "success",
		"data": gin.H{
			"message": "a page to help you",
		},
	})
}
