package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTelegramAPIURL = "https://api.telegram.org"
	telegramPartSize      = 45 * 1024 * 1024
	sharedConfigName      = "config.json"
	configName            = "shjhs_uploader_config.json"
)

type AppConfig struct {
	TelegramAPIURL string `json:"telegram_api_url,omitempty"`
	TelegramToken  string `json:"telegram_bot_token"`
	TelegramChatID string `json:"telegram_chat_id"`
	SupabaseURL    string `json:"supabase_url"`
	SupabaseKey    string `json:"supabase_key"`
	TopicID        int    `json:"topic_id"`
}

type QueueItem struct {
	Path          string
	Name          string
	Size          int64
	RecordingAt   time.Time
	DateSource    string
	Hash          string
	Status        string
	Error         string
	MessageID     int64
	TelegramURL   string
	UploadedName  string
	UploadedParts []UploadResult
	ArchiveParts  []UploadResult
	PlayableName  string
	PlayableCount int
	ArchiveCount  int
	ArchiveDirect bool
	SkipArchive   bool
	ExistingID    string
	ExistingTitle string
}

type UploadResult struct {
	TelegramLink string `json:"telegram_link"`
	MessageID    int64  `json:"message_id"`
}

type TelegramChatInfo struct {
	BotUsername string
	ChatTitle   string
	ChatID      int64
}

type EvidenceRecord struct {
	LogDate     string `json:"log_date"`
	Title       string `json:"title"`
	FileName    string `json:"file_name"`
	TelegramURL string `json:"telegram_url"`
	MessageID   int64  `json:"message_id"`
	FileHash    string `json:"file_hash"`
}

type existingEvidence struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	FileName string `json:"file_name"`
}

const (
	playableTitleSuffix         = " [可播放 MP3]"
	previousPlayableTitleSuffix = " [可播放音訊]"
	legacyPlayableTitleSuffix   = " [可播放]"
)

var dualFormatTitlePattern = regexp.MustCompile(` \[MP3 \d+段／原檔 (?:\d+段|直傳)\]$`)

var filenameDatePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(20\d{2})[-_.年]?(0[1-9]|1[0-2])[-_.月]?(0[1-9]|[12]\d|3[01])(?:日)?[T _.-]?([01]\d|2[0-3])?[:_.-]?([0-5]\d)?[:_.-]?([0-5]\d)?`),
	regexp.MustCompile(`(?i)(20\d{2})(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])(?:[_T.-]?([01]\d|2[0-3])([0-5]\d)([0-5]\d)?)?`),
}

func parseFilenameDate(name string, location *time.Location) (time.Time, bool) {
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	for _, pattern := range filenameDatePatterns {
		match := pattern.FindStringSubmatch(base)
		if len(match) == 0 {
			continue
		}
		year, _ := strconv.Atoi(match[1])
		month, _ := strconv.Atoi(match[2])
		day, _ := strconv.Atoi(match[3])
		hour, minute, second := 12, 0, 0
		if len(match) > 4 && match[4] != "" {
			hour, _ = strconv.Atoi(match[4])
		}
		if len(match) > 5 && match[5] != "" {
			minute, _ = strconv.Atoi(match[5])
		}
		if len(match) > 6 && match[6] != "" {
			second, _ = strconv.Atoi(match[6])
		}
		parsed := time.Date(year, time.Month(month), day, hour, minute, second, 0, location)
		if parsed.Year() == year && int(parsed.Month()) == month && parsed.Day() == day {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func detectRecordingTime(path string) (time.Time, string, error) {
	if parsed, ok := parseFilenameDate(filepath.Base(path), time.Local); ok {
		return parsed, "檔名日期", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, "", err
	}
	modified := info.ModTime().In(time.Local)
	if created, ok := platformCreationTime(path); ok && !created.IsZero() {
		created = created.In(time.Local)
		// Copying a recording often makes CreationTime newer while preserving the
		// original LastWriteTime. The earlier timestamp is normally the recording.
		if created.Before(modified) {
			return created, "Windows 建立時間（較早）", nil
		}
		return modified, "檔案修改時間（較早）", nil
	}
	return modified, "檔案修改時間", nil
}

func makeQueueItem(path string) (*QueueItem, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, errors.New("不支援資料夾")
	}
	recordedAt, source, err := detectRecordingTime(path)
	if err != nil {
		return nil, err
	}
	return &QueueItem{
		Path:        path,
		Name:        filepath.Base(path),
		Size:        info.Size(),
		RecordingAt: recordedAt,
		DateSource:  source,
		Status:      "等待上傳",
	}, nil
}

func recordingFilesInDirectory(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{
		".mp3": true, ".wav": true, ".m4a": true, ".aac": true,
		".ogg": true, ".flac": true, ".amr": true, ".wma": true,
		".3gp": true, ".3gpp": true,
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && allowed[strings.ToLower(filepath.Ext(entry.Name()))] {
			paths = append(paths, filepath.Join(directory, entry.Name()))
		}
	}
	return paths, nil
}

func sortQueue(items []*QueueItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].RecordingAt.Equal(items[j].RecordingAt) {
			return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
		}
		return items[i].RecordingAt.Before(items[j].RecordingAt)
	})
}

func recordingDate(item *QueueItem) string {
	return item.RecordingAt.Format("2006-01-02")
}

func uploadFileName(item *QueueItem) string {
	clean := strings.NewReplacer("/", "_", `\`, "_", ":", "-").Replace(item.Name)
	return fmt.Sprintf("%s_%s_%s", item.RecordingAt.Format("2006-01-02"), item.RecordingAt.Format("150405"), clean)
}

func sha256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	localHTTP := parsed.Scheme == "http" && (parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "localhost")
	if err != nil || (parsed.Scheme != "https" && !localHTTP) || parsed.Host == "" {
		return "", errors.New("網址必須是有效的 https:// 網址")
	}
	return strings.TrimRight(raw, "/"), nil
}

func validateConfig(config AppConfig) error {
	telegramURL := config.TelegramAPIURL
	if telegramURL == "" {
		telegramURL = defaultTelegramAPIURL
	}
	if _, err := normalizeBaseURL(telegramURL); err != nil {
		return fmt.Errorf("Telegram API：%w", err)
	}
	if _, err := normalizeBaseURL(config.SupabaseURL); err != nil {
		return fmt.Errorf("Supabase URL：%w", err)
	}
	if strings.TrimSpace(config.SupabaseKey) == "" {
		return errors.New("Supabase Key 不能空白")
	}
	if strings.TrimSpace(config.TelegramToken) == "" {
		return errors.New("Telegram Bot Token 不能空白")
	}
	if !regexp.MustCompile(`^\d+:[A-Za-z0-9_-]+$`).MatchString(strings.TrimSpace(config.TelegramToken)) {
		return errors.New("Telegram Bot Token 格式錯誤")
	}
	if strings.TrimSpace(config.TelegramChatID) == "" {
		return errors.New("Telegram Chat ID 不能空白")
	}
	chatID := strings.TrimSpace(config.TelegramChatID)
	if !strings.HasPrefix(chatID, "@") && !regexp.MustCompile(`^-100\d+$`).MatchString(chatID) {
		return errors.New("Telegram Chat ID 請使用 @公開群組名稱或 -100 開頭的超級群組 ID")
	}
	if config.TopicID <= 0 {
		return errors.New("Telegram Topic ID 必須大於 0")
	}
	return nil
}

func saveConfig(path string, config AppConfig) error {
	fields := map[string]json.RawMessage{}
	if existing, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(existing, &fields); err != nil {
			return fmt.Errorf("現有設定檔格式錯誤：%w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, err := json.Marshal(config)
	if err != nil {
		return err
	}
	var known map[string]json.RawMessage
	if err := json.Unmarshal(updated, &known); err != nil {
		return err
	}
	for key, value := range known {
		fields[key] = value
	}
	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func resolveConfigPath(executableDirectory, workingDirectory string) string {
	executableConfig := filepath.Join(executableDirectory, sharedConfigName)
	if info, err := os.Stat(executableConfig); err == nil && !info.IsDir() {
		return executableConfig
	}
	workingConfig := filepath.Join(workingDirectory, sharedConfigName)
	if info, err := os.Stat(workingConfig); err == nil && !info.IsDir() {
		return workingConfig
	}
	return executableConfig
}

func loadConfig(path string) (AppConfig, error) {
	config := AppConfig{TelegramAPIURL: defaultTelegramAPIURL}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return config, nil
		}
		return config, err
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, err
	}
	if strings.TrimSpace(config.TelegramAPIURL) == "" {
		config.TelegramAPIURL = defaultTelegramAPIURL
	}
	return config, nil
}

func fillMissingConfig(config *AppConfig, source AppConfig) {
	if config.SupabaseURL == "" {
		config.SupabaseURL = source.SupabaseURL
	}
	if config.SupabaseKey == "" {
		config.SupabaseKey = source.SupabaseKey
	}
	if config.TelegramToken == "" {
		config.TelegramToken = source.TelegramToken
	}
	if config.TelegramChatID == "" {
		config.TelegramChatID = source.TelegramChatID
	}
	if config.TopicID == 0 {
		config.TopicID = source.TopicID
	}
}

func loadLegacyConfig(path string, config *AppConfig) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var legacy struct {
		SupabaseURL    string `json:"supabase_url"`
		SupabaseKey    string `json:"supabase_key"`
		TelegramToken  string `json:"telegram_bot_token"`
		TelegramChatID string `json:"telegram_chat_id"`
		TopicID        int    `json:"topic_id"`
	}
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	fillMissingConfig(config, AppConfig{
		SupabaseURL: legacy.SupabaseURL, SupabaseKey: legacy.SupabaseKey,
		TelegramToken: legacy.TelegramToken, TelegramChatID: legacy.TelegramChatID, TopicID: legacy.TopicID,
	})
	return nil
}

type APIClient struct {
	Config          AppConfig
	HTTPClient      *http.Client
	UpgradeExisting bool
}

func (client *APIClient) httpClient() *http.Client {
	if client.HTTPClient != nil {
		return client.HTTPClient
	}
	return &http.Client{Timeout: 2 * time.Hour}
}

func (client *APIClient) telegramGet(ctx context.Context, method, query string, result any) error {
	apiURL := client.Config.TelegramAPIURL
	if apiURL == "" {
		apiURL = defaultTelegramAPIURL
	}
	base, err := normalizeBaseURL(apiURL)
	if err != nil {
		return err
	}
	target := base + "/bot" + client.Config.TelegramToken + "/" + method + query
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	response, err := client.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("Telegram 連線失敗：%s", strings.ReplaceAll(err.Error(), client.Config.TelegramToken, "[已隱藏]"))
	}
	defer response.Body.Close()
	var payload struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&payload); err != nil {
		return fmt.Errorf("Telegram %s 回應無法解析（HTTP %d）：%w", method, response.StatusCode, err)
	}
	if response.StatusCode >= 300 || !payload.OK {
		message := payload.Description
		if message == "" {
			message = fmt.Sprintf("HTTP %d", response.StatusCode)
		}
		return errors.New(strings.ReplaceAll(message, client.Config.TelegramToken, "[已隱藏]"))
	}
	return json.Unmarshal(payload.Result, result)
}

func (client *APIClient) checkTelegramChat(ctx context.Context) (TelegramChatInfo, error) {
	var bot struct {
		Username string `json:"username"`
	}
	if err := client.telegramGet(ctx, "getMe", "", &bot); err != nil {
		return TelegramChatInfo{}, fmt.Errorf("無法驗證 Telegram Bot Token：%w", err)
	}
	info := TelegramChatInfo{BotUsername: bot.Username}
	var chat struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}
	query := "?chat_id=" + url.QueryEscape(client.Config.TelegramChatID)
	if err := client.telegramGet(ctx, "getChat", query, &chat); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "chat not found") {
			return info, fmt.Errorf("Bot @%s 找不到群組 %s；請核對 Chat ID，並確認此 Token 對應的機器人已加入該群組", bot.Username, client.Config.TelegramChatID)
		}
		return info, fmt.Errorf("Bot @%s 無法讀取群組 %s：%w", bot.Username, client.Config.TelegramChatID, err)
	}
	info.ChatID, info.ChatTitle = chat.ID, chat.Title
	return info, nil
}

func (client *APIClient) evidenceByHash(ctx context.Context, hash string) (*existingEvidence, error) {
	base, err := normalizeBaseURL(client.Config.SupabaseURL)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	query.Set("file_hash", "eq."+hash)
	query.Set("select", "id,title,file_name")
	query.Set("limit", "1")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/rest/v1/evidence_logs?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	client.addSupabaseHeaders(req)
	response, err := client.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 2048))
		return nil, fmt.Errorf("Supabase 去重查詢失敗（HTTP %d）：%s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	var rows []existingEvidence
	if err := json.NewDecoder(response.Body).Decode(&rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

func (client *APIClient) updateEvidencePlayable(ctx context.Context, id, title, fileName, telegramURL string, messageID int64) error {
	base, err := normalizeBaseURL(client.Config.SupabaseURL)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]any{
		"title": title, "file_name": fileName, "telegram_url": telegramURL, "message_id": messageID,
	})
	if err != nil {
		return err
	}
	query := url.Values{}
	query.Set("id", "eq."+id)
	query.Set("select", "id")
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, base+"/rest/v1/evidence_logs?"+query.Encode(), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	client.addSupabaseHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")
	response, err := client.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("Supabase 更新可播放連結失敗（HTTP %d）：%s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	var rows []existingEvidence
	if err := json.NewDecoder(response.Body).Decode(&rows); err != nil {
		return fmt.Errorf("Supabase 更新結果無法解析：%w", err)
	}
	if len(rows) != 1 || rows[0].ID != id {
		return errors.New("Supabase 未更新既有錄音；請確認資料庫權限與資料列 ID")
	}
	return nil
}

func (client *APIClient) insertEvidence(ctx context.Context, record EvidenceRecord) error {
	base, err := normalizeBaseURL(client.Config.SupabaseURL)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/rest/v1/evidence_logs", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	client.addSupabaseHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=minimal")
	response, err := client.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("Supabase 寫入失敗（HTTP %d）：%s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (client *APIClient) addSupabaseHeaders(req *http.Request) {
	req.Header.Set("apikey", client.Config.SupabaseKey)
	req.Header.Set("Authorization", "Bearer "+client.Config.SupabaseKey)
}

type progressReader struct {
	reader   io.Reader
	total    int64
	read     int64
	callback func(int64, int64)
}

func (reader *progressReader) Read(buffer []byte) (int, error) {
	count, err := reader.reader.Read(buffer)
	reader.read += int64(count)
	if reader.callback != nil {
		reader.callback(reader.read, reader.total)
	}
	return count, err
}

type telegramSendResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Result      struct {
		MessageID int64 `json:"message_id"`
		Chat      struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"chat"`
	} `json:"result"`
}

