package main

import (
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

func TestParseFilenameDate(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"REC_20261123_083045.m4a", "2026-11-23 08:30:45"},
		{"2026-11-22 14.05 meeting.mp3", "2026-11-22 14:05:00"},
		{"錄音_2026年11月21日.wav", "2026-11-21 12:00:00"},
	}
	for _, test := range tests {
		got, ok := parseFilenameDate(test.name, time.Local)
		if !ok {
			t.Fatalf("expected %q to contain a date", test.name)
		}
		if formatted := got.Format("2006-01-02 15:04:05"); formatted != test.want {
			t.Fatalf("%q: got %s, want %s", test.name, formatted, test.want)
		}
	}
	if _, ok := parseFilenameDate("recording_without_date.mp3", time.Local); ok {
		t.Fatal("unexpected date match")
	}
}

func TestDetectRecordingTimeFallsBackToModificationTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recording.m4a")
	if err := os.WriteFile(path, []byte("audio"), 0600); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2025, 7, 3, 9, 8, 7, 0, time.Local)
	if err := os.Chtimes(path, want, want); err != nil {
		t.Fatal(err)
	}
	got, source, err := detectRecordingTime(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows exposes a creation timestamp for the temporary file. Since the
	// test moves LastWriteTime into the past, the detector correctly labels it
	// as the earlier timestamp; Unix has no creation time and uses the shorter
	// fallback label. The detected instant is the behaviour that matters here.
	if (source != "檔案修改時間" && source != "檔案修改時間（較早）") || !got.Equal(want) {
		t.Fatalf("got %s (%s), want %s", got, source, want)
	}
}

func TestUploadFileName(t *testing.T) {
	item := &QueueItem{Name: `voice:note.m4a`, RecordingAt: time.Date(2026, 11, 23, 8, 30, 45, 0, time.Local)}
	if got, want := uploadFileName(item), "2026-11-23_083045_voice-note.m4a"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRecordingFilesInDirectory(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"聲音 258.3gpp", "REC_20261123.MP3", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte("sample"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(directory, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	files, err := recordingFilesInDirectory(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || filepath.Base(files[0]) != "REC_20261123.MP3" || filepath.Base(files[1]) != "聲音 258.3gpp" {
		t.Fatalf("unexpected recording files: %v", files)
	}
}

func TestProcessItemUploadsAndIndexesDetectedDate(t *testing.T) {
	ffmpeg, err := ffmpegBinary()
	if err != nil {
		t.Skip("FFmpeg is not installed in this test environment")
	}
	var inserted EvidenceRecord
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/rest/v1/evidence_logs":
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte("[]"))
		case request.Method == http.MethodPost && request.URL.Path == "/bot123:test-token/sendAudio":
			if request.ContentLength <= 0 || len(request.TransferEncoding) != 0 {
				http.Error(writer, "Telegram upload needs a fixed Content-Length", http.StatusBadRequest)
				return
			}
			if err := request.ParseMultipartForm(1 << 20); err != nil {
				http.Error(writer, err.Error(), http.StatusBadRequest)
				return
			}
			file, header, err := request.FormFile("audio")
			if err != nil {
				http.Error(writer, err.Error(), http.StatusBadRequest)
				return
			}
			defer file.Close()
			_, _ = io.Copy(io.Discard, file)
			if header.Filename != "2026-11-20_071500_REC_20261120_071500_01-01.mp3" || request.FormValue("message_thread_id") != "45" || request.FormValue("chat_id") != "-1001234567890" || !strings.Contains(request.FormValue("caption"), "錄音日期：2026-11-20") {
				http.Error(writer, "unexpected upload metadata", http.StatusBadRequest)
				return
			}
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":99,"chat":{"id":-1001234567890}}}`))
		case request.Method == http.MethodPost && request.URL.Path == "/bot123:test-token/sendDocument":
			if err := request.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
			}
			file, header, err := request.FormFile("document")
			if err != nil {
				t.Error(err)
				return
			}
			_, _ = io.Copy(io.Discard, file)
			_ = file.Close()
			if header.Filename != "2026-11-20_071500_REC_20261120_071500.m4a" || !strings.Contains(request.FormValue("caption"), "錄音日期：2026-11-20") || !strings.Contains(request.FormValue("caption"), "不需要合併") {
				t.Errorf("wrong raw backup: %s", header.Filename)
			}
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":100,"chat":{"id":-1001234567890}}}`))
		case request.Method == http.MethodPost && request.URL.Path == "/rest/v1/evidence_logs":
			if err := json.NewDecoder(request.Body).Decode(&inserted); err != nil {
				http.Error(writer, err.Error(), http.StatusBadRequest)
				return
			}
			writer.WriteHeader(http.StatusCreated)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "REC_20261120_071500.m4a")
	if output, err := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.5", path).CombinedOutput(); err != nil {
		t.Fatalf("create fixture: %s: %v", output, err)
	}
	item, err := makeQueueItem(path)
	if err != nil {
		t.Fatal(err)
	}
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", SupabaseURL: server.URL, SupabaseKey: "test", TopicID: 45}, HTTPClient: server.Client()}
	var readBytes, totalBytes int64
	if err := client.processItem(context.Background(), item, func(read, total int64) { readBytes, totalBytes = read, total }); err != nil {
		t.Fatal(err)
	}
	if item.Status != "完成" {
		t.Fatalf("unexpected status: %s", item.Status)
	}
	if inserted.LogDate != "2026-11-20" || inserted.MessageID != 99 || inserted.FileHash == "" || inserted.TelegramURL != "https://t.me/c/1234567890/99" || !strings.HasSuffix(inserted.FileName, ".mp3") || !strings.Contains(inserted.Title, "原檔直傳") {
		t.Fatalf("unexpected evidence row: %+v", inserted)
	}
	if readBytes <= 0 || readBytes != totalBytes || readBytes <= item.Size {
		t.Fatalf("progress = %d/%d, want completed MP3 upload", readBytes, totalBytes)
	}
}

