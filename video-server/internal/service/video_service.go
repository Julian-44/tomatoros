package service

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
	"video-server/internal/domain"
	"video-server/internal/repository"
	"context"

	"github.com/google/uuid"
)

type VideoService struct {
	repo        repository.VideoRepository
	storagePath string
}

func NewVideoService(repo repository.VideoRepository, storagePath string) *VideoService {
	return &VideoService{repo: repo, storagePath: storagePath}
}

func (s *VideoService) SaveVideo(title string, fileContent io.Reader, fileSize int64) (*domain.Video, error) {
	id := uuid.New().String()
	fileName := id + ".mp4"
	filePath := filepath.Join(s.storagePath, fileName)

	// Сохраняем файл
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, fileContent); err != nil {
		os.Remove(filePath)
		return nil, err
	}

	// Метаданные
	duration, width, height, err := extractVideoInfo(filePath)
	if err != nil {
		os.Remove(filePath)
		return nil, err
	}

	// Генерируем превью
	thumbName, err := generateThumbnail(filePath, s.storagePath, id)
	if err != nil {
		// Превью не критично, можно залогировать и продолжить
		log.Printf("Warning: failed to generate thumbnail: %v", err)
		thumbName = ""
	}
	hlsMasterPath, err := GenerateAdaptiveHLS(filePath, filepath.Join(s.storagePath, "hls"), id)
	if err != nil {
		// логируем ошибку, но не прерываем загрузку (стриминг будет недоступен)
		log.Printf("Warning: HLS generation failed: %v", err)
		hlsMasterPath = ""
	}

	video := &domain.Video{
		ID:            id,
		Title:         title,
		FilePath:      fileName,
		ThumbnailPath: thumbName,
		HlsMasterPath: hlsMasterPath, // полный путь внутри контейнера
		FileSize:      fileSize,
		Duration:      duration,
		Width:         width,
		Height:        height,
		CreatedAt:     time.Now(),
	}

	if err := s.repo.Save(video); err != nil {
		os.Remove(filePath)
		if thumbName != "" {
			os.Remove(filepath.Join(s.storagePath, thumbName))
		}
		return nil, err
	}

	return video, nil
}
func (s *VideoService) GetVideoPath(id string) (*domain.Video, string, error) {
	video, err := s.repo.GetByID(id)
	if err != nil {
		return nil, "", err
	}
	fullPath := filepath.Join(s.storagePath, video.FilePath)
	return video, fullPath, nil
}

func (s *VideoService) GetStoragePath() string {
	return s.storagePath
}

func (s *VideoService) ListAllVideos(ctx context.Context) ([]*domain.Video, error) {
    return s.repo.ListAll(ctx)
}

func (s *VideoService) GetVideoStats(videoID string) (*domain.VideoStats, error) {
    return s.repo.GetStats(videoID)
}

func (s *VideoService) IncrementViews(videoID string) error {
    return s.repo.IncrementViews(videoID)
}

func (s *VideoService) IncrementShares(videoID string) error {
    return s.repo.IncrementShares(videoID)
}

func (s *VideoService) ToggleLike(videoID string, userID int64, likeType string) error {
    // likeType: "like", "dislike", or "" (remove)
    current, err := s.repo.GetUserLike(videoID, userID)
    if err != nil {
        return err
    }
    if current != nil && current.Type == likeType {
        // remove
        likeType = ""
    }
    err = s.repo.UpdateLike(videoID, userID, likeType)
    if err != nil {
        return err
    }
    // recalc stats from user_likes table
    return s.repo.RecalcStats(videoID)
}

func (s *VideoService) AddComment(videoID string, userID int64, userEmail, content string) (*domain.Comment, error) {
    comment := &domain.Comment{
        VideoID:   videoID,
        UserID:    userID,
        UserEmail: userEmail,
        Content:   content,
    }
    err := s.repo.AddComment(comment)
    return comment, err
}

func (s *VideoService) GetComments(videoID string, page, pageSize int) ([]*domain.Comment, int, error) {
    offset := (page - 1) * pageSize
    return s.repo.GetComments(videoID, pageSize, offset)
}

func (s *VideoService) ListAllVideosWithStats(ctx context.Context) ([]*domain.Video, []*domain.VideoStats, error) {
    return s.repo.ListAllWithStats(ctx)
}