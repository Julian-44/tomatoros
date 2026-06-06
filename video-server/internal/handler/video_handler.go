package handler

import (
    "net/http"
    "path/filepath"
    "strings"
    "os"
    "strconv"
    "video-server/internal/domain"
    "video-server/internal/service"

    "github.com/gin-gonic/gin"
)

type VideoHandler struct {
    service *service.VideoService
}

func NewVideoHandler(s *service.VideoService) *VideoHandler {
    return &VideoHandler{service: s}
}

func (h *VideoHandler) RegisterRoutes(r *gin.Engine) {
    r.POST("/upload", h.UploadVideo)               // прямой доступ
    r.POST("/videos/upload", h.UploadVideo)        // через gateway (после удаления /api)
    r.GET("/videos/:id", h.GetVideo)
    r.GET("/videos/:id/thumbnail", h.GetThumbnail)
    r.GET("/videos", h.ListVideos)
    r.GET("/hls/:id/*filepath", h.ServeHLS)
    r.GET("/videos/:id/stats", h.GetVideoStats)
    r.POST("/videos/:id/view", h.IncrementViews)
    r.POST("/videos/:id/share", h.IncrementShares)
    r.POST("/videos/:id/like", h.ToggleLike)
    r.POST("/videos/:id/comments", h.PostComment)
    r.GET("/videos/:id/comments", h.GetComments)
}

// ServeHLS отдаёт HLS-плейлисты и сегменты
func (h *VideoHandler) ServeHLS(c *gin.Context) {
    videoID := c.Param("id")
    reqPath := c.Param("filepath")

    if reqPath == "" || reqPath == "/" {
        reqPath = "master.m3u8"
    } else {
        reqPath = strings.TrimPrefix(reqPath, "/")
    }

    baseStorage := h.service.GetStoragePath()
    hlsDir := filepath.Join(baseStorage, "hls", videoID)
    fullPath := filepath.Join(hlsDir, reqPath)

    cleanFull, err := filepath.Abs(fullPath)
    if err != nil {
        c.Status(http.StatusInternalServerError)
        return
    }
    cleanHlsDir, err := filepath.Abs(hlsDir)
    if err != nil {
        c.Status(http.StatusInternalServerError)
        return
    }

    rel, err := filepath.Rel(cleanHlsDir, cleanFull)
    if err != nil || strings.Contains(rel, "..") {
        c.Status(http.StatusForbidden)
        return
    }

    if _, err := os.Stat(cleanFull); os.IsNotExist(err) {
        c.Status(http.StatusNotFound)
        return
    }

    if strings.HasSuffix(cleanFull, ".m3u8") {
        c.Header("Content-Type", "application/vnd.apple.mpegurl")
    } else if strings.HasSuffix(cleanFull, ".ts") {
        c.Header("Content-Type", "video/MP2T")
    }

    c.File(cleanFull)
}

func (h *VideoHandler) GetThumbnail(c *gin.Context) {
    id := c.Param("id")
    video, _, err := h.service.GetVideoPath(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
        return
    }
    if video.ThumbnailPath == "" {
        c.JSON(http.StatusNotFound, gin.H{"error": "thumbnail not found"})
        return
    }
    fullPath := filepath.Join(h.service.GetStoragePath(), video.ThumbnailPath)
    c.File(fullPath)
}

func (h *VideoHandler) UploadVideo(c *gin.Context) {
    title := c.PostForm("title")
    if title == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
        return
    }
    file, header, err := c.Request.FormFile("video")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "video file is required"})
        return
    }
    defer file.Close()

    video, err := h.service.SaveVideo(title, file, header.Size)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    videoURL := "http://" + c.Request.Host + "/videos/" + video.ID
    c.JSON(http.StatusCreated, gin.H{
        "message": "video uploaded",
        "url":     videoURL,
        "video":   video,
    })
}

func (h *VideoHandler) GetVideo(c *gin.Context) {
    id := c.Param("id")
    _, fullPath, err := h.service.GetVideoPath(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
        return
    }
    c.File(fullPath)
}

func (h *VideoHandler) ListVideos(c *gin.Context) {
    videos, stats, err := h.service.ListAllVideosWithStats(c.Request.Context())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    type VideoWithStats struct {
        *domain.Video
        Stats *domain.VideoStats `json:"stats"`
    }
    result := make([]VideoWithStats, len(videos))
    for i := range videos {
        result[i].Video = videos[i]
        result[i].Stats = stats[i]
    }
    c.JSON(http.StatusOK, result)
}

func (h *VideoHandler) GetVideoStats(c *gin.Context) {
    id := c.Param("id")
    stats, err := h.service.GetVideoStats(id)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, stats)
}

func (h *VideoHandler) IncrementViews(c *gin.Context) {
    id := c.Param("id")
    if err := h.service.IncrementViews(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusOK)
}

func (h *VideoHandler) IncrementShares(c *gin.Context) {
    id := c.Param("id")
    if err := h.service.IncrementShares(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusOK)
}

func (h *VideoHandler) ToggleLike(c *gin.Context) {
    videoID := c.Param("id")
    userID, ok := getUserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    var req struct {
        Type string `json:"type"`
    }
    if err := c.ShouldBindJSON(&req); err != nil || (req.Type != "like" && req.Type != "dislike") {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type"})
        return
    }
    if err := h.service.ToggleLike(videoID, userID, req.Type); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusOK)
}

func (h *VideoHandler) PostComment(c *gin.Context) {
    videoID := c.Param("id")
    userID, ok := getUserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    var req struct {
        Content string `json:"content"`
        Email   string `json:"email"`
    }
    if err := c.ShouldBindJSON(&req); err != nil || req.Content == "" || req.Email == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "content and email required"})
        return
    }
    comment, err := h.service.AddComment(videoID, userID, req.Email, req.Content)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, comment)
}

func (h *VideoHandler) GetComments(c *gin.Context) {
    videoID := c.Param("id")
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
    comments, total, err := h.service.GetComments(videoID, page, pageSize)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{
        "comments": comments,
        "total":    total,
        "page":     page,
    })
}

// helper
func getUserID(c *gin.Context) (int64, bool) {
    idStr := c.GetHeader("X-User-ID")
    if idStr == "" {
        return 0, false
    }
    id, err := strconv.ParseInt(idStr, 10, 64)
    return id, err == nil
}