func telegramMessageLink(chatID string, response telegramSendResponse) string {
	if response.Result.Chat.Username != "" {
		return fmt.Sprintf("https://t.me/%s/%d", response.Result.Chat.Username, response.Result.MessageID)
	}
	id := response.Result.Chat.ID
	if id == 0 {
		id, _ = strconv.ParseInt(strings.TrimSpace(chatID), 10, 64)
	}
	if id < 0 && strings.HasPrefix(strconv.FormatInt(id, 10), "-100") {
		return fmt.Sprintf("https://t.me/c/%s/%d", strings.TrimPrefix(strconv.FormatInt(id, 10), "-100"), response.Result.MessageID)
	}
	if strings.HasPrefix(chatID, "@") {
		return fmt.Sprintf("https://t.me/%s/%d", strings.TrimPrefix(chatID, "@"), response.Result.MessageID)
	}
	return ""
}

func telegramAudioTitle(name string, index, total int) string {
	suffix := fmt.Sprintf("（%d/%d）", index, total)
	base := []rune(strings.TrimSuffix(name, filepath.Ext(name)))
	limit := 64 - len([]rune(suffix))
	if len(base) > limit {
		base = base[:limit]
	}
	return string(base) + suffix
}

func (client *APIClient) uploadEvidence(ctx context.Context, item *QueueItem, progress func(int64, int64)) (UploadResult, error) {
	var mp3Total int64
	playable, err := client.uploadPlayableEvidence(ctx, item, func(read, total int64) {
		mp3Total = total
		if progress != nil {
			combined := total
			if !item.SkipArchive {
				combined += item.Size
			}
			progress(read, combined)
		}
	})
	if err != nil {
		return UploadResult{}, err
	}
	item.TelegramURL = playable.TelegramLink
	if !item.SkipArchive {
		item.Status = "上傳原始檔備份分段"
		_, err = client.uploadEvidencePartsWithCheckpoint(ctx, item, func(read, _ int64) {
			if progress != nil {
				progress(mp3Total+read, mp3Total+item.Size)
			}
		}, telegramPartSize, &item.ArchiveParts)
		if err != nil {
			return UploadResult{}, fmt.Errorf("原始檔備份失敗：%w", err)
		}
	}
	return playable, nil
}

