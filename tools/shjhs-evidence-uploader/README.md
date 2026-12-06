# SHJHS 輔導錄音自動歸檔工具

Windows GUI 工具，用來一次選取多個 SHJHS 輔導錄音，依每個檔案自己的日期上傳至 Telegram 備份，並在 `590bbs` 的 `evidence_logs.log_date` 建立索引。網站「SHJHS 輔導紀錄中心」月曆會在各自日期顯示錄音證據。

## 日期判斷

每個檔案獨立判斷，優先順序如下：

1. 檔名內的西元日期與時間，例如 `REC_20261123_083045.m4a`、`2026-11-23 08.30.mp3`。
2. Windows 檔案建立時間與修改時間中較早者。錄音被複製到電腦時，建立時間通常會變成複製當下，因此較早的修改時間更接近原始錄音日期。

選檔後，表格會先顯示判定結果與日期來源，再開始上傳。清單會依日期排序，但不會修改原始錄音檔。

## 上傳流程

1. 計算本機 SHA-256。
2. 查詢 `evidence_logs.file_hash`，相同檔案已存在時直接略過。
3. 由這台電腦直接串流上傳至 Telegram Bot API `sendDocument`，不經 Render，也不會把整個大檔讀入記憶體。
4. 將 Telegram 連結、訊息編號、檔名、SHA-256 與自動判斷的 `log_date` 寫入 Supabase。
5. 若 Telegram 已成功但 Supabase 暫時失敗，按一次上傳即可只重試資料庫寫入，不會重傳 Telegram。

## 第一次使用

將 `config.example.json` 複製為 EXE 旁的 `config.json`，自行填入下列資訊，啟動 `SHJHS_Evidence_Uploader.exe` 時會自動讀取：

- Supabase URL
- Supabase anon key
- Telegram Bot Token（BotFather 提供；Bot 必須已加入目標群組，並有發送檔案權限）
- Telegram Chat ID（`-100` 開頭的超級群組 ID，或公開群組的 `@名稱`）
- Telegram Topic ID（該群組的討論主題 ID）

按「儲存共用設定」後，資料會寫回 EXE 旁的 `config.json`，並保留檔案中其他設定欄位。若尚未建立 `config.json`，工具也可讀取舊版 `shjhs_uploader_config.json`、Windows 使用者設定資料夾中的舊設定，以及 `SUPABASE_URL`、`SUPABASE_KEY`、`SHJHS_TELEGRAM_BOT_TOKEN`、`SHJHS_TELEGRAM_CHAT_ID`、`SHJHS_TELEGRAM_TOPIC_ID` 環境變數。Bot Token 與 Supabase Key 只存在本機設定／環境，不會包進 EXE 或提交到 Git；請勿分享該設定檔。

大檔會由本機串流傳送，但 Telegram Bot API 對檔案大小有服務端限制；若 Telegram 拒絕，工具會顯示該筆錯誤，不會寫入假的 Supabase 索引。

## 本機建置

```bash
go install github.com/akavel/rsrc@latest
rsrc -manifest app.exe.manifest -o rsrc_windows_amd64.syso
go test ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o SHJHS_Evidence_Uploader.exe .
```

實際憑證與本機設定檔都不會包進 EXE。
