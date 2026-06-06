package postgres

import (
	"database/sql"
	"video-server/internal/domain"
	"video-server/internal/repository"
)

type videoRepo struct {
	db *sql.DB
}

func NewVideoRepository(db *sql.DB) repository.VideoRepository {
	return &videoRepo{db: db}
}

// Автоматическая миграция при старте
// internal/repository/postgres/migrate.go
func Migrate(db *sql.DB) error {
	query := `
    CREATE TABLE IF NOT EXISTS videos (
        id VARCHAR(36) PRIMARY KEY,
        title TEXT NOT NULL,
        file_path TEXT NOT NULL,
        thumbnail_path TEXT,
        hls_path TEXT,
        file_size BIGINT NOT NULL,
        duration FLOAT NOT NULL DEFAULT 0,
        width INT NOT NULL DEFAULT 0,
        height INT NOT NULL DEFAULT 0,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );`
	_, err := db.Exec(query)
	return err
}

func (r *videoRepo) Save(video *domain.Video) error {
	_, err := r.db.Exec(`
    INSERT INTO videos (id, title, file_path, thumbnail_path, hls_path, file_size, duration, width, height, created_at)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		video.ID, video.Title, video.FilePath, video.ThumbnailPath, video.HlsMasterPath,
		video.FileSize, video.Duration, video.Width, video.Height, video.CreatedAt,
	)
	return err
}

func (r *videoRepo) GetByID(id string) (*domain.Video, error) {
	row := r.db.QueryRow(`
    SELECT id, title, file_path, thumbnail_path, hls_path, file_size, duration, width, height, created_at
    FROM videos WHERE id = $1`, id,
	)
	v := &domain.Video{}
	err := row.Scan(&v.ID, &v.Title, &v.FilePath, &v.ThumbnailPath, &v.FileSize, &v.Duration, &v.Width, &v.Height, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return v, nil
}