func playableFileName(item *QueueItem, index, total int) string {
	base := []rune(strings.TrimSuffix(item.UploadedName, filepath.Ext(item.UploadedName)))
	if len(base) > 70 {
		base = base[:70]
	}
	return fmt.Sprintf("%s_%02d-%02d.mp3", string(base), index, total)
}

func (client *APIClient) uploadPlayableEvidence(ctx context.Context, item *QueueItem, progress func(int64, int64)) (UploadResult, error) {
	telegramURL := client.Config.TelegramAPIURL
	if telegramURL == "" {
		telegramURL = defaultTelegramAPIURL
	}
	apiURL, err := normalizeBaseURL(telegramURL)
	if err != nil {
		return UploadResult{}, err
	}
	item.UploadedName = uploadFileName(item)
	item.Status = "本機轉換可播放 MP3"
	directory, segments, err := createPlayableSegments(ctx, item.Path, telegramPartSize)
	if err != nil {
		return UploadResult{}, err
	}
	defer os.RemoveAll(directory)
	if len(item.UploadedParts) > len(segments) {
		return UploadResult{}, errors.New("已上傳分段數超過可播放分段數，請重新選取檔案")
	}
	var total int64
	for _, segment := range segments {
		total += segment.Size
	}
	item.PlayableCount = len(segments)
	uploadTotal := total
	var completed int64
	for index, segment := range segments {
		if index < len(item.UploadedParts) {
			completed += segment.Size
			continue
		}
		if err := ctx.Err(); err != nil {
			return UploadResult{}, err
		}
		item.Status = fmt.Sprintf("上傳可播放錄音 %d/%d", index+1, len(segments))
		file, err := os.Open(segment.Path)
		if err != nil {
			return UploadResult{}, err
		}
		name := playableFileName(item, index+1, len(segments))
		if index == 0 {
			item.PlayableName = name
		}
		caption := fmt.Sprintf("錄音日期：%s\n原檔：%s\n可直接播放 MP3：第 %d/%d 段\n原檔 SHA-256：%s", recordingDate(item), item.Name, index+1, len(segments), item.Hash)
		start := completed
		result, uploadErr := client.sendTelegramPart(ctx, file, apiURL, name, caption, 0, segment.Size, total, func(read, _ int64) {
			if progress != nil {
				progress(start+read, uploadTotal)
			}
		}, "sendAudio", "audio", telegramAudioTitle(item.Name, index+1, len(segments)))
		_ = file.Close()
		if uploadErr != nil {
			return UploadResult{}, fmt.Errorf("第 %d/%d 段可播放錄音上傳失敗：%w", index+1, len(segments), uploadErr)
		}
		item.UploadedParts = append(item.UploadedParts, result)
		completed += segment.Size
	}
	return item.UploadedParts[0], nil
}

