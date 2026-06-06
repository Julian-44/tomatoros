package domain

type VideoStats struct {
    VideoID  string `json:"video_id"`
    Views    int    `json:"views"`
    Likes    int    `json:"likes"`
    Dislikes int    `json:"dislikes"`
    Shares   int    `json:"shares"`
}

type UserLike struct {
    UserID  int64  `json:"user_id"`
    VideoID string `json:"video_id"`
    Type    string `json:"type"` // "like" or "dislike"
}

type Comment struct {
    ID        int64  `json:"id"`
    VideoID   string `json:"video_id"`
    UserID    int64  `json:"user_id"`
    UserEmail string `json:"user_email"`
    Content   string `json:"content"`
    CreatedAt string `json:"created_at"`
}