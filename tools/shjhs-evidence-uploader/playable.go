package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const playableSegmentSeconds = 30 * 60

type playableSegment struct {
	Path string
	Size int64
}

func ffmpegBinary() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("SHJHS_FFMPEG_PATH")); configured != "" {
		if info, err := os.Stat(configured); err == nil && !info.IsDir() {
			return configured, nil
		}
		return "", fmt.Errorf("找不到 SHJHS_FFMPEG_PATH 指定的 FFmpeg：%s", configured)
	}
	if executable, err := os.Executable(); err == nil {
		name := "ffmpeg"
		if runtime.GOOS == "windows" {
			name = "ffmpeg.exe"
		}
		candidate := filepath.Join(filepath.Dir(executable), name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	if found, err := exec.LookPath("ffmpeg"); err == nil {
		return found, nil
	}
	return "", errors.New("找不到 ffmpeg.exe；請解壓完整 Windows ZIP，並讓 ffmpeg.exe 與上傳工具放在同一資料夾")
}

func createPlayableSegments(ctx context.Context, source string, maxPartSize int64) (string, []playableSegment, error) {
	return createPlayableSegmentsWithDuration(ctx, source, maxPartSize, playableSegmentSeconds)
}

func createPlayableSegmentsWithDuration(ctx context.Context, source string, maxPartSize int64, segmentSeconds int) (string, []playableSegment, error) {
	if maxPartSize <= 0 || segmentSeconds <= 0 {
		return "", nil, errors.New("可播放分段大小與秒數必須大於 0")
	}
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		return "", nil, err
	}
	directory, err := os.MkdirTemp("", "shjhs-playable-")
	if err != nil {
		return "", nil, err
	}
	cleanOnError := true
	defer func() {
		if cleanOnError {
			_ = os.RemoveAll(directory)
		}
	}()
	pattern := filepath.Join(directory, "part%03d.mp3")
	command := exec.CommandContext(ctx, ffmpeg,
		"-nostdin", "-hide_banner", "-loglevel", "error", "-i", source,
		"-map", "0:a:0", "-map_metadata", "-1", "-map_chapters", "-1", "-vn", "-ac", "1", "-ar", "44100",
		"-c:a", "libmp3lame", "-b:a", "96k", "-f", "segment",
		"-segment_time", fmt.Sprint(segmentSeconds),
		"-segment_start_number", "1", "-reset_timestamps", "1", pattern,
	)
	if output, err := command.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return "", nil, ctx.Err()
		}
		return "", nil, fmt.Errorf("本機轉換 MP3 失敗：%s：%w", strings.TrimSpace(string(output)), err)
	}
	paths, err := filepath.Glob(filepath.Join(directory, "part*.mp3"))
	if err != nil {
		return "", nil, err
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		return "", nil, errors.New("FFmpeg 未產生可播放的 MP3 分段")
	}
	segments := make([]playableSegment, 0, len(paths))
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return "", nil, err
		}
		if info.Size() <= 0 || info.Size() > maxPartSize {
			return "", nil, fmt.Errorf("MP3 分段大小超過 Telegram 限制：%s（%d bytes）", filepath.Base(path), info.Size())
		}
		segments = append(segments, playableSegment{Path: path, Size: info.Size()})
	}
	cleanOnError = false
	return directory, segments, nil
}