func (client *APIClient) uploadEvidenceParts(ctx context.Context, item *QueueItem, progress func(int64, int64), partSize int64) (UploadResult, error) {
	return client.uploadEvidencePartsWithCheckpoint(ctx, item, progress, partSize, &item.UploadedParts)
}

func (client *APIClient) uploadEvidencePartsWithCheckpoint(ctx context.Context, item *QueueItem, progress func(int64, int64), partSize int64, uploaded *[]UploadResult) (UploadResult, error) {
	if partSize <= 0 {
		return UploadResult{}, errors.New("分段大小必須大於 0")
	}
	telegramURL := client.Config.TelegramAPIURL
	if telegramURL == "" {
		telegramURL = defaultTelegramAPIURL
	}
	apiURL, err := normalizeBaseURL(telegramURL)
	if err != nil {
		return UploadResult{}, err
	}
	file, err := os.Open(item.Path)
	if err != nil {
		return UploadResult{}, err
	}
	defer file.Close()
	item.UploadedName = uploadFileName(item)
	parts := int((item.Size + partSize - 1) / partSize)
	if parts == 0 {
		parts = 1
	}
	item.ArchiveCount = parts
	item.ArchiveDirect = parts == 1
	if len(*uploaded) > parts {
		return UploadResult{}, errors.New("已上傳分段數超過檔案分段數，請重新選取檔案")
	}
	for index := len(*uploaded); index < parts; index++ {
		if err := ctx.Err(); err != nil {
			return UploadResult{}, err
		}
		offset := int64(index) * partSize
		length := item.Size - offset
		if length > partSize {
			length = partSize
		}
		name := item.UploadedName
		caption := fmt.Sprintf("錄音日期：%s\n原始檔備份（未切割）：%s\n原檔 SHA-256：%s\n此檔可直接下載，不需要合併。", recordingDate(item), item.Name, item.Hash)
		if parts > 1 {
			name = fmt.Sprintf("%s.part%03dof%03d", item.UploadedName, index+1, parts)
			caption = fmt.Sprintf("錄音日期：%s\n原始檔備份：%s\n分段：%d/%d\n原檔 SHA-256：%s\n請下載全部分段，用合併工具還原原檔。", recordingDate(item), item.Name, index+1, parts, item.Hash)
		}
		result, err := client.sendTelegramPart(ctx, file, apiURL, name, caption, offset, length, item.Size, progress, "sendDocument", "document", "")
		if err != nil {
			return UploadResult{}, fmt.Errorf("第 %d/%d 段上傳失敗：%w", index+1, parts, err)
		}
		*uploaded = append(*uploaded, result)
	}
	return (*uploaded)[0], nil
}

