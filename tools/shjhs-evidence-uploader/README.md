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
3. 45 MiB 以下的原檔直接上傳 Telegram。較大的檔案由本機附帶的 `ffmpeg.exe` 轉成約 30 分鐘一段的 MP3，使用 Telegram 音訊播放器發送，每段可直接聽；同時把原檔切成無損分段備份。全部在這台電腦處理，不經 Render。成功的段落在同一次選檔期間重試時不會重傳。
4. 將第一段可播放音訊的 Telegram 連結、訊息編號、原檔名、原檔 SHA-256 與自動判斷的 `log_date` 寫入 Supabase。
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

Telegram 公開 Bot API 的單檔限制約 50 MB。大型錄音的可播放檔名以 `.listen001of003.mp3` 標示，可在 Telegram 直接逐段播放，無須合併。工具也會上傳 `.part001of003` 等原始無損分段，以保留精確原檔；原始檔備份若要還原，才需要下載全部分段並依序合併。MP3 轉檔會有音質損失，Telegram 訊息中的 SHA-256 是**原始檔**的雜湊值，不是 MP3 的雜湊值。只有兩種備份都上傳成功才會寫入 Supabase 索引。

新版 Windows ZIP 內含 `ffmpeg.exe` 和授權文件，請與 `SHJHS_Evidence_Uploader.exe` 放在同一資料夾。FFmpeg Windows 建置來源：[BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds)，FFmpeg 原始碼：[FFmpeg](https://ffmpeg.org/download.html)。舊版已上傳的 `.part` 檔不會自動變成可播放音訊。

若要更新舊版已上傳的大型錄音，請選取電腦上的**原始錄音檔**，勾選「更新已存在的大型錄音為可播放 MP3」，再按上傳。工具會辨識相同 SHA-256 的既有資料，新增可播放 MP3 訊息並將原本的網站索引連結改指向第一段 MP3；Telegram 上既有的無損分段會保留，且不會重傳。本版已更新過的資料會略過，避免重複轉檔。這個選項預設關閉。

新版 MP3 會清除原始錄音內嵌的舊標題，並明確以目前檔名與段號設定 Telegram 音訊標題。若先前 MP3 的標題或下載名稱錯誤，也可勾選上述選項並重新選取本機原始檔，讓網站索引改連到修正後的新音訊；舊 Telegram 訊息不會被刪除。

Windows 使用者可直接執行同套件中的 `SHJHS_Evidence_Merger.exe`：選擇分段下載資料夾，程式會自動分組、檢查缺段、合併至 `merged` 子資料夾，並顯示 SHA-256。詳見 `merger/README.md`。

## 本機建置

```bash
go install github.com/akavel/rsrc@latest
rsrc -manifest app.exe.manifest -o rsrc_windows_amd64.syso
go test ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o SHJHS_Evidence_Uploader.exe .
```

實際憑證與本機設定檔都不會包進 EXE。
