package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSendPlayableAudioUsesTelegramPlayer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/bot123:test-token/sendAudio" {
			http.NotFound(writer, request)
			return
		}
		if err := request.ParseMultipartForm(1024); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		if _, exists := request.MultipartForm.Value["message_thread_id"]; exists {
			http.Error(writer, "General topic must not specify thread", http.StatusBadRequest)
			return
		}
		file, header, err := request.FormFile("audio")
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		content, _ := io.ReadAll(file)
		_ = file.Close()
		if header.Filename != "2026-07-28_110502_聲音_123[1].listen001of002.mp3" || header.Header.Get("Content-Type") != "audio/mpeg" || string(content) != "fake-mp3" || !strings.Contains(request.FormValue("caption"), "可直接播放") || request.FormValue("title") != "聲音_123[1]（1/2）" {
			http.Error(writer, "wrong audio upload", http.StatusBadRequest)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":99,"chat":{"id":-1001234567890}}}`))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "part.mp3")
	if err := os.WriteFile(path, []byte("fake-mp3"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", TopicID: 1}, HTTPClient: server.Client()}
	result, err := client.sendTelegramPart(context.Background(), file, server.URL, "2026-07-28_110502_聲音_123[1].listen001of002.mp3", "可直接播放：第 1/2 段", 0, 8, 8, nil, "sendAudio", "audio", "聲音_123[1]（1/2）")
	if err != nil || result.MessageID != 99 {
		t.Fatalf("sendAudio = %+v, %v", result, err)
	}
}

func TestAudioTitleUsesOriginalFileName(t *testing.T) {
	if got := telegramAudioTitle("聲音_123[1].3gpp", 8, 8); got != "聲音_123[1]（8/8）" {
		t.Fatalf("title = %q", got)
	}
	if got := telegramAudioTitle(strings.Repeat("聲", 100)+".3gpp", 1, 4); len([]rune(got)) > 64 || !strings.HasSuffix(got, "（1/4）") {
		t.Fatalf("title exceeded Telegram limit: %q", got)
	}
}

func TestFFmpegDoesNotCopyStaleSourceTitle(t *testing.T) {
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		t.Skip("FFmpeg is not installed in this test environment")
	}
	source := filepath.Join(t.TempDir(), "new-name.m4a")
	command := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=1", "-metadata", "title=OLD_FILE_39", "-c:a", "aac", source)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create tagged fixture: %s: %v", output, err)
	}
	sourceData, err := os.ReadFile(source)
	if err != nil || !bytes.Contains(sourceData, []byte("OLD_FILE_39")) {
		t.Fatalf("source fixture is missing the stale title: %v", err)
	}
	directory, segments, err := createPlayableSegmentsWithDuration(context.Background(), source, telegramPartSize, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(directory)
	data, err := os.ReadFile(segments[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("OLD_FILE_39")) {
		t.Fatal("old embedded recording title was copied into playable MP3")
	}
}

func TestFFmpegProducesIndependentlyPlayableSegments(t *testing.T) {
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		t.Skip("FFmpeg is not installed in this test environment")
	}
	source := filepath.Join(t.TempDir(), "recording.3gpp")
	command := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=2.5", "-c:a", "aac", "-f", "3gp", source)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create fixture: %s: %v", output, err)
	}
	directory, segments, err := createPlayableSegmentsWithDuration(context.Background(), source, telegramPartSize, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(directory)
	if len(segments) < 2 {
		t.Fatalf("expected several playable segments, got %d", len(segments))
	}
	for _, segment := range segments {
		command := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-i", segment.Path, "-f", "null", "-")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("segment %s cannot be played: %s: %v", segment.Path, output, err)
		}
	}
}