func (client *APIClient) sendTelegramPart(ctx context.Context, file *os.File, apiURL, name, caption string, offset, length, total int64, progress func(int64, int64), method, fileField, audioTitle string) (UploadResult, error) {
	var header bytes.Buffer
	multipartWriter := multipart.NewWriter(&header)
	if err := multipartWriter.WriteField("chat_id", client.Config.TelegramChatID); err != nil {
		return UploadResult{}, err
	}
	// Telegram's General topic is the default destination. Sending thread ID 1
	// explicitly can fail with "message thread not found" on forum supergroups.
	if client.Config.TopicID > 1 {
		if err := multipartWriter.WriteField("message_thread_id", strconv.Itoa(client.Config.TopicID)); err != nil {
			return UploadResult{}, err
		}
	}
	if caption != "" {
		if err := multipartWriter.WriteField("caption", caption); err != nil {
			return UploadResult{}, err
		}
	}
	if audioTitle != "" {
		if err := multipartWriter.WriteField("title", audioTitle); err != nil {
			return UploadResult{}, err
		}
	}
	var partErr error
	if method == "sendAudio" {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", multipart.FileContentDisposition(fileField, name))
		header.Set("Content-Type", "audio/mpeg")
		_, partErr = multipartWriter.CreatePart(header)
	} else {
		_, partErr = multipartWriter.CreateFormFile(fileField, name)
	}
	if partErr != nil {
		return UploadResult{}, partErr
	}
	footer := []byte("\r\n--" + multipartWriter.Boundary() + "--\r\n")
	wrapped := &progressReader{reader: io.NewSectionReader(file, offset, length), total: length, callback: func(read, _ int64) {
		if progress != nil {
			progress(offset+read, total)
		}
	}}
	body := io.MultiReader(bytes.NewReader(header.Bytes()), wrapped, bytes.NewReader(footer))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL+"/bot"+client.Config.TelegramToken+"/"+method, body)
	if err != nil {
		return UploadResult{}, err
	}
	req.ContentLength = int64(header.Len()) + length + int64(len(footer))
	req.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	response, err := client.httpClient().Do(req)
	if err != nil {
		return UploadResult{}, fmt.Errorf("Telegram 連線失敗：%s", strings.ReplaceAll(err.Error(), client.Config.TelegramToken, "[已隱藏]"))
	}
	defer response.Body.Close()
	var telegram telegramSendResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&telegram); err != nil {
		return UploadResult{}, fmt.Errorf("Telegram 回應無法解析（HTTP %d）：%w", response.StatusCode, err)
	}
	if response.StatusCode >= 300 || !telegram.OK {
		if telegram.Description == "" {
			telegram.Description = fmt.Sprintf("HTTP %d", response.StatusCode)
		}
		return UploadResult{}, errors.New(strings.ReplaceAll(telegram.Description, client.Config.TelegramToken, "[已隱藏]"))
	}
	if telegram.Result.MessageID <= 0 {
		return UploadResult{}, errors.New("Telegram 未回傳訊息編號")
	}
	link := telegramMessageLink(client.Config.TelegramChatID, telegram)
	if link == "" {
		return UploadResult{}, errors.New("無法建立 Telegram 訊息連結；請使用公開群組 @帳號或 -100 開頭的超級群組 Chat ID")
	}
	return UploadResult{TelegramLink: link, MessageID: telegram.Result.MessageID}, nil
}

