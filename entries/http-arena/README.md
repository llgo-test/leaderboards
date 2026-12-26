# Upstream PR Mirror: `http-arena/HttpArena`

- **Target Repository**: `https://github.com/http-arena/HttpArena`
- **Upstream Directory**: `frameworks/llgo-stdlib/`
- **Tier**: T1 (#2)
- **Pinned Compiler Version**: `xgo-dev/llgo` `v0.12.0`
- **Zero-Hack Policy**: Unmodified idiomatic Go `net/http` server implementing `/plaintext` and `/json`.

## Local Verification & Upstream PR Steps

1. Build and run the container locally:
   ```bash
   docker build -t llgo-stdlib entries/http-arena
   docker run --rm -p 8080:8080 llgo-stdlib
   ```
2. Verify HTTP/1.1 contract endpoints:
   ```bash
   curl -i http://127.0.0.1:8080/plaintext
   curl -i http://127.0.0.1:8080/json
   ```
3. Copy `Dockerfile`, `main.go`, and `meta.json` into `frameworks/llgo-stdlib/` in a fork of `http-arena/HttpArena`, run upstream `Http11Probe` validation, and open a PR.
4. Record the PR URL in `registry/boards.json` (`status: "submitted"`) and run `go run ./cmd/lbctl sync-readme`.
