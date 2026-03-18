# File Frontend Demo Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a no-build HTML page that simulates presign/upload/complete, with backend CORS support for browser calls from local file origin.

**Architecture:** Add one backend CORS middleware wrapping existing routes and handling OPTIONS preflight for `Authorization` and JSON requests. Add one standalone HTML+JS file for end-to-end simulation against existing API.

**Tech Stack:** Go net/http middleware, vanilla HTML/CSS/JS.

---

### Task 1: Add CORS middleware with tests

**Files:**
- Create: `internal/http/middleware/cors.go`
- Create: `internal/http/middleware/cors_test.go`
- Modify: `internal/http/router/router.go`

**Step 1: Write the failing test**
- test preflight OPTIONS returns 204 and CORS headers
- test normal request includes CORS headers and reaches handler

**Step 2: Run test to verify it fails**
Run: `go test ./internal/http/middleware -v`
Expected: FAIL for missing middleware.

**Step 3: Write minimal implementation**
- Add `AllowCORS` middleware with headers/methods/headers list.
- Wrap router with middleware.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/http/middleware -v`
Expected: PASS.

### Task 2: Add file-based frontend demo page

**Files:**
- Create: `demo/upload_demo.html`

**Step 1: Write failing validation**
- open page manually (no file exists initially).

**Step 2: Implement minimal page**
- file input
- API base field
- payload-to-token helper
- buttons: presign/upload/complete/run all
- log panel

**Step 3: Verify behavior manually against running compose stack**
- Use browser `file://.../demo/upload_demo.html`
- run full flow
Expected: complete returns `{"ok":true}`.

### Task 3: Update docs and run final verification

**Files:**
- Modify: `README.md`

**Step 1: Update docs**
- hosts mapping and how to open demo page.

**Step 2: Run final verification**
Run: `go test ./...`
Run: `docker compose up -d --build`
Expected: tests pass and demo-ready stack running.
