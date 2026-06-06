// internal/domain/video.go
package domain

import "time"

type Video struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	FilePath      string    `json:"-"` // оригинальный .mp4
	ThumbnailPath string    `json:"thumbnail_url,omitempty"`
	HlsMasterPath string    `json:"hls_master_url"` // путь к master.m3u8
	FileSize      int64     `json:"file_size"`
	Duration      float64   `json:"duration"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	CreatedAt     time.Time `json:"created_at"`
}
