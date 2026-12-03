package common

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Page  int `form:"page,default=1" binding:"min=1"`
	Limit int `form:"limit,default=10" binding:"min=1,max=100"`
}

func (p Pagination) Offset() int {
	return (p.Page - 1) * p.Limit
}

func RespondPage(c *gin.Context, data any, pagination Pagination, total int64) {
	totalPages := 0
	if total > 0 {
		totalPages = int((total-1)/int64(pagination.Limit) + 1)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"pagination": gin.H{
			"page":        pagination.Page,
			"limit":       pagination.Limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}
