package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// StreamVariant описывает вариант качества
type StreamVariant struct {
	Name         string // например "360p"
	Resolution   string // "640x360"
	VideoBitrate string // "800k"
	AudioBitrate string // "128k"
}

// GenerateAdaptiveHLS создаёт HLS с несколькими вариантами качества
func GenerateAdaptiveHLS(inputPath, outputDir, videoID string) (masterPlaylistPath string, err error) {
	hlsDir := filepath.Join(outputDir, videoID)
	if err := os.MkdirAll(hlsDir, 0755); err != nil {
		return "", err
	}

	// Определяем варианты качества
	variants := []StreamVariant{
		{Name: "360p", Resolution: "640x360", VideoBitrate: "800k", AudioBitrate: "128k"},
		{Name: "720p", Resolution: "1280x720", VideoBitrate: "2500k", AudioBitrate: "128k"},
		{Name: "1080p", Resolution: "1920x1080", VideoBitrate: "5000k", AudioBitrate: "192k"},
	}

	var variantPlaylists []string

	for _, variant := range variants {
		playlistName := variant.Name + ".m3u8"
		playlistPath := filepath.Join(hlsDir, playlistName)
		segmentPattern := filepath.Join(hlsDir, variant.Name+"_%03d.ts")

		// Команда ffmpeg для создания одного варианта
		cmd := exec.Command("ffmpeg",
			"-i", inputPath,
			"-vf", "scale="+variant.Resolution,
			"-c:v", "libx264",
			"-b:v", variant.VideoBitrate,
			"-preset", "fast",
			"-c:a", "aac",
			"-b:a", variant.AudioBitrate,
			"-hls_time", "10",
			"-hls_list_size", "0",
			"-hls_segment_filename", segmentPattern,
			playlistPath,
		)

		if output, err := cmd.CombinedOutput(); err != nil {
			// Если ошибка (например, исходное видео меньше 1080p), пропускаем этот вариант
			if strings.Contains(string(output), "Unable to find a suitable output format") ||
				strings.Contains(string(output), "Error initializing") {
				fmt.Printf("Skipping variant %s: %v\n", variant.Name, err)
				continue
			}
			os.RemoveAll(hlsDir)
			return "", fmt.Errorf("ffmpeg %s error: %w\noutput: %s", variant.Name, err, output)
		}

		variantPlaylists = append(variantPlaylists, playlistName)
	}

	if len(variantPlaylists) == 0 {
		os.RemoveAll(hlsDir)
		return "", fmt.Errorf("no valid variants produced")
	}

	// Создаём master.m3u8
	masterPath := filepath.Join(hlsDir, "master.m3u8")
	masterContent := "#EXTM3U\n#EXT-X-VERSION:3\n"

	// Для простоты используем полосу пропускания (bandwidth) на основе битрейта видео + аудио
	for i, variant := range variants {
		if i >= len(variantPlaylists) {
			break
		}
		// bandwidth = video_bitrate + audio_bitrate (в бит/c)
		bw := parseBitrate(variant.VideoBitrate) + parseBitrate(variant.AudioBitrate)
		masterContent += fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=%d,RESOLUTION=%s\n%s\n",
			bw, variant.Resolution, variantPlaylists[i])
	}

	if err := os.WriteFile(masterPath, []byte(masterContent), 0644); err != nil {
		os.RemoveAll(hlsDir)
		return "", err
	}

	return masterPath, nil
}

// parseBitrate переводит "800k" -> 800000, "192k" -> 192000
func parseBitrate(bitrate string) int {
	var val int
	var unit string
	fmt.Sscanf(bitrate, "%d%s", &val, &unit)
	switch unit {
	case "k", "K":
		return val * 1000
	case "M", "m":
		return val * 1000000
	default:
		return val
	}
}
