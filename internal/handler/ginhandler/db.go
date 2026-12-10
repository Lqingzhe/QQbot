package ginhandler

import "github.com/gin-gonic/gin"

func (i *Manager) DBGet(c *gin.Context) {

}

func (i *Manager) DBPgGet(c *gin.Context)         {}
func (i *Manager) DBPgSetUsername(c *gin.Context) {}
func (i *Manager) DBPgSetPassword(c *gin.Context) {}
func (i *Manager) DBPgSetHost(c *gin.Context)     {}
func (i *Manager) DBPgSetPort(c *gin.Context)     {}

func (i *Manager) DBRedisGet(c *gin.Context)         {}
func (i *Manager) DBRedisSetHost(c *gin.Context)     {}
func (i *Manager) DBRedisSetPort(c *gin.Context)     {}
func (i *Manager) DBRedisSetPassword(c *gin.Context) {}
