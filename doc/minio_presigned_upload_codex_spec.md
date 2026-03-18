# Go + MinIO Presigned URL 上傳服務規格（給 Codex）

## 目標

請用 Go 實作一個檔案上傳服務，前端不直接持有 MinIO 的 access key / secret key，而是先向後端取得 Presigned URL，再由前端直接將檔案上傳到 MinIO。

此服務的設計重點：

1. 後端產生 Presigned PUT URL。
2. 前端使用該 URL 直接上傳檔案到 MinIO。
3. 後端負責決定 object key，前端不能自行指定 object key。
4. 前端上傳完成後通知後端，由後端驗證 object 是否存在，再寫入資料庫。
5. 請以容易維護、容易擴充的方式實作。

---

## 架構需求

### 上傳流程

1. 前端呼叫 `POST /api/uploads/presign`
2. 後端驗證輸入參數與使用者身份
3. 後端產生 object key
4. 後端用 MinIO SDK 產生 Presigned PUT URL
5. 前端直接 `PUT` 檔案到 MinIO
6. 前端呼叫 `POST /api/uploads/complete`
7. 後端用 `StatObject` 驗證檔案存在
8. 後端將檔案資訊寫入資料庫

---

## object key 規則

object key 由後端決定，格式如下：

```text
uploads/{userID}/{uuid}-{safeFilename}
```

範例：

```text
uploads/123/550e8400-e29b-41d4-a716-446655440000-avatar.png
```

### 規則要求

- 不信任前端傳入的路徑
- 檔名需先 sanitize
- 至少移除路徑穿越風險（例如 `../`）
- 建議保留原始副檔名
- object key 必須足夠唯一，避免覆蓋

---

## API 規格

### 1. `POST /api/uploads/presign`

#### Request Body

```json
{
  "filename": "avatar.png",
  "contentType": "image/png",
  "size": 123456
}
```

#### 行為

- 從登入資訊 / JWT / session 取得 `userID`
- 驗證：
  - `filename` 不可為空
  - `size` 必須大於 0
  - `contentType` 必須在允許清單中
- 後端產生 object key
- 產生 15 分鐘有效的 Presigned PUT URL
- 回傳 `uploadUrl`、`objectKey`、`expiresAt`

#### Response Body

```json
{
  "uploadUrl": "https://minio.example.com/my-bucket/uploads/123/uuid-avatar.png?...",
  "objectKey": "uploads/123/uuid-avatar.png",
  "expiresAt": "2026-03-18T12:00:00Z"
}
```

---

### 2. `POST /api/uploads/complete`

#### Request Body

```json
{
  "objectKey": "uploads/123/uuid-avatar.png"
}
```

#### 行為

- 從登入資訊 / JWT / session 取得 `userID`
- 驗證 `objectKey` 是否屬於該使用者
- 用 MinIO `StatObject` 檢查檔案是否存在
- 檢查 object size > 0
- 將檔案資訊寫入資料庫
- 回傳成功結果

#### Response Body

```json
{
  "ok": true
}
```

---

## 安全需求

### 1. 不允許前端指定 object key

前端只能提供：

- filename
- contentType
- size

object key 必須由後端產生。

### 2. Presigned URL 要短效

- 預設有效時間：15 分鐘
- 可設為設定檔
- 不要使用過長時間

### 3. content type 白名單

先支援以下類型：

- `image/jpeg`
- `image/png`
- `application/pdf`

請用可擴充方式定義白名單。

### 4. 檔名清理

需要實作 `sanitizeFilename`：

- 去除目錄資訊
- 將空白替換為 `_`
- 避免特殊路徑問題

### 5. 驗證 objectKey 所屬權

`/complete` 時不可只相信前端傳入的 `objectKey`。

至少驗證：

- `objectKey` 是否以 `uploads/{userID}/` 開頭

### 6. CORS 注意事項

此專案不一定要直接在程式中管理 MinIO CORS，但請在 README 或註解中清楚說明：

若前端是瀏覽器直傳 MinIO，Bucket 需要允許前端網域的 CORS，至少支援：

- `PUT`
- `GET`
- `POST`
- `HEAD`

並允許必要的 headers。

---

## 資料庫需求

請設計一個 `uploaded_files` table（若專案沒有真正 DB，可先留 interface 與 mock repository）。

### 建議欄位

