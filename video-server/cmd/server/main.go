package main

import (
	"database/sql"
	"log"
	"os"

	"video-server/internal/handler"
	"video-server/internal/repository/sqlite" // изменён импорт
	"video-server/internal/service"
	"path/filepath"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3" // драйвер SQLite
)

func main() {
	// Путь к файлу БД
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./videodb.db"
	}
	// DSN для SQLite
	dbURL := "file:" + dbPath + "?cache=shared&mode=rwc"
	db, err := sql.Open("sqlite3", dbURL)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatalf("БД не отвечает: %v", err)
	}

	// Миграция таблицы
	if err := sqlite.Migrate(db); err != nil {
		log.Fatalf("Ошибка миграции: %v", err)
	}

	// Инициализация слоёв
	storagePath, err := filepath.Abs("storage/videos")
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
	}
	os.MkdirAll(storagePath, 0755)

	videoRepo := sqlite.NewVideoRepository(db) // изменён вызов
	videoService := service.NewVideoService(videoRepo, storagePath)
	videoHandler := handler.NewVideoHandler(videoService)

	// Настройка Gin
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	r.MaxMultipartMemory = 32 << 20
	videoHandler.RegisterRoutes(r)

	log.Println("Сервер запущен на :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
