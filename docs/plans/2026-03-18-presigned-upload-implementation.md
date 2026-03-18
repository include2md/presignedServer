# Presigned Upload Service (Go + MinIO + MongoDB) Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build and verify a Docker Compose-based Go service that issues presigned PUT URLs to MinIO and persists verified upload metadata to MongoDB.

**Architecture:** Build a layered Go service (HTTP handlers -> upload service -> MinIO/Mongo adapters). Use fake JWT middleware (decode-only payload `sub`) for local validation. Keep interfaces small, add unit tests for core security and key-generation logic, and provide compose-driven integration smoke flow.

**Tech Stack:** Go 1.22+, net/http, MinIO Go SDK v7, MongoDB Go driver, Docker Compose.

---

### Task 1: Initialize project skeleton and module

**Files:**
- Create: `go.mod`
- Create: `cmd/server/main.go`
- Create: `internal/config/config.go`
- Create: `internal/http/router/router.go`

**Step 1: Write the failing test**
- Not applicable for bootstrap; create compile target first.

**Step 2: Verify baseline fails before implementation**
Run: `go test ./...`
Expected: FAIL due to missing packages/files.

**Step 3: Write minimal implementation**
- Initialize module and basic server startup wiring.

**Step 4: Run test to verify baseline compiles**
Run: `go test ./...`
Expected: PASS (or no test files, successful compile).

**Step 5: Commit**
```bash
git add go.mod cmd/server/main.go internal/config/config.go internal/http/router/router.go
git commit -m "chore: bootstrap go service skeleton"
```

### Task 2: Add domain model and repository interface

**Files:**
- Create: `internal/model/uploaded_file.go`
- Create: `internal/repository/repository.go`

**Step 1: Write the failing test**
- Add compilation usage from service placeholder that imports repository/model.

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL with undefined types.

**Step 3: Write minimal implementation**
- Define `UploadedFile`, statuses, and repository interface methods.

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/model/uploaded_file.go internal/repository/repository.go
git commit -m "feat: define upload domain model and repository interface"
```

### Task 3: Implement Mongo repository

**Files:**
- Create: `internal/repository/mongo/repository.go`

**Step 1: Write the failing test**
- Add unit test with interface compliance stub if practical; otherwise compile-level wiring test.

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL until repository methods implemented.

**Step 3: Write minimal implementation**
- Implement `UpsertUploadedFile`, `FindByObjectKey`, and index creation (`object_key` unique, `user_id` index).

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/repository/mongo/repository.go
git commit -m "feat: add mongodb upload repository"
```

### Task 4: Implement MinIO storage adapter

**Files:**
- Create: `internal/storage/minio/client.go`

**Step 1: Write the failing test**
- Compile-time usage in service tests for presign/stat methods.

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL with missing storage abstraction.

**Step 3: Write minimal implementation**
- Initialize minio client with config.
- Implement `CreatePresignedPutURL` and `StatObject` wrappers.

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/storage/minio/client.go
git commit -m "feat: add minio storage adapter"
```

### Task 5: Implement upload service core logic with TDD

**Files:**
- Create: `internal/service/upload/service.go`
- Create: `internal/service/upload/service_test.go`

**Step 1: Write the failing test**
- `TestSanitizeFilename`
- `TestGenerateObjectKey`
- `TestValidateContentType`
- `TestValidateOwnership`

**Step 2: Run test to verify it fails**
Run: `go test ./internal/service/upload -v`
Expected: FAIL for unimplemented functions.

**Step 3: Write minimal implementation**
- filename sanitization
- allow-list validation
- object key generation
- presign/complete use-cases with ownership check

**Step 4: Run test to verify it passes**
Run: `go test ./internal/service/upload -v`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/service/upload/service.go internal/service/upload/service_test.go
git commit -m "feat: implement upload service validations and key generation"
```

### Task 6: Implement fake JWT middleware

**Files:**
- Create: `internal/http/middleware/fake_jwt.go`
- Create: `internal/http/middleware/fake_jwt_test.go`

**Step 1: Write the failing test**
- valid bearer payload returns context userID
- missing/invalid token returns 401
- missing `sub` returns 401