func TestRecordingUploadsPlayableMP3AndRecoverableOriginal(t *testing.T) {
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		t.Skip("FFmpeg is not installed in this test environment")
	}
	source := filepath.Join(t.TempDir(), "recording.wav")
	command := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.5", source)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create fixture: %s: %v", output, err)
	}
	info, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	var audioCount, originalCount int
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if err := request.ParseMultipartForm(1024); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/bot123:test-token/sendAudio":
			file, header, err := request.FormFile("audio")
			if err != nil || header.Filename != "2026-07-28_110502_recording_01-01.mp3" || !strings.Contains(request.FormValue("caption"), "錄音日期：2026-07-28") {
				http.Error(writer, "not playable audio", http.StatusBadRequest)
				return
			}
			_, _ = io.Copy(io.Discard, file)
			_ = file.Close()
			audioCount++
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":100,"chat":{"id":-1001234567890}}}`))
		case "/bot123:test-token/sendDocument":
			file, header, err := request.FormFile("document")
			if err != nil || header.Filename != "2026-07-28_110502_recording.wav.part001of001" || !strings.Contains(request.FormValue("caption"), "錄音日期：2026-07-28") {
				http.Error(writer, "wrong original backup", http.StatusBadRequest)
				return
			}
			content, _ := io.ReadAll(file)
			_ = file.Close()
			original, _ := os.ReadFile(source)
			if !bytes.Equal(content, original) {
				http.Error(writer, "original bytes changed", http.StatusBadRequest)
				return
			}
			originalCount++
			if originalCount == 1 {
				writer.WriteHeader(http.StatusServiceUnavailable)
				_, _ = writer.Write([]byte(`{"ok":false,"description":"temporary failure"}`))
				return
			}
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":200,"chat":{"id":-1001234567890}}}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	item := &QueueItem{Path: source, Name: "recording.wav", Size: info.Size(), Hash: "original-hash", RecordingAt: time.Date(2026, 7, 28, 11, 5, 2, 0, time.Local)}
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", TopicID: 1}, HTTPClient: server.Client()}
	if _, err := client.uploadEvidence(context.Background(), item, nil); err == nil {
		t.Fatal("missing original backup must prevent completion")
	}
	result, err := client.uploadEvidence(context.Background(), item, nil)
	if err != nil {
		t.Fatal(err)
	}
	if audioCount != 1 || originalCount != 2 || len(item.UploadedParts) != 1 || len(item.ArchiveParts) != 1 || item.PlayableCount != 1 || item.ArchiveCount != 1 || result.MessageID != 100 {
		t.Fatalf("expected MP3 and exact original: audio=%d original=%d playable=%d archive=%d result=%+v", audioCount, originalCount, len(item.UploadedParts), len(item.ArchiveParts), result)
	}
}

