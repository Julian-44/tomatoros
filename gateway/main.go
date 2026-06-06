package main

import (
    "fmt"
    "log"
    "os"
    "strings"

    "gateway/middleware"
    "gateway/proxy"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    _ = godotenv.Load()

    hostname, err := os.Hostname()
    if err != nil {
        log.Printf("Failed to get hostname: %v, fallback to localhost", err)
        hostname = "localhost"
    }
    hostname = strings.ToLower(strings.Split(hostname, ".")[0])

    defaultAuthURL := fmt.Sprintf("http://%s.local:8081", hostname)
    defaultVideoURL := fmt.Sprintf("http://%s.local:8080", hostname)

    authURL := getEnv("AUTH_SERVER_URL", defaultAuthURL)
    videoURL := getEnv("VIDEO_SERVER_URL", defaultVideoURL)

    staticDir := getEnv("STATIC_DIR", "./static")
    port := getEnv("PORT", "3000")
    accessSecret := getEnv("ACCESS_SECRET", "your-access-secret-key")

    gin.SetMode(gin.ReleaseMode)
    r := gin.New()
    r.Use(gin.Logger(), gin.Recovery())
    r.Use(middleware.CORS()) // ваш готовый CORS middleware

    // Статика
    r.Static("/static", staticDir)
    r.GET("/", func(c *gin.Context) {
        c.File(staticDir + "/index.html")
    })
    r.GET("/video/:id", func(c *gin.Context) {
        c.File(staticDir + "/player.html")
    })

    // Прокси авторизации (без удаления префикса)
    authProxy := proxy.NewReverseProxy(authURL)
    r.Any("/api/auth/*path", gin.WrapH(authProxy))

    // Прокси для видео — удаляем ТОЛЬКО /api
    videoProxy := proxy.NewReverseProxy(videoURL, "/api")

    // Публичные маршруты видео
    r.GET("/api/videos", gin.WrapH(videoProxy))
    r.GET("/api/videos/:id", gin.WrapH(videoProxy))
    r.GET("/api/videos/:id/thumbnail", gin.WrapH(videoProxy))
    r.GET("/api/videos/:id/stats", gin.WrapH(videoProxy))
    r.GET("/api/videos/:id/comments", gin.WrapH(videoProxy))
    r.POST("/api/videos/:id/view", gin.WrapH(videoProxy))

    // HLS (публичный)
    r.Any("/api/hls/*path", gin.WrapH(videoProxy))

    // Приватные маршруты (требуют авторизации)
    authRequiredGroup := r.Group("/api/videos")
    authRequiredGroup.Use(middleware.AuthRequired(accessSecret))
    {
        authRequiredGroup.POST("/upload", gin.WrapH(videoProxy))
        authRequiredGroup.POST("/:id/like", gin.WrapH(videoProxy))
        authRequiredGroup.POST("/:id/share", gin.WrapH(videoProxy))
        authRequiredGroup.POST("/:id/comments", gin.WrapH(videoProxy))
    }

    log.Printf("Hostname: %s.local", hostname)
    log.Printf("AUTH_SERVER_URL: %s", authURL)
    log.Printf("VIDEO_SERVER_URL: %s", videoURL)
    log.Printf("Gateway running on :%s", port)

    r.Run(":" + port)
}

func getEnv(key, fallback string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return fallback
}