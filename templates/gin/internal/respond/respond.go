package respond

import (
	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/gin/internal/middleware"
	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, status int, data any) {
	c.JSON(status, response.OK(data))
}

func Error(c *gin.Context, status int, code, message string) {
	reqID := middleware.RequestIDFromContext(c.Request.Context())
	c.AbortWithStatusJSON(status, response.Fail(code, message, reqID))
}
