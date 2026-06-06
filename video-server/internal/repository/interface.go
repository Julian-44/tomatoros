package repository

import (
    "context"
    "video-server/internal/domain"
)

type VideoRepository interface {
    // Basic CRUD
    Save(video *domain.Video) error
    GetByID(id string) (*domain.Video, error)
    ListAll(ctx context.Context) ([]*domain.Video, error)

    // Stats & Interactions
    GetStats(videoID string) (*domain.VideoStats, error)
    IncrementViews(videoID string) error
    IncrementShares(videoID string) error
    UpdateLike(videoID string, userID int64, likeType string) error
    GetUserLike(videoID string, userID int64) (*domain.UserLike, error)
    RecalcStats(videoID string) error

    // Comments
    AddComment(comment *domain.Comment) error
    GetComments(videoID string, limit, offset int) ([]*domain.Comment, int, error)

    // Combined
    ListAllWithStats(ctx context.Context) ([]*domain.Video, []*domain.VideoStats, error)
}