func TestExistingOriginalRecordingUpgradesWithoutReuploadingRawParts(t *testing.T) {
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		t.Skip("FFmpeg is not installed in this test environment")
	}
	source := filepath.Join(t.TempDir(), "recording.wav")
	command := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.5", source)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create fixture: %s: %v", output, err)
	}
	var updated struct {
		Title       string `json:"title"`
		FileName    string `json:"file_name"`
		TelegramURL string `json:"telegram_url"`
		MessageID   int64  `json:"message_id"`
	}
	var audioCount, rawCount, patchCount int
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/rest/v1/evidence_logs":
			_, _ = writer.Write([]byte(`[{"id":"old-row","title":"錄音 117 [可播放]","file_name":"錄音 117.3gpp"}]`))
		case request.Method == http.MethodPost && request.URL.Path == "/bot123:test-token/sendAudio":
			audioCount++
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":101,"chat":{"id":-1001234567890}}}`))
		case request.Method == http.MethodPost && request.URL.Path == "/bot123:test-token/sendDocument":
			rawCount++
			http.Error(writer, "raw backup should already exist", http.StatusBadRequest)
		case request.Method == http.MethodPatch && request.URL.Path == "/rest/v1/evidence_logs":
			if request.URL.Query().Get("id") != "eq.old-row" {
				http.Error(writer, "wrong row", http.StatusBadRequest)
				return
			}
			patchCount++
			if err := json.NewDecoder(request.Body).Decode(&updated); err != nil {
				http.Error(writer, err.Error(), http.StatusBadRequest)
				return
			}
			_, _ = writer.Write([]byte(`[{"id":"old-row"}]`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	item := &QueueItem{Path: source, Name: "recording.wav", Size: telegramPartSize + 1, Hash: "old-hash", RecordingAt: time.Date(2026, 7, 20, 11, 59, 20, 0, time.Local)}
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", SupabaseURL: server.URL, SupabaseKey: "test", TopicID: 1}, HTTPClient: server.Client(), UpgradeExisting: true}
	if err := client.processItem(context.Background(), item, nil); err != nil {
		t.Fatal(err)
	}
	if item.Status != "已補齊雙格式" || audioCount != 1 || rawCount != 0 || patchCount != 1 || updated.Title != "錄音 117 [MP3 1段／原檔 2段]" || !strings.HasSuffix(updated.FileName, "_01-01.mp3") || updated.MessageID != 101 || updated.TelegramURL != "https://t.me/c/1234567890/101" {
		t.Fatalf("existing recording upgrade failed: status=%s audio=%d raw=%d patch=%d row=%+v", item.Status, audioCount, rawCount, patchCount, updated)
	}
}

func TestMP3OnlyRecordGetsShortNamedMP3AndOriginalBackup(t *testing.T) {
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		t.Skip("FFmpeg is not installed in this test environment")
	}
	source := filepath.Join(t.TempDir(), "聲音_123[1].3gpp")
	if output, err := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.5", "-c:a", "aac", "-f", "3gp", source).CombinedOutput(); err != nil {
		t.Fatalf("create fixture: %s: %v", output, err)
	}
	info, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	var audioCount, rawCount int
	var updated EvidenceRecord
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/rest/v1/evidence_logs":
			_, _ = writer.Write([]byte(`[{"id":"mp3-only","title":"聲音_123[1] [可播放 MP3]","file_name":"2026-07-28_110502_聲音_123[1].listen001of008.mp3","telegram_url":"https://t.me/c/1234567890/101","message_id":101}]`))
		case request.Method == http.MethodPost && request.URL.Path == "/bot123:test-token/sendAudio":
			audioCount++
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":102,"chat":{"id":-1001234567890}}}`))
		case request.Method == http.MethodPost && request.URL.Path == "/bot123:test-token/sendDocument":
			rawCount++
			file, header, err := request.FormFile("document")
			if err != nil {
				t.Error(err)
				return
			}
			content, _ := io.ReadAll(file)
			_ = file.Close()
			original, _ := os.ReadFile(source)
			if header.Filename != "2026-07-28_110502_聲音_123[1].3gpp.part001of001" || !bytes.Equal(content, original) {
				t.Errorf("wrong raw part: %s", header.Filename)
			}
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":201,"chat":{"id":-1001234567890}}}`))
		case request.Method == http.MethodPatch && request.URL.Path == "/rest/v1/evidence_logs":
			if err := json.NewDecoder(request.Body).Decode(&updated); err != nil {
				t.Error(err)
				return
			}
			_, _ = writer.Write([]byte(`[{"id":"mp3-only"}]`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	item := &QueueItem{Path: source, Name: "聲音_123[1].3gpp", Size: info.Size(), Hash: "source-hash", RecordingAt: time.Date(2026, 7, 28, 11, 5, 2, 0, time.Local)}
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", SupabaseURL: server.URL, SupabaseKey: "test", TopicID: 1}, HTTPClient: server.Client(), UpgradeExisting: true}
	if err := client.processItem(context.Background(), item, nil); err != nil {
		t.Fatal(err)
	}
	if audioCount != 1 || rawCount != 1 || item.Status != "已補齊雙格式" || updated.Title != "聲音_123[1] [MP3 1段／原檔 1段]" || updated.TelegramURL != "https://t.me/c/1234567890/102" || updated.MessageID != 102 || updated.FileName != "2026-07-28_110502_聲音_123[1]_01-01.mp3" {
		t.Fatalf("MP3-only backfill failed: audio=%d raw=%d status=%s row=%+v", audioCount, rawCount, item.Status, updated)
	}
}