func TestProcessItemSkipsDuplicateHash(t *testing.T) {
	uploadCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodGet && request.URL.Path == "/rest/v1/evidence_logs" {
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`[{"id":"existing"}]`))
			return
		}
		uploadCalled = true
		http.Error(writer, "unexpected", http.StatusInternalServerError)
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "20261119_recording.wav")
	if err := os.WriteFile(path, []byte("same content"), 0600); err != nil {
		t.Fatal(err)
	}
	item, err := makeQueueItem(path)
	if err != nil {
		t.Fatal(err)
	}
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", SupabaseURL: server.URL, SupabaseKey: "test", TopicID: 45}, HTTPClient: server.Client()}
	if err := client.processItem(context.Background(), item, nil); err != nil {
		t.Fatal(err)
	}
	if uploadCalled || item.Status != "已存在，略過" {
		t.Fatalf("duplicate was not skipped: called=%v status=%s", uploadCalled, item.Status)
	}
}

func TestLocalConfigPrefillsSharedCredentials(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, sharedConfigName)
	if err := os.WriteFile(path, []byte(`{"other_tool":{"enabled":true}}`), 0600); err != nil {
		t.Fatal(err)
	}
	want := AppConfig{
		TelegramAPIURL: defaultTelegramAPIURL, TelegramToken: "123:local-token", TelegramChatID: "-1001234567890",
		SupabaseURL: "https://example.supabase.co", SupabaseKey: "anon-test", TopicID: 45,
	}
	if err := saveConfig(path, want); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded != want {
		t.Fatalf("loaded %+v, want %+v", loaded, want)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]json.RawMessage
	if err := json.Unmarshal(contents, &saved); err != nil {
		t.Fatalf("other settings were lost: %s (%v)", contents, err)
	}
	var otherTool struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(saved["other_tool"], &otherTool); err != nil || !otherTool.Enabled {
		t.Fatalf("other settings were lost: %s (%v)", contents, err)
	}
	if err := validateConfig(loaded); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(directory, configName)
	if err := os.WriteFile(legacy, []byte(`{"supabase_url":"https://legacy.supabase.co","supabase_key":"old","telegram_bot_token":"123:legacy","telegram_chat_id":"-100987","topic_id":88}`), 0600); err != nil {
		t.Fatal(err)
	}
	partial := AppConfig{SupabaseURL: want.SupabaseURL}
	if err := loadLegacyConfig(legacy, &partial); err != nil {
		t.Fatal(err)
	}
	if partial.SupabaseURL != want.SupabaseURL || partial.SupabaseKey != "old" || partial.TelegramToken != "123:legacy" || partial.TelegramChatID != "-100987" || partial.TopicID != 88 {
		t.Fatalf("legacy migration lost shared settings: %+v", partial)
	}
}

