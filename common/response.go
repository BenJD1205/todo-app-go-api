package common

import "github.com/gin-gonic/gin"

func RespondData(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func RespondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func RespondSuccess(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"message": message,
		"success": true,
	})
}
