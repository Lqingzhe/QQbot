package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
)

func WithContext(ctx context.Context) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.WithContext(ctx)
		c.Next()
	}
}
