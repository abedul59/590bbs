//go:build windows

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"shjhs-evidence-uploader/internal/mergeparts"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type queueModel struct {
	walk.TableModelBase
	items []*QueueItem
}

func (model *queueModel) RowCount() int { return len(model.items) }

func (model *queueModel) Value(row, column int) interface{} {
	if row < 0 || row >= len(model.items) {
		return ""
	}
	item := model.items[row]
	switch column {
	case 0:
		return item.Name
	case 1:
		return item.RecordingAt.Format("2006-01-02 15:04:05")
	case 2:
		return item.DateSource
	case 3:
		return formatSize(item.Size)
	case 4:
		if item.Error != "" {
			return item.Status + "：" + item.Error
		}
		return item.Status
	default:
		return ""
	}
}

func formatSize(size int64) string {
	const mb = 1024 * 1024
	if size >= mb {
		return fmt.Sprintf("%.1f MB", float64(size)/mb)
	}
	return fmt.Sprintf("%.1f KB", float64(size)/1024)
}

var (
	mainWindow         *walk.MainWindow
	telegramTokenInput *walk.LineEdit
	telegramChatInput  *walk.LineEdit
	supabaseInput      *walk.LineEdit
	supabaseKeyInput   *walk.LineEdit
	topicInput         *walk.LineEdit
	tableView          *walk.TableView
	progressBar        *walk.ProgressBar
	statusLabel        *walk.Label
	logBox             *walk.TextEdit
	selectButton       *walk.PushButton
	folderButton       *walk.PushButton
	singleButton       *walk.PushButton
	checkButton        *walk.PushButton
	upgradeCheck       *walk.CheckBox
	uploadButton       *walk.PushButton
	clearButton        *walk.PushButton
	cancelButton       *walk.PushButton
	restoreButton      *walk.PushButton
	model              = &queueModel{}
	configPath         string
	configLoadNote     string
	telegramAPIURL     = defaultTelegramAPIURL
	cancelUpload       context.CancelFunc
	lastSelectedDir    string
)

func applicationDirectory() string {
	executable, err := os.Executable()
	if err == nil {
		return filepath.Dir(executable)
	}
	directory, _ := os.Getwd()
	return directory
}

func appendLog(message string) {
	if mainWindow == nil || logBox == nil {
		return
	}
	mainWindow.Synchronize(func() {
		logBox.AppendText(fmt.Sprintf("[%s] %s\r\n", time.Now().Format("15:04:05"), message))
	})
}

func configFromForm() (AppConfig, error) {
	topicID, err := strconv.Atoi(strings.TrimSpace(topicInput.Text()))
	if err != nil {
		return AppConfig{}, fmt.Errorf("Telegram Topic ID 格式錯誤")
	}
	config := AppConfig{
		TelegramAPIURL: telegramAPIURL,
		TelegramToken:  strings.TrimSpace(telegramTokenInput.Text()), TelegramChatID: strings.TrimSpace(telegramChatInput.Text()),
		SupabaseURL: strings.TrimSpace(supabaseInput.Text()), SupabaseKey: strings.TrimSpace(supabaseKeyInput.Text()), TopicID: topicID,
	}
	if err := validateConfig(config); err != nil {
		return AppConfig{}, err
	}
	return config, nil
}

func persistFormConfig(showMessage bool) (AppConfig, bool) {
	config, err := configFromForm()
	if err != nil {
		walk.MsgBox(mainWindow, "設定不完整", err.Error(), walk.MsgBoxIconWarning)
		return AppConfig{}, false
	}
	if err := saveConfig(configPath, config); err != nil {
		walk.MsgBox(mainWindow, "儲存失敗", err.Error(), walk.MsgBoxIconError)
		return AppConfig{}, false
	}
	if showMessage {
		appendLog("💾 設定已儲存於 EXE 旁的 config.json。")
	}
	return config, true
}

func setBusy(busy bool) {
	selectButton.SetEnabled(!busy)
	folderButton.SetEnabled(!busy)
	singleButton.SetEnabled(!busy)
	checkButton.SetEnabled(!busy)
	upgradeCheck.SetEnabled(!busy)
	uploadButton.SetEnabled(!busy && len(model.items) > 0)
	clearButton.SetEnabled(!busy && len(model.items) > 0)
	cancelButton.SetEnabled(busy)
	restoreButton.SetEnabled(!busy)
}

