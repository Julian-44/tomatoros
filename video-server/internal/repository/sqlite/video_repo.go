package sqlite

import (
	"database/sql"
	"video-server/internal/domain"
	"video-server/internal/repository"
	"context"
)

type videoRepo struct {
	db *sql.DB
}

func NewVideoRepository(db *sql.DB) repository.VideoRepository {
	return &videoRepo{db: db}
}

// Migrate создаёт таблицу videos, если её нет (SQLite-синтаксис)
func Migrate(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS videos (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		file_path TEXT NOT NULL,
		thumbnail_path TEXT,
		hls_path TEXT,
		file_size INTEGER NOT NULL,
		duration REAL NOT NULL DEFAULT 0,
		width INTEGER NOT NULL DEFAULT 0,
		height INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := db.Exec(query)
	if err != nil {
		return err
	}
	// Video stats
        _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS video_stats (
            video_id TEXT PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
            views INTEGER DEFAULT 0,
            likes INTEGER DEFAULT 0,
            dislikes INTEGER DEFAULT 0,
            shares INTEGER DEFAULT 0
        );
    `)
    if err != nil {
        return err
    }
    
    // User likes/dislikes
    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS user_likes (
            user_id INTEGER NOT NULL,
            video_id TEXT NOT NULL REFERENCES videos(id) ON DELETE CASCADE,
            type TEXT CHECK(type IN ('like', 'dislike')),
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY (user_id, video_id)
        );
    `)
    if err != nil {
        return err
    }
    
    // Comments
    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS comments (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            video_id TEXT NOT NULL REFERENCES videos(id) ON DELETE CASCADE,
            user_id INTEGER NOT NULL,
            user_email TEXT NOT NULL,
            content TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );
	`)
	return err
}

func (r *videoRepo) Save(video *domain.Video) error {
	_, err := r.db.Exec(`
		INSERT INTO videos (id, title, file_path, thumbnail_path, hls_path, file_size, duration, width, height, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		video.ID, video.Title, video.FilePath, video.ThumbnailPath, video.HlsMasterPath,
		video.FileSize, video.Duration, video.Width, video.Height, video.CreatedAt,
	)
	return err
}

