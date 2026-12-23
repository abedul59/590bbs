# 590bbs

以 Nuxt 建置的班級公告與管理網站。

## Deployment

正式環境由 Vercel 部署；合併至 `main` 分支後會自動建立新的 Production Deployment。

cron-job.org 應每小時呼叫 `https://590bbs.vercel.app/api/cron-render`。此 Vercel 端點立即回傳 HTTP 204 空內容，再使用背景任務喚醒 Render，避免免費 Render 冷啟動時的平台回應被 cron-job.org 判定為 `Response data too big`。不要再將 cron-job.org 直接指向 Render `/run`。若正式網域異動，可用 `NUXT_PUBLIC_CRON_BRIDGE_URL` 覆寫。

前台公告的「隱藏」狀態保存在既有 `links` JSON 欄位的內部標記中，因此不需新增資料表欄位。後台仍會顯示隱藏公告並可恢復，首頁與一般相關網址按鈕則會排除該內部標記。

## 公告站內簡報

首頁快速新增與後台公告管理可在發布公告時建立站內簡報。公告主連結開啟 `/slides/<簡報 ID>`；投影片與上傳的小型圖片存進 Supabase `local_presentations` 資料表，公告只保存簡報識別連結，避免首頁下載所有圖片。刪除公告時，網站會清理對應簡報；原本已建立的 Google 簡報仍可透過原公告網址開啟。

新增公告時可選擇「站內簡報」、「Google 簡報」或「不使用簡報」。Google 簡報由使用者在自己的 Google 帳號開新簡報、設定共用權限，再把網址貼到主要網址；網站不呼叫 Google API，因此不需要 OAuth 或 Vercel 設定。刪除公告不會刪除 Google 簡報。

首次啟用請在 Supabase SQL Editor 執行 `supabase/migrations/202612030001_create_local_presentations.sql`。此資料表只允許公開讀取；建立、儲存、刪除由站內 API 驗證管理員密碼後，使用伺服器專用的 Supabase key 執行。在 Vercel Preview 與 Production 設定 `SUPABASE_SECRET_KEY`（Supabase 專案的 Secret Key），重新部署後即可先在 Preview 驗證、再發布正式站；請勿將此 key 放進 `NUXT_PUBLIC_*` 變數或前端程式。

觀看者可播放簡報。編輯者使用網站管理員密碼進入編輯模式，可新增、複製、排序與刪除投影片，加入文字或 PNG／JPEG／WebP 圖片、拖曳位置及調整樣式；點選畫布中的文字框即可直接輸入，文字框左上角的圖示可拖曳移動。文字工具列可切換項目符號或編號清單，按 Enter 會接續清單，空白項目再按 Enter 則結束清單；圖片也可在編輯模式下直接複製貼上，較大的截圖會自動壓縮。修改會自動存回資料庫。單張圖片限制約 1 MB，整份簡報資料限制 2.5 MB，以免超過資料庫及 API 的請求大小限制。

編輯器提供 100 種佈景主題（經典與專業設計各 50 種）和 20 種播放轉場。觀看者與編輯者都能從簡報頁的「匯出」選單下載 PDF 或可編輯的 PPTX。播放轉場僅在本站生效，不會寫入匯出檔。需要 Google 簡報時，可下載 PPTX 並上傳至 Google 雲端硬碟，以 Google 簡報開啟，再另存為原生 Google 簡報；此流程由使用者在自己的 Google 帳號操作，網站不需保管 Google OAuth 憑證。

## SHJHS 輔導紀錄整合

後台的「SHJHS 輔導紀錄」分頁整合自 `abedul59/tlogs-shjhs`，包含文字紀錄、月曆查詢、編輯刪除、SHJHS Telegram 錄音保全，以及完整 JSON 備份匯入／匯出。

`tools/shjhs-evidence-uploader` 提供獨立 Windows Go GUI。它可一次選取多個錄音檔，依檔名日期或檔案時間自動分流至各自的 `evidence_logs.log_date`，並包含 SHA-256 去重、本機直傳 Telegram、逐檔進度及失敗重試。共用的 Supabase／Telegram 設定存放於 EXE 旁的 `config.json` 並於啟動時預讀，不會包入 EXE；使用方式見該目錄的 README。