- `id`
- `user_id`
- `bucket`
- `object_key`
- `original_filename`
- `content_type`
- `size`
- `status`
- `created_at`

### status

至少支援：

- `pending`
- `uploaded`
- `failed`

實作上可以先在 `/complete` 成功時直接寫成 `uploaded`。

---

## 專案結構建議

請盡量採用乾淨、可維護的分層結構，例如：

```text
/cmd/server/main.go
/internal/config
/internal/http/handlers
/internal/http/router
/internal/service/upload
/internal/storage/minio
/internal/repository
/internal/model
```

或任何等價、清楚的結構。

---

## 實作需求

### 必做

1. 初始化 MinIO client
2. 提供產生 Presigned PUT URL 的 service
3. 提供驗證 object 存在的 service
4. 提供 HTTP handler：
   - `POST /api/uploads/presign`
   - `POST /api/uploads/complete`
5. 提供 request / response struct
6. 提供錯誤處理
7. 提供基本設定檔支援（env 或 config）

### 設定項目

至少支援以下設定：

- `MINIO_ENDPOINT`
- `MINIO_ACCESS_KEY`
- `MINIO_SECRET_KEY`
- `MINIO_USE_SSL`
- `MINIO_BUCKET`
- `PRESIGNED_URL_EXPIRE_MINUTES`

---

## MinIO SDK

請使用官方 Go SDK：

- `github.com/minio/minio-go/v7`
- `github.com/minio/minio-go/v7/pkg/credentials`

---

## Handler 行為細節

### `/api/uploads/presign`

- 解析 JSON body
- 驗證欄位
- 取得 user ID（若沒有完整 auth，可先用 middleware mock，或先用固定值並標記 TODO）
- 呼叫 upload service 產生 presigned URL
- 回傳 JSON

### `/api/uploads/complete`

- 解析 JSON body
- 驗證 object key 格式與 user 所屬權
- 呼叫 upload service 驗證 object 存在
- 寫入 repository
- 回傳 JSON

---

## 前端串接假設

前端流程如下：

```js
const presign = await fetch('/api/uploads/presign', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    filename: file.name,
    contentType: file.type,
    size: file.size,
  }),
});

const { uploadUrl, objectKey } = await presign.json();

await fetch(uploadUrl, {
  method: 'PUT',
  headers: {
    'Content-Type': file.type,
  },
  body: file,
});

await fetch('/api/uploads/complete', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ objectKey }),
});
```

後端設計需能配合這種使用方式。

---

## 建議實作細節

### `sanitizeFilename`

至少做到：

- `filepath.Base(filename)`
- 將空白轉為 `_`
- 可視情況移除危險字元

### `CreatePresignedPutURL`

需負責：

- 驗證輸入
- 檢查 content type 是否允許
- 產生 object key
- 呼叫 `PresignedPutObject`
- 回傳 response DTO

### `VerifyUploadedObject`

需負責：

- 呼叫 `StatObject`
- 驗證 object 存在
- 驗證 size > 0

---

## 錯誤處理要求

請回傳一致的 JSON 錯誤格式，例如：

```json
{
  "error": "content type not allowed"
}
```

請不要直接把 internal error 細節全暴露給前端。

---

## README 需求

請一併產出 README，內容至少包含：

1. 專案說明
2. 環境變數設定
3. 啟動方式
4. API 範例
5. 前端上傳流程說明
6. MinIO CORS 注意事項

---

## 測試需求

若可行，請至少補：

- `sanitizeFilename` 的 unit test
- object key 產生規則測試
- content type 驗證測試
- `/complete` 的 objectKey ownership 驗證測試

---

## 實作風格要求

- 優先可讀性與維護性
- 避免過度抽象
- 介面切分合理即可
- 加上必要註解，但不要太冗長
- 對 auth / DB 未完整實作之處，清楚標記 TODO

---

## 額外加分項（可選）

若時間允許，可額外提供：

1. `GET /api/uploads/download-url`：依 object key 產生 presigned GET URL
2. mock repository / in-memory repository
3. Docker Compose 範例（含 MinIO）
4. bucket existence check 或初始化邏輯

---

## 最終期望

請直接產出一個可執行的 Go 專案骨架，至少包含：

- server 啟動入口
- router
- handlers
- upload service
- minio client 初始化
- config
- repository interface
- README

若有部分內容先以 mock 方式替代，也請保留清楚的結構與 TODO。
