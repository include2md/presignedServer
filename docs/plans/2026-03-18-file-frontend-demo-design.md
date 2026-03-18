# File Frontend Demo Design (No Build)

## Goal
Provide a simple local `file://` HTML page to simulate full upload flow: presign -> PUT to MinIO -> complete.

## Approach
1. Add CORS middleware in Go API so browser requests from local file origin can call backend with `Authorization` header.
2. Create one standalone HTML+JS page with:
   - API base URL field
   - JWT payload field (auto-encode to fake token)
   - file picker
   - buttons for presign/upload/complete and run-all
   - result log panel
3. Document host mapping requirement (`127.0.0.1 minio`) and how to open demo.

## Constraints
- No framework/build tool.
- Keep current API contract.
- Keep fake JWT auth flow.