func (client *APIClient) processItem(ctx context.Context, item *QueueItem, progress func(int64, int64)) error {
	if item.Hash == "" {
		item.Status = "計算 SHA-256"
		hash, err := sha256File(item.Path)
		if err != nil {
			return err
		}
		item.Hash = hash
	}

	if item.MessageID == 0 {
		item.Status = "檢查重複"
		existing, err := client.evidenceByHash(ctx, item.Hash)
		if err != nil {
			return err
		}
		if existing != nil {
			if !client.UpgradeExisting || dualFormatTitlePattern.MatchString(existing.Title) {
				item.Status = "已存在，略過"
				return nil
			}
			if existing.ID == "" {
				return errors.New("既有錄音缺少資料庫 ID，無法更新可播放連結")
			}
			item.ExistingID = existing.ID
			item.ExistingTitle = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(existing.Title, legacyPlayableTitleSuffix), previousPlayableTitleSuffix), playableTitleSuffix)
			if !strings.HasSuffix(existing.Title, playableTitleSuffix) {
				item.SkipArchive = true
			}
		}

		item.Status = "上傳 Telegram"
		result, err := client.uploadEvidence(ctx, item, progress)
		if err != nil {
			return err
		}
		item.MessageID = result.MessageID
		item.TelegramURL = result.TelegramLink
	}

	item.Status = "寫入日期索引"
	title := strings.TrimSuffix(item.UploadedName, filepath.Ext(item.UploadedName))
	if item.ExistingTitle != "" {
		title = item.ExistingTitle
	}
	if item.ArchiveCount == 0 {
		item.ArchiveCount = int((item.Size + telegramPartSize - 1) / telegramPartSize)
		if item.ArchiveCount == 0 {
			item.ArchiveCount = 1
		}
	}
	if item.ArchiveDirect {
		title += fmt.Sprintf(" [MP3 %d段／原檔直傳]", item.PlayableCount)
	} else {
		title += fmt.Sprintf(" [MP3 %d段／原檔 %d段]", item.PlayableCount, item.ArchiveCount)
	}
	record := EvidenceRecord{
		LogDate: recordingDate(item), Title: title, FileName: item.PlayableName,
		TelegramURL: item.TelegramURL, MessageID: item.MessageID, FileHash: item.Hash,
	}
	if item.ExistingID != "" {
		if err := client.updateEvidencePlayable(ctx, item.ExistingID, title, item.PlayableName, item.TelegramURL, item.MessageID); err != nil {
			return err
		}
		item.Status = "已補齊雙格式"
	} else {
		if err := client.insertEvidence(ctx, record); err != nil {
			return err
		}
		item.Status = "完成"
	}
	item.Error = ""
	return nil
}