func TestResolveConfigPath(t *testing.T) {
	root := t.TempDir()
	exeDir := filepath.Join(root, "exe")
	cwdDir := filepath.Join(root, "working")
	for _, directory := range []string{exeDir, cwdDir} {
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	exePath := filepath.Join(exeDir, sharedConfigName)
	cwdPath := filepath.Join(cwdDir, sharedConfigName)
	if got := resolveConfigPath(exeDir, cwdDir); got != exePath {
		t.Fatalf("default path %q, want %q", got, exePath)
	}
	if err := os.WriteFile(cwdPath, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := resolveConfigPath(exeDir, cwdDir); got != cwdPath {
		t.Fatalf("working directory path %q, want %q", got, cwdPath)
	}
	if err := os.WriteFile(exePath, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := resolveConfigPath(exeDir, cwdDir); got != exePath {
		t.Fatalf("executable path %q, want %q", got, exePath)
	}
}

func TestTelegramMessageLink(t *testing.T) {
	result := telegramSendResponse{}
	result.Result.MessageID = 99
	result.Result.Chat.ID = -1001234567890
	if got := telegramMessageLink("-1001234567890", result); got != "https://t.me/c/1234567890/99" {
		t.Fatalf("private supergroup link: %s", got)
	}
	result.Result.Chat.Username = "schoolgroup"
	if got := telegramMessageLink("@schoolgroup", result); got != "https://t.me/schoolgroup/99" {
		t.Fatalf("public group link: %s", got)
	}
}

func TestCheckTelegramChatIdentifiesBotAndGroup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/bot123:test-token/getMe":
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"username":"school_archive_bot"}}`))
		case "/bot123:test-token/getChat":
			if request.URL.Query().Get("chat_id") != "-1001234567890" {
				http.Error(writer, "wrong chat", http.StatusBadRequest)
				return
			}
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"id":-1001234567890,"title":"Evidence"}}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890"}, HTTPClient: server.Client()}
	info, err := client.checkTelegramChat(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.BotUsername != "school_archive_bot" || info.ChatTitle != "Evidence" || info.ChatID != -1001234567890 {
		t.Fatalf("unexpected Telegram check: %+v", info)
	}
}

func TestCheckTelegramChatExplainsInaccessibleGroup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		if request.URL.Path == "/bot123:test-token/getMe" {
			_, _ = writer.Write([]byte(`{"ok":true,"result":{"username":"school_archive_bot"}}`))
			return
		}
		writer.WriteHeader(http.StatusBadRequest)
		_, _ = writer.Write([]byte(`{"ok":false,"description":"Bad Request: chat not found"}`))
	}))
	defer server.Close()
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890"}, HTTPClient: server.Client()}
	_, err := client.checkTelegramChat(context.Background())
	if err == nil || !strings.Contains(err.Error(), "school_archive_bot") || !strings.Contains(err.Error(), "Chat ID") || strings.Contains(err.Error(), "test-token") {
		t.Fatalf("unclear or unsafe diagnosis: %v", err)
	}
}

func TestLargeUploadSplitsAndResumesWithoutRepeatingSuccessfulParts(t *testing.T) {
	var names, contents []string
	requestCount := 0
	failSecondPart := true
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestCount++
		if err := request.ParseMultipartForm(1024); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		if _, exists := request.MultipartForm.Value["message_thread_id"]; exists {
			http.Error(writer, "General topic must omit message_thread_id", http.StatusBadRequest)
			return
		}
		file, header, err := request.FormFile("document")
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		data, _ := io.ReadAll(file)
		_ = file.Close()
		if !strings.Contains(request.FormValue("caption"), "原檔 SHA-256：test-hash") {
			http.Error(writer, "missing reconstruction metadata", http.StatusBadRequest)
			return
		}
		if requestCount == 2 && failSecondPart {
			failSecondPart = false
			http.Error(writer, `{"ok":false,"description":"temporary failure"}`, http.StatusBadRequest)
			return
		}
		names = append(names, header.Filename)
		contents = append(contents, string(data))
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"ok":true,"result":{"message_id":99,"chat":{"id":-1001234567890}}}`))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "recording.3gpp")
	if err := os.WriteFile(path, []byte("abcdefghijklmnopqrst"), 0600); err != nil {
		t.Fatal(err)
	}
	item, err := makeQueueItem(path)
	if err != nil {
		t.Fatal(err)
	}
	item.Hash = "test-hash"
	client := &APIClient{Config: AppConfig{TelegramAPIURL: server.URL, TelegramToken: "123:test-token", TelegramChatID: "-1001234567890", TopicID: 1}, HTTPClient: server.Client()}
	if _, err := client.uploadEvidenceParts(context.Background(), item, nil, 8); err == nil {
		t.Fatal("expected the second part to fail")
	}
	if len(item.UploadedParts) != 1 {
		t.Fatalf("saved %d successful parts, want 1", len(item.UploadedParts))
	}
	var read, total int64
	result, err := client.uploadEvidenceParts(context.Background(), item, func(r, t int64) { read, total = r, t }, 8)
	if err != nil {
		t.Fatal(err)
	}
	if requestCount != 4 || len(item.UploadedParts) != 3 || result.TelegramLink != "https://t.me/c/1234567890/99" || read != 20 || total != 20 {
		t.Fatalf("resume failed: requests=%d parts=%d result=%+v progress=%d/%d", requestCount, len(item.UploadedParts), result, read, total)
	}
	if strings.Join(contents, "") != "abcdefghijklmnopqrst" || !strings.HasSuffix(names[0], ".part001of003") || !strings.HasSuffix(names[2], ".part003of003") {
		t.Fatalf("parts cannot reconstruct original: %v %v", names, contents)
	}
}