func restoreDownloadedParts() {
	dialog := &walk.FileDialog{Title: "選擇已下載原始分段的資料夾", InitialDirPath: lastSelectedDir}
	ok, err := dialog.ShowBrowseFolder(mainWindow)
	if err != nil {
		walk.MsgBox(mainWindow, "選取資料夾失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if !ok || dialog.FilePath == "" {
		return
	}
	groups, err := mergeparts.ScanPartGroups(dialog.FilePath)
	if err != nil {
		walk.MsgBox(mainWindow, "讀取分段失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if len(groups) == 0 {
		walk.MsgBox(mainWindow, "找不到分段", "此資料夾沒有 .part001of004 這類檔案。未切割的原始檔可直接下載，不需還原。", walk.MsgBoxIconInformation)
		return
	}
	outputDirectory := filepath.Join(dialog.FilePath, "merged")
	setBusy(true)
	cancelButton.SetEnabled(false)
	appendLog(fmt.Sprintf("📂 還原 %d 組原始檔分段；輸出至 %s", len(groups), outputDirectory))
	go func() {
		completed, failed := 0, 0
		for _, group := range groups {
			group := group
			mainWindow.Synchronize(func() {
				statusLabel.SetText("還原中：" + group.OutputName)
				progressBar.SetValue(0)
			})
			path, hash, err := mergeparts.MergePartGroup(group, outputDirectory, func(done, total int64) {
				if total > 0 {
					mainWindow.Synchronize(func() { progressBar.SetValue(int(done * 100 / total)) })
				}
			})
			if err != nil {
				failed++
				appendLog("❌ 還原失敗：" + group.Name + "：" + err.Error())
				continue
			}
			completed++
			appendLog("✅ 已還原：" + path)
			appendLog("   原始檔 SHA-256：" + hash + "（請與 Telegram 訊息比對）")
		}
		mainWindow.Synchronize(func() {
			setBusy(false)
			statusLabel.SetText(fmt.Sprintf("還原完成 %d 組，失敗 %d 組", completed, failed))
		})
	}()
}

func refreshQueue() {
	model.PublishRowsReset()
	uploadButton.SetEnabled(len(model.items) > 0)
	clearButton.SetEnabled(len(model.items) > 0)
	statusLabel.SetText(fmt.Sprintf("已選取 %d 個檔案，分布於 %d 個日期", len(model.items), countDates(model.items)))
}

func countDates(items []*QueueItem) int {
	dates := map[string]struct{}{}
	for _, item := range items {
		dates[recordingDate(item)] = struct{}{}
	}
	return len(dates)
}

func selectFiles() {
	dialog := new(walk.FileDialog)
	dialog.Title = "選擇 SHJHS 錄音證據（可多選）"
	dialog.Filter = "錄音檔 (*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.flac;*.amr;*.wma;*.3gp;*.3gpp)|*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.flac;*.amr;*.wma;*.3gp;*.3gpp|所有檔案 (*.*)|*.*"
	dialog.InitialDirPath = lastSelectedDir
	ok, err := dialog.ShowOpenMultiple(mainWindow)
	if err != nil {
		walk.MsgBox(mainWindow, "選取失敗", err.Error()+"\n如果 Windows 不支援此位置的多選，請改按「選取整個資料夾」。", walk.MsgBoxIconError)
		return
	}
	if !ok || len(dialog.FilePaths) == 0 {
		return
	}
	addFiles(dialog.FilePaths)
}

func selectSingleFile() {
	dialog := new(walk.FileDialog)
	dialog.Title = "加入一個 SHJHS 錄音檔"
	dialog.Filter = "錄音檔 (*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.flac;*.amr;*.wma;*.3gp;*.3gpp)|*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.flac;*.amr;*.wma;*.3gp;*.3gpp|所有檔案 (*.*)|*.*"
	dialog.InitialDirPath = lastSelectedDir
	ok, err := dialog.ShowOpen(mainWindow)
	if err != nil {
		walk.MsgBox(mainWindow, "選取失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if ok && dialog.FilePath != "" {
		addFiles([]string{dialog.FilePath})
	}
}

func selectFolder() {
	dialog := &walk.FileDialog{Title: "選擇存放 SHJHS 錄音檔的資料夾", InitialDirPath: lastSelectedDir}
	ok, err := dialog.ShowBrowseFolder(mainWindow)
	if err != nil {
		walk.MsgBox(mainWindow, "選取資料夾失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if !ok || dialog.FilePath == "" {
		return
	}
	paths, err := recordingFilesInDirectory(dialog.FilePath)
	if err != nil {
		walk.MsgBox(mainWindow, "讀取資料夾失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if len(paths) == 0 {
		walk.MsgBox(mainWindow, "找不到錄音檔", "此資料夾沒有支援的錄音檔；請選取存放錄音檔的資料夾。", walk.MsgBoxIconInformation)
		return
	}
	lastSelectedDir = dialog.FilePath
	addFiles(paths)
}

func addFiles(paths []string) {
	existing := map[string]bool{}
	for _, item := range model.items {
		existing[strings.ToLower(item.Path)] = true
	}
	added := 0
	for _, path := range paths {
		if existing[strings.ToLower(path)] {
			continue
		}
		item, itemErr := makeQueueItem(path)
		if itemErr != nil {
			appendLog("❌ 無法加入 " + filepath.Base(path) + "：" + itemErr.Error())
			continue
		}
		model.items = append(model.items, item)
		existing[strings.ToLower(path)] = true
		lastSelectedDir = filepath.Dir(path)
		added++
	}
	sortQueue(model.items)
	refreshQueue()
	appendLog(fmt.Sprintf("📂 新增 %d 個檔案；已依錄音日期排序。", added))
	for index, item := range model.items {
		if index == 10 {
			appendLog(fmt.Sprintf("  其餘 %d 個檔案已加入清單。", len(model.items)-10))
			break
		}
		appendLog(fmt.Sprintf("  %s → %s（%s）", item.Name, recordingDate(item), item.DateSource))
	}
}

func clearQueue() {
	model.items = nil
	progressBar.SetValue(0)
	refreshQueue()
	statusLabel.SetText("尚未選取檔案")
	appendLog("🧹 已清除上傳清單。")
}

func checkTelegramConnection() {
	config, err := configFromForm()
	if err != nil {
		walk.MsgBox(mainWindow, "設定不完整", err.Error(), walk.MsgBoxIconWarning)
		return
	}
	checkButton.SetEnabled(false)
	uploadButton.SetEnabled(false)
	appendLog("🔎 正在確認 Bot 身分與目標群組…")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		info, err := (&APIClient{Config: config}).checkTelegramChat(ctx)
		mainWindow.Synchronize(func() {
			checkButton.SetEnabled(true)
			uploadButton.SetEnabled(len(model.items) > 0 && cancelUpload == nil)
		})
		if err != nil {
			appendLog("❌ Telegram 設定檢查失敗：" + err.Error())
			return
		}
		appendLog(fmt.Sprintf("✅ Telegram 連線正常：Bot @%s 可存取「%s」（%d）。", info.BotUsername, info.ChatTitle, info.ChatID))
	}()
}

func beginUpload() {
	config, ok := persistFormConfig(false)
	if !ok || len(model.items) == 0 {
		return
	}
	upgradeExisting := upgradeCheck.Checked()
	ctx, cancel := context.WithCancel(context.Background())
	cancelUpload = cancel
	setBusy(true)
	progressBar.SetValue(0)
	appendLog(fmt.Sprintf("🚀 開始處理 %d 個檔案。", len(model.items)))

	go func() {
		defer func() {
			mainWindow.Synchronize(func() {
				setBusy(false)
				cancelUpload = nil
			})
		}()
		client := &APIClient{Config: config, UpgradeExisting: upgradeExisting}
		if upgradeExisting {
			appendLog("ℹ️ 將已存在的錄音補齊 MP3 或原始檔備份；Telegram 上的舊訊息不會刪除。")
		}
		appendLog("🔎 上傳前確認 Bot 與目標群組…")
		info, err := client.checkTelegramChat(ctx)
		if err != nil {
			appendLog("❌ Telegram 設定檢查失敗：" + err.Error())
			mainWindow.Synchronize(func() { statusLabel.SetText("Telegram 設定檢查失敗；請核對 Bot Token 與 Chat ID") })
			return
		}
		appendLog(fmt.Sprintf("✅ Bot @%s 已連線至「%s」（%d）。", info.BotUsername, info.ChatTitle, info.ChatID))
		completed, failed := 0, 0
		for index, item := range model.items {
			if ctx.Err() != nil {
				appendLog("⏹️ 已取消後續上傳。")
				break
			}
			if item.Status == "完成" || item.Status == "已存在，略過" || item.Status == "已補齊雙格式" {
				completed++
				continue
			}
			item.Error = ""
			appendLog(fmt.Sprintf("⏳ [%d/%d] %s → %s", index+1, len(model.items), item.Name, recordingDate(item)))
			appendLog("ℹ️ 錄音日期：" + recordingDate(item) + "；處理可播放 MP3 與可還原的原始檔分段。")
			mainWindow.Synchronize(func() {
				model.PublishRowsChanged(index, index)
				statusLabel.SetText(fmt.Sprintf("處理中 %d/%d：%s", index+1, len(model.items), item.Name))
			})
			err := client.processItem(ctx, item, func(read, total int64) {
				percentage := 0
				if total > 0 {
					percentage = int(float64(read) / float64(total) * 100)
				}
				mainWindow.Synchronize(func() { progressBar.SetValue(percentage) })
			})
			if err != nil {
				item.Status = "失敗，可重試"
				item.Error = err.Error()
				failed++
				appendLog("❌ " + item.Name + "：" + err.Error())
			} else {
				completed++
				if item.Status == "已存在，略過" {
					appendLog("⏭️ 已有相同 SHA-256，略過：" + item.Name)
				} else if item.Status == "已更新可播放版" {
					appendLog("✅ 已更新網站索引為可播放錄音：" + item.Name)
				} else {
					appendLog(fmt.Sprintf("✅ 已歸檔至 %s：%s", recordingDate(item), item.Name))
				}
			}
			mainWindow.Synchronize(func() {
				model.PublishRowsChanged(index, index)
				if err == nil {
					progressBar.SetValue(100)
				}
			})
		}
		mainWindow.Synchronize(func() {
			statusLabel.SetText(fmt.Sprintf("完成 %d，失敗 %d；失敗項目可再次按上傳重試", completed, failed))
		})
		appendLog(fmt.Sprintf("🏁 作業結束：完成／略過 %d，失敗 %d。", completed, failed))
	}()
}

func loadInitialConfig() AppConfig {
	directory := applicationDirectory()
	workingDirectory, _ := os.Getwd()
	configPath = resolveConfigPath(directory, workingDirectory)
	config, err := loadConfig(configPath)
	if err != nil {
		configLoadNote = "⚠️ 無法讀取設定檔 " + configPath + "：" + err.Error()
		config = AppConfig{TelegramAPIURL: defaultTelegramAPIURL}
	} else if _, statErr := os.Stat(configPath); statErr == nil {
		configLoadNote = "✅ 已載入設定檔：" + configPath
	} else {
		configLoadNote = "ℹ️ 找不到 config.json；請放在 EXE 同一資料夾：" + configPath
	}
	if oldConfig, oldErr := loadConfig(filepath.Join(directory, configName)); oldErr == nil {
		fillMissingConfig(&config, oldConfig)
	}
	if userConfigDir, configErr := os.UserConfigDir(); configErr == nil {
		if oldConfig, oldErr := loadConfig(filepath.Join(userConfigDir, "590bbs", configName)); oldErr == nil {
			fillMissingConfig(&config, oldConfig)
		}
	}
	topicID, _ := strconv.Atoi(strings.TrimSpace(os.Getenv("SHJHS_TELEGRAM_TOPIC_ID")))
	fillMissingConfig(&config, AppConfig{
		SupabaseURL: os.Getenv("SUPABASE_URL"), SupabaseKey: os.Getenv("SUPABASE_KEY"),
		TelegramToken:  firstNonEmpty(os.Getenv("SHJHS_TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_BOT_TOKEN")),
		TelegramChatID: firstNonEmpty(os.Getenv("SHJHS_TELEGRAM_CHAT_ID"), os.Getenv("TELEGRAM_CHAT_ID")),
		TopicID:        topicID,
	})
	return config
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func main() {
	config := loadInitialConfig()
	telegramAPIURL = config.TelegramAPIURL
	err := MainWindow{
		AssignTo: &mainWindow,
		Title:    "SHJHS 輔導錄音自動歸檔工具",
		MinSize:  Size{Width: 980, Height: 720},
		Layout:   VBox{Margins: Margins{Left: 12, Top: 12, Right: 12, Bottom: 12}},
		Children: []Widget{
			Label{Text: "SHJHS 輔導紀錄中心｜錄音證據批次上傳", Font: Font{PointSize: 15, Bold: true}},
			Label{Text: "日期判斷：優先採檔名日期；否則取 Windows 建立／修改時間中較早者。由本機直接上傳 Telegram 與 Supabase。"},
			GroupBox{
				Title: "共用連線設定（啟動時預讀；只儲存在本機）", Layout: Grid{Columns: 4},
				Children: []Widget{
					Label{Text: "Supabase URL"}, LineEdit{AssignTo: &supabaseInput, Text: config.SupabaseURL, ColumnSpan: 3},
					Label{Text: "Supabase Key"}, LineEdit{AssignTo: &supabaseKeyInput, Text: config.SupabaseKey, PasswordMode: true, ColumnSpan: 3},
					Label{Text: "Telegram Bot Token"}, LineEdit{AssignTo: &telegramTokenInput, Text: config.TelegramToken, PasswordMode: true, ColumnSpan: 3},
					Label{Text: "Telegram Chat ID"}, LineEdit{AssignTo: &telegramChatInput, Text: config.TelegramChatID, ColumnSpan: 3},
					Label{Text: "Telegram Topic ID（1＝一般）"}, LineEdit{AssignTo: &topicInput, ColumnSpan: 3, Text: func() string {
						if config.TopicID > 0 {
							return strconv.Itoa(config.TopicID)
						}
						return ""
					}()},
				},
			},
			Composite{Layout: HBox{}, Children: []Widget{
				Label{Text: "設定檔：" + configPath}, HSpacer{},
				PushButton{AssignTo: &checkButton, Text: "🔎 檢查 Telegram", OnClicked: checkTelegramConnection},
				PushButton{Text: "💾 儲存共用設定", OnClicked: func() { persistFormConfig(true) }},
			}},
			Composite{Layout: HBox{}, Children: []Widget{
				PushButton{AssignTo: &folderButton, Text: "📁 加入整個資料夾", OnClicked: selectFolder},
				PushButton{AssignTo: &selectButton, Text: "📂 多選檔案", OnClicked: selectFiles},
				PushButton{AssignTo: &singleButton, Text: "＋ 加入單檔", OnClicked: selectSingleFile},
				PushButton{AssignTo: &clearButton, Text: "清除清單", Enabled: false, OnClicked: clearQueue},
				HSpacer{},
				PushButton{AssignTo: &uploadButton, Text: "🚀 自動分日期並全部上傳", Enabled: false, OnClicked: beginUpload},
				PushButton{AssignTo: &cancelButton, Text: "停止", Enabled: false, OnClicked: func() {
					if cancelUpload != nil {
						cancelUpload()
					}
				}},
			}},
			Composite{Layout: HBox{}, Children: []Widget{
				PushButton{AssignTo: &restoreButton, Text: "🧩 還原已下載的原始分段", OnClicked: restoreDownloadedParts},
				Label{Text: "小檔直接下載；大型原始檔下載全部 .part 後在這裡還原。"},
			}},
			CheckBox{AssignTo: &upgradeCheck, Text: "補齊已存在錄音的 MP3／原始檔備份（舊訊息保留）"},
			Label{AssignTo: &statusLabel, Text: "尚未選取檔案"},
			TableView{
				AssignTo: &tableView, Model: model, AlternatingRowBG: true, LastColumnStretched: true,
				Columns: []TableViewColumn{
					{Title: "檔名", Width: 260}, {Title: "判定日期時間", Width: 145}, {Title: "日期來源", Width: 120},
					{Title: "大小", Width: 85}, {Title: "狀態／錯誤", Width: 280},
				},
			},
			Label{Text: "目前檔案進度"}, ProgressBar{AssignTo: &progressBar, MinValue: 0, MaxValue: 100},
			TextEdit{AssignTo: &logBox, ReadOnly: true, VScroll: true, MinSize: Size{Height: 150}},
		},
	}.Create()
	if err != nil {
		log.Fatal(err)
	}
	appendLog("✅ 工具已啟動。已預讀本機共用設定；檔案處理與 SHA-256 計算都在本機執行，不經 Render。")
	appendLog(configLoadNote)
	if config.TelegramToken == "" || config.TelegramChatID == "" || config.TopicID == 0 {
		appendLog("ℹ️ 首次直傳 Telegram 需補填 Bot Token、Chat ID 與 Topic ID，儲存一次後會自動預讀。")
	}
	mainWindow.Run()
}
