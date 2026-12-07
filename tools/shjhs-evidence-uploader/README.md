# SHJHS 輔導錄音自動歸檔工具

Windows GUI 工具，用來一次選取多個 SHJHS 輔導錄音，依每個檔案自己的日期上傳至 Telegram 備份，並在 `590bbs` 的 `evidence_logs.log_date` 建立索引。網站「SHJHS 輔導紀錄中心」月曆會在各自日期顯示錄音證據。

## 日期判斷

每個檔案獨立判斷，優先順序如下：

1. 檔名內的西元日期與時間，例如 `REC_20261123_083045.m4a`、`2026-11-23 08.30.mp3`。
2. Windows 檔案建立時間與修改時間中較早者。錄音被複製到電腦時，建立時間通常會變成複製當下，因此較早的修改時間更接近原始錄音日期。

可用「加入整個資料夾」一次載入該資料夾內的錄音檔（不含子資料夾），也可多選檔案或逐一加入單檔。若 Windows 在目前位置顯示「無法從此位置開啟多個項目」，請改用「加入整個資料夾」；如果錄音位於雲端虛擬位置，請先下載到本機資料夾。選檔後，表格會先顯示判定結果與日期來源，再開始上傳。清單會依日期排序，但不會修改原始錄音檔。

## 上傳流程

1. 計算本機 SHA-256。
2. 查詢 `evidence_logs.file_hash`，相同檔案已存在時直接略過。
3. 所有錄音由本機附帶的 `ffmpeg.exe` 轉為 MP3；較長錄音約每 30 分鐘一段。每段 MP3 都能單獨播放及下載，不需合併。原始檔在 45 MiB 以下時直接上傳、不切割；超過時按位元組切成 `.part001of004` 等無損分段。全部在這台電腦處理，不經 Render。成功的段落在同一次選檔期間重試時不會重傳。
4. 兩種格式都上傳成功後，將第一段 MP3 的 Telegram 連結、訊息編號、MP3 檔名、原始檔 SHA-256、MP3／原始檔段數與自動判斷的 `log_date` 寫入 Supabase。
5. 若 Telegram 已成功但 Supabase 暫時失敗，按一次上傳即可只重試資料庫寫入，不會重傳 Telegram。

## 第一次使用

將 `config.example.json` 複製為 EXE 旁的 `config.json`，自行填入下列資訊，啟動 `SHJHS_Evidence_Uploader.exe` 時會自動讀取。程式會在畫面及日誌顯示實際使用的設定檔路徑；若 EXE 旁找不到，也會查詢啟動時的工作目錄：

- Supabase URL
- Supabase anon key
- Telegram Bot Token（BotFather 提供；Bot 必須已加入目標群組，並有發送檔案權限）
- Telegram Chat ID（`-100` 開頭的超級群組 ID，或公開群組的 `@名稱`）
- Telegram Topic ID（該群組的討論主題 ID）

若要上傳到群組的「General／一般」主題，填 `topic_id: 1`。工具會讓 Telegram 使用預設主題；只有其他主題才會送出 `message_thread_id`。直接傳 `message_thread_id=1` 可能被 Telegram 回覆 `message thread not found`。

按「儲存共用設定」後，資料會寫回 EXE 旁的 `config.json`，並保留檔案中其他設定欄位。若尚未建立 `config.json`，工具也可讀取舊版 `shjhs_uploader_config.json`、Windows 使用者設定資料夾中的舊設定，以及 `SUPABASE_URL`、`SUPABASE_KEY`、`SHJHS_TELEGRAM_BOT_TOKEN`、`SHJHS_TELEGRAM_CHAT_ID`、`SHJHS_TELEGRAM_TOPIC_ID` 環境變數。Bot Token 與 Supabase Key 只存在本機設定／環境，不會包進 EXE 或提交到 Git；請勿分享該設定檔。

按「檢查 Telegram」可先確認 Token 對應的機器人名稱，以及它能否讀取設定的群組。批次上傳也會先執行此檢查，避免大型錄音傳到一半才發現 `chat not found`。若顯示 `chat not found`，請確認 `telegram_bot_token` 屬於已加入目標群組的那一個 Bot，並核對 `telegram_chat_id`。私人超級群組的訊息連結若是 `https://t.me/c/1234567890/99`，對應 Chat ID 為 `-1001234567890`；公開群組可填 `@群組名稱`。請勿把 Bot Token 貼到公開訊息或截圖。

Telegram 公開 Bot API 的單檔限制約 50 MB，工具以 45 MiB 作為原始檔直傳門檻，為傳輸留餘裕。MP3 檔名以日期開頭，尾碼 `_01-08.mp3` 表示共 8 段中的第 1 段；每段都可獨立播放。小型原始檔以日期前綴直接上傳，例如 `2026-07-28_110502_聲音_123[1].3gpp`。大型原始檔才會分段，例如 `2026-07-28_110502_聲音_123[1].3gpp.part001of004`。同一套上傳工具提供「還原已下載的原始分段」按鈕：把全部 `.part` 下載至同一資料夾，選擇該資料夾，還原檔會存到 `merged` 子資料夾，並顯示 SHA-256。請與 Telegram 訊息上的**原始檔** SHA-256 比對；此值不是 MP3 的雜湊值。網站索引連至第一段 MP3，其餘 MP3 和原始備份在同一 Telegram 群組。

新版 Windows ZIP 內含 `ffmpeg.exe` 和授權文件，請與 `SHJHS_Evidence_Uploader.exe` 放在同一資料夾。FFmpeg Windows 建置來源：[BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds)，FFmpeg 原始碼：[FFmpeg](https://ffmpeg.org/download.html)。舊版已上傳的 `.part` 檔不會自動變成可播放音訊。

若要補齊舊版已上傳的錄音，請選取電腦上的**原始錄音檔**，勾選「補齊已存在錄音的 MP3／原始檔備份」，再按上傳。MP3 專用版的資料會重新上傳短檔名 MP3，並補傳原始檔分段；更早期已有原始分段的資料只重新上傳短檔名 MP3。網站索引會指向新的 MP3。舊 Telegram 訊息保留；已標示雙格式的資料會略過。這個選項預設關閉。

新版 MP3 會清除原始錄音內嵌的舊標題，並明確以目前檔名與段號設定 Telegram 音訊標題。

新舊版上傳的 `.part` 原始分段均可在同一套 `SHJHS_Evidence_Uploader.exe` 中還原；還原功能不需要 Telegram、Supabase 設定或網路連線。小型原始檔及 MP3 不需要合併。程式不修改分段，也不覆蓋已存在的還原檔；缺段時會顯示錯誤。

## 本機建置

```bash
go install github.com/akavel/rsrc@latest
rsrc -manifest app.exe.manifest -o rsrc_windows_amd64.syso
go test ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o SHJHS_Evidence_Uploader.exe .
```

實際憑證與本機設定檔都不會包進 EXE。
