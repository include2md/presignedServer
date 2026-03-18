# Presigned Upload Service (Go + MinIO + MongoDB)

Go backend that issues short-lived presigned PUT URLs for MinIO. Clients upload directly to MinIO, then call `/api/uploads/complete` so backend verifies object existence and persists metadata to MongoDB.

## Stack
- Go API (`:8080`)
- MinIO (`:9000`, console `:9001`)
- MongoDB (`:27017`)
- Docker Compose for local validation

## Environment Variables
- `APP_PORT` (default `8080`)
- `JWT_MODE` (default `fake`)
- `MONGO_URI` (default `mongodb://mongo:27017`)
- `MONGO_DATABASE` (default `presigned_service`)
- `MINIO_ENDPOINT` (required)
- `MINIO_ACCESS_KEY` (required)
- `MINIO_SECRET_KEY` (required)
- `MINIO_USE_SSL` (default `false`)
- `MINIO_BUCKET` (default `uploads`)
- `PRESIGNED_URL_EXPIRE_MINUTES` (default `15`)
- `ALLOWED_CONTENT_TYPES` (default `image/jpeg,image/png,application/pdf`)

## Start
```bash
docker compose up -d --build
```

Check:
```bash
docker compose ps
curl -i http://localhost:8080/healthz
```

## Fake JWT format (dev-only)
`Authorization: Bearer <base64url-json-payload>`

Example payload:
```json
{"sub":"user-123"}
```

Generate token:
```bash
TOKEN=$(printf '%s' '{"sub":"user-123"}' | openssl base64 -A | tr '+/' '-_' | tr -d '=')
```

## API Examples

### 1) Presign URL
```bash
curl -sS http://localhost:8080/api/uploads/presign \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"filename":"avatar.png","contentType":"image/png","size":14}'
```

Response:
```json
{
  "uploadUrl": "http://minio:9000/uploads/uploads/user-123/...",
  "objectKey": "uploads/user-123/...-avatar.png",
  "expiresAt": "2026-03-18T12:00:00Z"
}
```

### 2) Upload directly to MinIO
```bash
echo 'hello-minio' > /tmp/avatar.png

UPLOAD_URL="<paste uploadUrl>"
curl -i -X PUT "$UPLOAD_URL" \
  --resolve minio:9000:127.0.0.1 \
  -H "Content-Type: image/png" \
  --data-binary @/tmp/avatar.png
```

### 3) Complete upload
```bash
OBJECT_KEY="<paste objectKey>"

curl -sS http://localhost:8080/api/uploads/complete \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{\"objectKey\":\"${OBJECT_KEY}\"}"
```

Expected:
```json
{"ok":true}
```

## End-to-End one-shot (requires `jq`)
```bash
echo 'hello-minio' > /tmp/avatar.png
TOKEN=$(printf '%s' '{"sub":"user-123"}' | openssl base64 -A | tr '+/' '-_' | tr -d '=')

RESP=$(curl -sS http://localhost:8080/api/uploads/presign \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"filename":"avatar.png","contentType":"image/png","size":12}')

UPLOAD_URL=$(echo "$RESP" | jq -r '.uploadUrl')
OBJECT_KEY=$(echo "$RESP" | jq -r '.objectKey')

curl -sS -X PUT "$UPLOAD_URL" --resolve minio:9000:127.0.0.1 -H "Content-Type: image/png" --data-binary @/tmp/avatar.png >/dev/null

curl -sS http://localhost:8080/api/uploads/complete \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{\"objectKey\":\"${OBJECT_KEY}\"}"
```

## MongoDB verification
```bash
docker exec -it presigned-service-mongo mongosh --quiet --eval \
'db.getSiblingDB("presigned_service").uploaded_files.find({}, {object_key:1,status:1,user_id:1,size:1,_id:0}).toArray()'
```

## MinIO CORS note
For browser direct-upload, MinIO bucket CORS must allow frontend origin and methods `PUT/GET/POST/HEAD` with required headers. This project applies a permissive local CORS policy during `minio-init` for development.

## TODO for production
- Replace fake JWT parser with real JWT signature validation.
- Restrict CORS origins.
- Add malware scanning / async processing if needed.

## Simple frontend demo (`file://`)
1. Add hosts mapping:
   - macOS/Linux: append `127.0.0.1 minio` to `/etc/hosts`
   - Windows: append `127.0.0.1 minio` to `C:\Windows\System32\drivers\etc\hosts`
2. Start stack:
   ```bash
   docker compose up -d --build
   ```
3. Open this file in browser:
   - `demo/upload_demo.html`
4. Select a file and click `Run All`.

The page logs all responses for `presign -> upload -> complete`.
