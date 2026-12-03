package main

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTodoQueryBindsEmbeddedPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name      string
		query     string
		wantPage  int
		wantLimit int
		wantError bool
	}{
		{name: "defaults", wantPage: 1, wantLimit: 10},
		{name: "custom values", query: "?page=2&limit=25", wantPage: 2, wantLimit: 25},
		{name: "invalid page", query: "?page=0", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, _ := gin.CreateTestContext(httptest.NewRecorder())
			context.Request = httptest.NewRequest("GET", "/v1/items"+tt.query, nil)

			var query TodoQuery
			err := context.ShouldBindQuery(&query)
			if (err != nil) != tt.wantError {
				t.Fatalf("ShouldBindQuery() error = %v, wantError %v", err, tt.wantError)
			}
			if err != nil {
				return
			}
			if query.Page != tt.wantPage || query.Limit != tt.wantLimit {
				t.Fatalf("pagination = (%d, %d), want (%d, %d)", query.Page, query.Limit, tt.wantPage, tt.wantLimit)
			}
		})
	}
}
