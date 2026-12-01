package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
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
			items.GET("")
			items.GET("/:id")
			items.POST("", CreateItem(db))
			items.PUT("/:id")
			items.DELETE("/:id")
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
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		todo := TodoItem{
			Title:       item.Title,
			Description: item.Description,
			Status:      item.Status,
		}
		if err := db.Create(&todo).Error; err != nil {
			log.Printf("failed to create todo item: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create todo item"})
			return
		}

		c.JSON(http.StatusCreated, todo)
	}
}