func (r *videoRepo) GetByID(id string) (*domain.Video, error) {
	row := r.db.QueryRow(`
		SELECT id, title, file_path, thumbnail_path, hls_path, file_size, duration, width, height, created_at
		FROM videos WHERE id = ?`, id)
	v := &domain.Video{}
	// Исправлено: добавлено HlsMasterPath и правильный порядок
	err := row.Scan(
		&v.ID, &v.Title, &v.FilePath, &v.ThumbnailPath, &v.HlsMasterPath,
		&v.FileSize, &v.Duration, &v.Width, &v.Height, &v.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (r *videoRepo) ListAll(ctx context.Context) ([]*domain.Video, error) {
    rows, err := r.db.QueryContext(ctx, `
        SELECT id, title, file_path, thumbnail_path, hls_path, file_size, duration, width, height, created_at
        FROM videos ORDER BY created_at DESC
    `)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var videos []*domain.Video
    for rows.Next() {
        v := &domain.Video{}
        err := rows.Scan(
            &v.ID, &v.Title, &v.FilePath, &v.ThumbnailPath, &v.HlsMasterPath,
            &v.FileSize, &v.Duration, &v.Width, &v.Height, &v.CreatedAt,
        )
        if err != nil {
            return nil, err
        }
        videos = append(videos, v)
    }
    return videos, nil
}

// GetStats returns stats for video, creates default if not exists
func (r *videoRepo) GetStats(videoID string) (*domain.VideoStats, error) {
    stats := &domain.VideoStats{VideoID: videoID}
    row := r.db.QueryRow(`SELECT views, likes, dislikes, shares FROM video_stats WHERE video_id = ?`, videoID)
    err := row.Scan(&stats.Views, &stats.Likes, &stats.Dislikes, &stats.Shares)
    if err == sql.ErrNoRows {
        // create default stats row
        _, err = r.db.Exec(`INSERT INTO video_stats (video_id, views, likes, dislikes, shares) VALUES (?, 0,0,0,0)`, videoID)
        if err != nil {
            return nil, err
        }
        return stats, nil
    }
    return stats, err
}

func (r *videoRepo) IncrementViews(videoID string) error {
    _, err := r.db.Exec(`UPDATE video_stats SET views = views + 1 WHERE video_id = ?`, videoID)
    return err
}

func (r *videoRepo) IncrementShares(videoID string) error {
    _, err := r.db.Exec(`UPDATE video_stats SET shares = shares + 1 WHERE video_id = ?`, videoID)
    return err
}

func (r *videoRepo) UpdateLike(videoID string, userID int64, likeType string) error {
    // Remove existing like/dislike
    _, _ = r.db.Exec(`DELETE FROM user_likes WHERE user_id = ? AND video_id = ?`, userID, videoID)
    if likeType == "" {
        // just delete, no insert
        // Also update video_stats counts accordingly? Better to handle in service: re-calc or adjust.
        // Simpler: delete and then re-calc stats by counting user_likes.
        // But we'll do atomic: adjust likes/dislikes counters.
        // For now, we'll just delete and let service recalc stats? Inefficient.
        // Let's return and do full recalc in service.
        return nil
    }
    _, err := r.db.Exec(`INSERT INTO user_likes (user_id, video_id, type) VALUES (?, ?, ?)`, userID, videoID, likeType)
    return err
}

func (r *videoRepo) GetUserLike(videoID string, userID int64) (*domain.UserLike, error) {
    row := r.db.QueryRow(`SELECT type FROM user_likes WHERE user_id = ? AND video_id = ?`, userID, videoID)
    var typ string
    err := row.Scan(&typ)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &domain.UserLike{UserID: userID, VideoID: videoID, Type: typ}, nil
}

// RecalcStats – optional helper to sync counts from user_likes table
func (r *videoRepo) RecalcStats(videoID string) error {
    var likes, dislikes int
    row := r.db.QueryRow(`SELECT COUNT(*) FROM user_likes WHERE video_id = ? AND type = 'like'`, videoID)
    if err := row.Scan(&likes); err != nil {
        return err
    }
    row = r.db.QueryRow(`SELECT COUNT(*) FROM user_likes WHERE video_id = ? AND type = 'dislike'`, videoID)
    if err := row.Scan(&dislikes); err != nil {
        return err
    }
    _, err := r.db.Exec(`UPDATE video_stats SET likes = ?, dislikes = ? WHERE video_id = ?`, likes, dislikes, videoID)
    return err
}

func (r *videoRepo) AddComment(comment *domain.Comment) error {
    res, err := r.db.Exec(`INSERT INTO comments (video_id, user_id, user_email, content) VALUES (?, ?, ?, ?)`,
        comment.VideoID, comment.UserID, comment.UserEmail, comment.Content)
    if err != nil {
        return err
    }
    id, err := res.LastInsertId()
    if err != nil {
        return err
    }
    comment.ID = id
    return nil
}

func (r *videoRepo) GetComments(videoID string, limit, offset int) ([]*domain.Comment, int, error) {
    // total count
    var total int
    err := r.db.QueryRow(`SELECT COUNT(*) FROM comments WHERE video_id = ?`, videoID).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    rows, err := r.db.Query(`
        SELECT id, user_id, user_email, content, created_at 
        FROM comments WHERE video_id = ? 
        ORDER BY created_at DESC LIMIT ? OFFSET ?`, videoID, limit, offset)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    comments := []*domain.Comment{}
    for rows.Next() {
        c := &domain.Comment{VideoID: videoID}
        err := rows.Scan(&c.ID, &c.UserID, &c.UserEmail, &c.Content, &c.CreatedAt)
        if err != nil {
            return nil, 0, err
        }
        comments = append(comments, c)
    }
    return comments, total, nil
}

func (r *videoRepo) ListAllWithStats(ctx context.Context) ([]*domain.Video, []*domain.VideoStats, error) {
    rows, err := r.db.QueryContext(ctx, `
        SELECT v.id, v.title, v.file_path, v.thumbnail_path, v.hls_path, v.file_size, v.duration, v.width, v.height, v.created_at,
               COALESCE(s.views, 0) as views, COALESCE(s.likes,0) as likes, COALESCE(s.dislikes,0) as dislikes, COALESCE(s.shares,0) as shares
        FROM videos v LEFT JOIN video_stats s ON v.id = s.video_id
        ORDER BY v.created_at DESC
    `)
    if err != nil {
        return nil, nil, err
    }
    defer rows.Close()
    var videos []*domain.Video
    var statsList []*domain.VideoStats
    for rows.Next() {
        v := &domain.Video{}
        s := &domain.VideoStats{}
        err := rows.Scan(&v.ID, &v.Title, &v.FilePath, &v.ThumbnailPath, &v.HlsMasterPath,
            &v.FileSize, &v.Duration, &v.Width, &v.Height, &v.CreatedAt,
            &s.Views, &s.Likes, &s.Dislikes, &s.Shares)
        if err != nil {
            return nil, nil, err
        }
        s.VideoID = v.ID
        videos = append(videos, v)
        statsList = append(statsList, s)
    }
    return videos, statsList, nil
}