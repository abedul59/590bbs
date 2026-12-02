# 590bbs

以 Nuxt 建置的班級公告與管理網站。

## Deployment

正式環境由 Vercel 部署；合併至 `main` 分支後會自動建立新的 Production Deployment。

cron-job.org 應每小時呼叫 `https://590bbs.vercel.app/api/cron-render`。此 Vercel 端點立即回傳 HTTP 204 空內容，再使用背景任務喚醒 Render，避免免費 Render 冷啟動時的平台回應被 cron-job.org 判定為 `Response data too big`。不要再將 cron-job.org 直接指向 Render `/run`。若正式網域異動，可用 `NUXT_PUBLIC_CRON_BRIDGE_URL` 覆寫。

前台公告的「隱藏」狀態保存在既有 `links` JSON 欄位的內部標記中，因此不需新增資料表欄位。後台仍會顯示隱藏公告並可恢復，首頁與一般相關網址按鈕則會排除該內部標記。

## 公告自動建立 Google 簡報

首頁快速新增與後台公告管理都可以在發布公告時，自動建立空白 Google 簡報。建立完成後，系統會將權限設為「知道連結的任何人可編輯」，並把簡報編輯網址存成公告的主要網址。

先在 Google Cloud 專案啟用 **Google Slides API** 與 **Google Drive API**，建立 OAuth 2.0 用戶端，並以同一個 Google 帳號取得包含下列 scope 的長期 refresh token：

```text
https://www.googleapis.com/auth/presentations
https://www.googleapis.com/auth/drive.file
```

接著在 Vercel Production、Preview 與 Development 環境設定以下三個 server-only 變數後重新部署：

```text
GOOGLE_CLIENT_ID
GOOGLE_CLIENT_SECRET
GOOGLE_REFRESH_TOKEN
```

refresh token 所屬帳號會成為簡報擁有者。若使用 Google Workspace，管理員必須允許透過連結對外提供編輯權限；否則 Google Drive 會拒絕建立 `anyone / writer` 權限，系統也不會發布該公告。

若建立時出現 Google OAuth `invalid_grant`，請使用原本的 OAuth 用戶端重新授權，取得包含上述兩個 scope 的 refresh token，更新 Vercel Production 的 `GOOGLE_REFRESH_TOKEN`，再重新部署。若 OAuth 同意畫面仍處於 **Testing**，Google 可能在七天後讓 refresh token 失效；供長期使用的外部應用應將同意畫面設為 **In production**。若錯誤是 `invalid_client`，請先核對 Vercel 中的 client ID 與 client secret 是否來自同一個 Google OAuth 用戶端。請勿將任何憑證貼進公開日誌或 GitHub。

## SHJHS 輔導紀錄整合

後台的「SHJHS 輔導紀錄」分頁整合自 `abedul59/tlogs-shjhs`，包含文字紀錄、月曆查詢、編輯刪除、SHJHS Telegram 錄音保全，以及完整 JSON 備份匯入／匯出。

`tools/shjhs-evidence-uploader` 提供獨立 Windows Go GUI。它可一次選取多個錄音檔，依檔名日期或檔案時間自動分流至各自的 `evidence_logs.log_date`，並包含 SHA-256 去重、串流上傳、逐檔進度及失敗重試。實際 Supabase 憑證與 Telegram session 不會包入 EXE；使用方式見該目錄的 README。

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