**Step 2: Run test to verify it fails**
Run: `go test ./internal/http/middleware -v`
Expected: FAIL.

**Step 3: Write minimal implementation**
- parse `Bearer <token>`
- decode base64url JSON payload
- extract `sub` and inject into request context

**Step 4: Run test to verify it passes**
Run: `go test ./internal/http/middleware -v`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/http/middleware/fake_jwt.go internal/http/middleware/fake_jwt_test.go
git commit -m "feat: add fake jwt middleware for local auth"
```

### Task 7: Implement HTTP handlers and error envelope

**Files:**
- Create: `internal/apperror/http_error.go`
- Create: `internal/http/handlers/upload_handler.go`
- Modify: `internal/http/router/router.go`
- Create: `internal/http/handlers/upload_handler_test.go`

**Step 1: Write the failing test**
- presign invalid input returns 400 + error JSON
- complete invalid ownership returns 403/400
- success path returns expected JSON fields

**Step 2: Run test to verify it fails**
Run: `go test ./internal/http/handlers -v`
Expected: FAIL.

**Step 3: Write minimal implementation**
- request parsing/validation
- call service methods
- unified error response shape

**Step 4: Run test to verify it passes**
Run: `go test ./internal/http/handlers -v`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/apperror/http_error.go internal/http/handlers/upload_handler.go internal/http/router/router.go internal/http/handlers/upload_handler_test.go
git commit -m "feat: add upload http handlers and error responses"
```

### Task 8: Wire main app with Mongo and MinIO clients

**Files:**
- Modify: `cmd/server/main.go`
- Modify: `internal/config/config.go`

**Step 1: Write the failing test**
- compile wiring check through `go test ./...`

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL due to missing config fields/wiring.

**Step 3: Write minimal implementation**
- load env config
- construct mongo client/repo
- construct minio adapter
- construct upload service/handlers/router

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**
```bash
git add cmd/server/main.go internal/config/config.go
git commit -m "feat: wire application dependencies"
```

### Task 9: Add Docker Compose stack and app Dockerfile

**Files:**
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `scripts/minio-init.sh`

**Step 1: Write the failing test**
- smoke run command expected to fail before files exist.

**Step 2: Run test to verify it fails**
Run: `docker compose config`
Expected: FAIL before compose files are created.

**Step 3: Write minimal implementation**
- compose services: app/mongo/minio/minio-init
- healthchecks and startup order
- bucket and CORS init script

**Step 4: Run test to verify it passes**
Run: `docker compose config`
Expected: PASS.

**Step 5: Commit**
```bash
git add Dockerfile docker-compose.yml scripts/minio-init.sh
git commit -m "feat: add docker compose stack for local validation"
```

### Task 10: Write README and run full verification

**Files:**
- Create: `README.md`

**Step 1: Write the failing test**
- Not applicable for docs task.

**Step 2: Run verification before docs finalization**
Run: `go test ./...`
Expected: PASS.

**Step 3: Write minimal implementation**
- setup instructions
- env vars
- API examples
- fake JWT usage
- compose validation flow
- MinIO CORS notes

**Step 4: Run full stack verification**
Run: `docker compose up -d --build && docker compose ps`
Expected: app/minio/mongo healthy, minio-init completed.

Run: integration manual script (curl presign -> put -> complete)
Expected: all steps success and Mongo has `uploaded` record.

**Step 5: Commit**
```bash
git add README.md
git commit -m "docs: add usage guide and end-to-end validation steps"
```

### Task 11: Final verification gate

**Files:**
- Modify: (none unless fixes required)

**Step 1: Run complete test suite**
Run: `go test ./... -v`
Expected: PASS.

**Step 2: Run compose smoke verification**
Run: `docker compose down -v && docker compose up -d --build && docker compose ps`
Expected: clean startup with expected services.

**Step 3: Run e2e API flow once more**
Run: documented curl flow in README
Expected: presign/upload/complete all successful.

**Step 4: Collect evidence**
- Capture key command outputs in final summary.

**Step 5: Commit**
```bash
git add -A
git commit -m "chore: finalize presigned upload service with compose validation"
```
