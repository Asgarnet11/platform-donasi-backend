package http

import "github.com/gin-gonic/gin"

func APIResponse(c *gin.Context, message string, statusCode int, data interface{}) {
	c.JSON(statusCode, gin.H{
		"message": message,
		"data":    data,
	})
}

func APIError(c *gin.Context, message string, statusCode int, err error) {
	c.AbortWithStatusJSON(statusCode, gin.H{
		"message": message,
		"error":   err.Error(),
	})
}
