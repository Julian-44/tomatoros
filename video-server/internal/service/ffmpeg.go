package service

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strconv"
)

type ffprobeOutput struct {
	Streams []struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

func extractVideoInfo(filePath string) (duration float64, width int, height int, err error) {
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_streams",
		"-show_format",
		filePath,
	)
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, 0, err
	}

	var data ffprobeOutput
	if err := json.Unmarshal(output, &data); err != nil {
		return 0, 0, 0, err
	}

	// Ищем видеопоток
	for _, stream := range data.Streams {
		if stream.Width > 0 && stream.Height > 0 {
			width = stream.Width
			height = stream.Height
			break
		}
	}

	if data.Format.Duration != "" {
		duration, _ = strconv.ParseFloat(data.Format.Duration, 64)
	}
	return duration, width, height, nil
}

func generateThumbnail(videoPath, thumbDir, videoID string) (string, error) {
	thumbFileName := videoID + ".jpg"
	thumbPath := filepath.Join(thumbDir, thumbFileName)

	cmd := exec.Command("ffmpeg",
		"-i", videoPath,
		"-ss", "00:00:01", // берём кадр на 1 секунде
		"-vframes", "1",
		"-vf", "scale=320:-1", // ширина 320, высота пропорционально
		thumbPath,
	)
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return thumbFileName, nil
}