首次啟用時，請在目標 Supabase SQL Editor 執行：

```text
supabase/migrations/202610210001_create_shjhs_counseling_tables.sql
```

若曾套用較早版本（`message_id` 為唯一值），再執行：

```text
supabase/migrations/202610210002_allow_duplicate_evidence_message_ids.sql
```

若要直接將舊 Supabase 全量搬到目前專案，先使用 `--dry-run` 核對來源筆數，再執行正式轉移：

```bash
SOURCE_SUPABASE_URL=... SOURCE_SUPABASE_KEY=... \
TARGET_SUPABASE_URL=... TARGET_SUPABASE_KEY=... \
npm run migrate:tlogs-shjhs -- --dry-run

SOURCE_SUPABASE_URL=... SOURCE_SUPABASE_KEY=... \
TARGET_SUPABASE_URL=... TARGET_SUPABASE_KEY=... \
npm run migrate:tlogs-shjhs
```

轉移程式會分頁讀取 `counseling_logs` 與 `evidence_logs`，並依原始 `id` upsert；舊錄音流水號會轉為 `legacy:<原始 ID>`，避免和新紀錄衝突，重跑也不會產生重複紀錄。錄音本體保留在原 SHJHS Telegram 群組，轉移的是 Telegram 連結、訊息 ID、檔名與指紋等索引。正式環境可用 `NUXT_PUBLIC_SHJHS_TELEGRAM_API_URL` 覆寫預設 Render API 網址。

## Eco4Cycles 整合與資料遷移

隱藏入口 `/macrowave` 目前可選擇 MacroWave 或 Eco4Cycles。Eco4Cycles 使用隔離的 `eco4cycles_economic_records` 資料表；首次啟用時，請在目標 Supabase SQL Editor 執行：

```text
supabase/migrations/202610230001_create_eco4cycles_records.sql
```

推送到 `main` 後，`Migrate Eco4Cycles history` 工作流程會從原站逐筆匯出歷史紀錄並保存為伺服器快照。新表為空時，第一次開啟 Eco4Cycles 會自動將快照 upsert 進新表；若表尚未建立，畫面仍會由快照提供原有歷史資料，並將完整快照保存到既有 `macrowave_dashboard_data` 資料表，確保資料已進入目標 Supabase。也可手動執行：

```bash
npm run migrate:eco4cycles
```

## 總大六大指標和本益比區間分析

隱藏入口 `/macrowave?view=stock-dashboard` 整合自 `abedul59/stock-dashboard-nuxt`，保留股票清單、JSON 上傳、雲端分析、即時股價、六大指標、EPS 模擬與本益比區間試算。首次啟用專用資料表時，請在目標 Supabase SQL Editor 執行：

```text
supabase/migrations/202610230002_create_stock_dashboard_data.sql
```

推送到 `main` 後，`Migrate stock dashboard history` 工作流程會從原站匯出 `stock_data` 紀錄。若專用表尚未建立，畫面會由部署快照提供資料，新的 JSON 上傳則會保存到既有 `macrowave_dashboard_data`，不會因缺少資料表而遺失。也可手動執行：

```bash
npm run migrate:stock-dashboard
```

Look at the [Nuxt documentation](https://nuxt.com/docs/getting-started/introduction) to learn more.

## Setup

Make sure to install dependencies:

```bash
# npm
npm install

# pnpm
pnpm install

# yarn
yarn install

# bun
bun install
```

## Development Server

Start the development server on `http://localhost:3000`:

```bash
# npm
npm run dev

# pnpm
pnpm dev

# yarn
yarn dev

# bun
bun run dev
```

## Production

Build the application for production:

```bash
# npm
npm run build

# pnpm
pnpm build

# yarn
yarn build

# bun
bun run build
```

Locally preview production build:

```bash
# npm
npm run preview

# pnpm
pnpm preview

# yarn
yarn preview

# bun
bun run preview
```

Check out the [deployment documentation](https://nuxt.com/docs/getting-started/deployment) for more information.
"# 590bbs" 
