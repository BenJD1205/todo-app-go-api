package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"go-rest-api-course-1/common"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type TodoItem struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

type TodoItemInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Status      string `json:"status" binding:"required,oneof=pending in_progress completed"`
}

type TodoItemUpdate struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

type TodoQuery struct {
	common.Pagination
	Status string `form:"status"`
	Search string `form:"search"`
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("failed to load .env: %v", err)
	}

	db, err := connectDatabase()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get database connection pool: %v", err)
	}
	defer sqlDB.Close()

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	if err := db.AutoMigrate(&TodoItem{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	//Routes
	v1 := r.Group("/v1")
	{
		items := v1.Group("/items")
		{
			items.GET("", GetAllItems(db))
			items.GET("/:id", GetItem(db))
			items.POST("", CreateItem(db))
			items.PATCH("/:id", UpdateItem(db))
			items.DELETE("/:id", DeleteItem(db))
		}
	}

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func connectDatabase() (*gorm.DB, error) {
	user, err := requiredEnv("MYSQL_USER")
	if err != nil {
		return nil, err
	}
	password, err := requiredEnv("MYSQL_PASSWORD")
	if err != nil {
		return nil, err
	}
	database, err := requiredEnv("MYSQL_DATABASE")
	if err != nil {
		return nil, err
	}

	host := strings.TrimSpace(os.Getenv("MYSQL_HOST"))
	if host == "" {
		host = "127.0.0.1"
	}
	port := strings.TrimSpace(os.Getenv("MYSQL_PORT"))
	if port == "" {
		port = "3306"
	}

	mysqlConfig := mysql.Config{
		User:      user,
		Passwd:    password,
		Net:       "tcp",
		Addr:      net.JoinHostPort(host, port),
		DBName:    database,
		ParseTime: true,
		Loc:       time.Local,
		Timeout:   5 * time.Second,
	}

	return gorm.Open(gormmysql.Open(mysqlConfig.FormatDSN()), &gorm.Config{})
}

func requiredEnv(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", errors.New(key + " must be set")
	}
	return value, nil
}

func CreateItem(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var item TodoItemInput
		if err := c.ShouldBindJSON(&item); err != nil {
			common.RespondError(c, http.StatusBadRequest, err.Error())
			return
		}

		todo := TodoItem{
			Title:       item.Title,
			Description: item.Description,
			Status:      item.Status,
		}
		if err := db.Create(&todo).Error; err != nil {
			log.Printf("failed to create todo item: %v", err)
			common.RespondError(c, http.StatusInternalServerError, "failed to create todo item")
			return
		}

		common.RespondData(c, http.StatusCreated, todo)
	}
}

func GetItem(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			common.RespondError(c, http.StatusBadRequest, common.InvalidTodoItemID)
			return
		}

		var item TodoItem

		err = db.WithContext(c.Request.Context()).
			First(&item, id).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				common.RespondError(c, http.StatusNotFound, common.TodoItemNotFound)
				return
			}

			log.Printf("failed to get todo item: %v", err)

			common.RespondError(c, http.StatusInternalServerError, "failed to get todo item")
			return
		}

		common.RespondData(c, http.StatusOK, item)
	}
}

func DeleteItem(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			common.RespondError(c, http.StatusBadRequest, common.InvalidTodoItemID)
			return
		}

		result := db.WithContext(c.Request.Context()).
			Where("id = ?", id).
			Delete(&TodoItem{})

		if result.Error != nil {
			log.Printf("failed to delete todo item id=%d: %v", id, result.Error)
			common.RespondError(c, http.StatusInternalServerError, "failed to delete todo item")
			return
		}

		if result.RowsAffected == 0 {
			common.RespondError(c, http.StatusNotFound, common.TodoItemNotFound)
			return
		}

		common.RespondSuccess(c, http.StatusOK, "todo item deleted successfully")
	}
}

func UpdateItem(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			common.RespondError(c, http.StatusBadRequest, common.InvalidTodoItemID)
			return
		}

		var item TodoItemUpdate
		if err := c.ShouldBindJSON(&item); err != nil {
			common.RespondError(c, http.StatusBadRequest, err.Error())
			return
		}

		updates := map[string]any{
			"title":       item.Title,
			"description": item.Description,
			"status":      item.Status,
		}

		result := db.WithContext(c.Request.Context()).
			Model(&TodoItem{}).
			Where("id = ?", id).
			Updates(updates)

		if result.Error != nil {
			log.Printf("failed to update todo item id=%d: %v", id, result.Error)
			common.RespondError(c, http.StatusInternalServerError, "failed to update todo item")
			return
		}

		if result.RowsAffected == 0 {
			common.RespondError(c, http.StatusNotFound, common.TodoItemNotFound)
			return
		}

		common.RespondSuccess(c, http.StatusOK, "todo item updated successfully")
	}
}

func GetAllItems(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var query TodoQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			common.RespondError(c, http.StatusBadRequest, "invalid query parameters")
			return
		}

		ctx := c.Request.Context()
		baseQuery := db.WithContext(ctx).Model(&TodoItem{})

		if query.Status != "" {
			baseQuery = baseQuery.Where("status = ?", query.Status)
		}

		if query.Search != "" {
			baseQuery = baseQuery.Where("title LIKE ?", "%"+query.Search+"%")
		}

		var total int64
		if err := baseQuery.Count(&total).Error; err != nil {
			log.Printf("failed to count todo items: %v", err)
			common.RespondError(c, http.StatusInternalServerError, "failed to count todo items")
			return
		}

		offset := query.Offset()
		items := make([]TodoItem, 0)

		if err := baseQuery.
			Order("id DESC").
			Offset(offset).
			Limit(query.Limit).
			Find(&items).Error; err != nil {
			log.Printf("failed to get todo items: %v", err)
			common.RespondError(c, http.StatusInternalServerError, "failed to get todo items")
			return
		}

		common.RespondPage(c, items, query.Pagination, total)
	}
}
