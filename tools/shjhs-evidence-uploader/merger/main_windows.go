//go:build windows

package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

var (
	mainWindow  *walk.MainWindow
	folderInput *walk.LineEdit
	mergeButton *walk.PushButton
	statusLabel *walk.Label
	progressBar *walk.ProgressBar
	logBox      *walk.TextEdit
)

func appendLog(message string) {
	mainWindow.Synchronize(func() {
		logBox.AppendText(fmt.Sprintf("[%s] %s\r\n", time.Now().Format("15:04:05"), message))
	})
}

func chooseFolder() {
	dialog := &walk.FileDialog{Title: "選擇已下載 Telegram 分段的資料夾", InitialDirPath: strings.TrimSpace(folderInput.Text())}
	ok, err := dialog.ShowBrowseFolder(mainWindow)
	if err != nil {
		walk.MsgBox(mainWindow, "選取資料夾失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if ok && dialog.FilePath != "" {
		folderInput.SetText(dialog.FilePath)
	}
}

func beginMerge() {
	directory := strings.TrimSpace(folderInput.Text())
	if directory == "" {
		walk.MsgBox(mainWindow, "請選擇資料夾", "請選擇包含 .part001of004 等分段檔案的資料夾。", walk.MsgBoxIconWarning)
		return
	}
	groups, err := scanPartGroups(directory)
	if err != nil {
		walk.MsgBox(mainWindow, "讀取資料夾失敗", err.Error(), walk.MsgBoxIconError)
		return
	}
	if len(groups) == 0 {
		walk.MsgBox(mainWindow, "找不到分段", "此資料夾沒有 .part001of004 這類分段檔案。請先從 Telegram 下載所有分段。", walk.MsgBoxIconInformation)
		return
	}
	outputDirectory := filepath.Join(directory, "merged")
	mergeButton.SetEnabled(false)
	appendLog(fmt.Sprintf("📂 找到 %d 組分段；合併後將儲存至 %s", len(groups), outputDirectory))
	go func() {
		completed, failed := 0, 0
		for _, group := range groups {
			group := group
			mainWindow.Synchronize(func() {
				statusLabel.SetText("正在處理：" + group.OutputName)
				progressBar.SetValue(0)
			})
			path, hash, err := mergePartGroup(group, outputDirectory, func(done, total int64) {
				percent := 0
				if total > 0 {
					percent = int(done * 100 / total)
				}
				mainWindow.Synchronize(func() { progressBar.SetValue(percent) })
			})
			if err != nil {
				failed++
				appendLog("❌ " + group.Name + "：" + err.Error())
				continue
			}
			completed++
			appendLog("✅ 已合併：" + path)
			appendLog("   SHA-256：" + hash)
		}
		mainWindow.Synchronize(func() {
			mergeButton.SetEnabled(true)
			statusLabel.SetText(fmt.Sprintf("完成 %d 組；未完成／失敗 %d 組", completed, failed))
		})
		appendLog("請將顯示的 SHA-256 與 Telegram 訊息中的原檔 SHA-256 比對。")
	}()
}

func main() {
	err := MainWindow{
		AssignTo: &mainWindow,
		Title:    "SHJHS Telegram 錄音分段合併工具",
		MinSize:  Size{Width: 760, Height: 430},
		Layout:   VBox{Margins: Margins{Left: 12, Top: 12, Right: 12, Bottom: 12}},
		Children: []Widget{
			Label{Text: "SHJHS 錄音分段合併", Font: Font{PointSize: 15, Bold: true}},
			Label{Text: "將同一原檔的所有 .part001of004 等分段下載至同一資料夾；程式會自動分組、檢查缺段並合併。"},
			Composite{Layout: HBox{}, Children: []Widget{
				LineEdit{AssignTo: &folderInput, CueBanner: "已下載分段的資料夾路徑"},
				PushButton{Text: "📁 選擇資料夾", OnClicked: chooseFolder},
			}},
			Composite{Layout: HBox{}, Children: []Widget{
				PushButton{AssignTo: &mergeButton, Text: "合併所有完整分段", OnClicked: beginMerge},
				HSpacer{},
				Label{AssignTo: &statusLabel, Text: "尚未開始"},
			}},
			ProgressBar{AssignTo: &progressBar, MinValue: 0, MaxValue: 100},
			TextEdit{AssignTo: &logBox, ReadOnly: true, VScroll: true, MinSize: Size{Height: 220}},
		},
	}.Create()
	if err != nil {
		log.Fatal(err)
	}
	appendLog("輸出檔案會放在所選資料夾的 merged 子資料夾；原始分段不會被修改。")
	mainWindow.Run()
}
