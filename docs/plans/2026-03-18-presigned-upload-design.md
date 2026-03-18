# Presigned Upload Service Design (Go + MinIO + MongoDB)

**Date:** 2026-03-18

## Goal
Build a Go service where frontend obtains a presigned PUT URL from backend and uploads files directly to MinIO, then notifies backend to verify object existence and persist upload metadata in MongoDB. All dependencies run via Docker Compose for local feasibility validation.

## Scope
- Backend endpoints:
  - `POST /api/uploads/presign`
  - `POST /api/uploads/complete`
- Docker Compose services:
  - `app` (Go API)
  - `minio`
  - `minio-init` (bucket/CORS bootstrap)
  - `mongo`
- Auth mode for this phase:
  - Fake JWT payload parser (no signature verification), user id from `sub`
- Persistence:
  - MongoDB `uploaded_files` collection

## Non-Goals (This Iteration)
- Production-grade JWT verification
- Full RBAC/tenant model
- Virus scanning / async media processing

## Architecture
- HTTP layer validates request, extracts user ID from middleware, and returns consistent JSON errors.
- Upload service encapsulates filename sanitization, object key generation, content-type whitelist, presigned URL creation, and object verification.
- Repository layer abstracts MongoDB persistence for upload records.
- MinIO storage adapter wraps SDK calls (`PresignedPutObject`, `StatObject`).

## Data Flow
1. Client calls `POST /api/uploads/presign` with `filename`, `contentType`, `size`.
2. Service validates input and content type.
3. Backend generates object key: `uploads/{userID}/{uuid}-{safeFilename}`.
4. Backend returns presigned PUT URL + object key + expiry.
5. Client uploads file directly to MinIO via PUT.
6. Client calls `POST /api/uploads/complete` with `objectKey`.
7. Backend validates ownership (`uploads/{userID}/` prefix).
8. Backend checks object exists and size > 0 via `StatObject`.
9. Backend persists upload record with status `uploaded`.

## Security Decisions
- Client cannot provide object key at presign time.
- Presigned URL is short-lived (`PRESIGNED_URL_EXPIRE_MINUTES`, default 15).
- Content types are allow-listed.
- Filename is sanitized (`filepath.Base`, spaces to `_`, drop dangerous chars).
- `/complete` enforces key ownership by user prefix.
- Internal errors are hidden behind generic API errors.

## API Contract
### POST /api/uploads/presign
Request:
```json
{
  "filename": "avatar.png",
  "contentType": "image/png",
  "size": 123456
}
```
Response:
```json
{
  "uploadUrl": "http://minio:9000/uploads/...",
  "objectKey": "uploads/user-123/<uuid>-avatar.png",
  "expiresAt": "2026-03-18T12:00:00Z"
}
```

### POST /api/uploads/complete
Request:
```json
{
  "objectKey": "uploads/user-123/<uuid>-avatar.png"
}
```
Response:
```json
{
  "ok": true
}
```

## Persistence Model
Collection: `uploaded_files`
- `_id`
- `user_id` (indexed)
- `bucket`
- `object_key` (unique index)
- `original_filename`
- `content_type`
- `size`
- `status` (`pending|uploaded|failed`)
- `created_at`
- `updated_at`

## Project Layout
- `cmd/server/main.go`
- `internal/config`
- `internal/http/router`
- `internal/http/handlers`
- `internal/http/middleware`
- `internal/service/upload`
- `internal/storage/minio`
- `internal/repository/mongo`
- `internal/model`
- `internal/apperror`
- `docker-compose.yml`
- `README.md`

## Test Strategy
Unit tests:
- filename sanitize
- object key generation
- content type allow-list
- ownership check in complete flow

Integration smoke test:
- start compose stack
- presign -> upload -> complete
- assert Mongo record exists with status `uploaded`

## Docker Compose Validation Target
Single command startup to validate feasibility:
- `docker compose up -d --build`

Manual verification path:
- call presign endpoint with fake JWT payload `sub`
- PUT file to returned URL
- call complete endpoint
- query Mongo for persisted record
