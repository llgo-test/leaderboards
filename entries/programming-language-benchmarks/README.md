# Upstream PR Mirror: `hanabi1224/Programming-Language-Benchmarks`

- **Target Repository**: `https://github.com/hanabi1224/Programming-Language-Benchmarks`
- **Upstream File**: `bench/bench_go_llgo.yaml`
- **Tier**: T2 (#5)
- **Pinned Compiler Version**: `xgo-dev/llgo` `v0.12.0`
- **Zero-Hack Policy**: Reuses all 16 upstream Go problem implementations verbatim with zero source code duplication.

## Upstream PR Steps

1. Confirm the pinned container image (`ghcr.io/xgo-dev/llgo:v0.12.0`) is publicly pullable and passes `llgo build -O2` across the listed Go sources.
2. Copy `bench_go_llgo.yaml` into `bench/bench_go_llgo.yaml` in a fork of `hanabi1224/Programming-Language-Benchmarks`.
3. Run upstream's benchmark validation script against `bench/bench_go_llgo.yaml`.
4. Submit the PR, update `registry/boards.json` (`status: "submitted"`, `pr_url`), and run `go run ./cmd/lbctl sync-readme`.
