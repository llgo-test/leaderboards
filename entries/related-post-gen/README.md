# Upstream PR Mirror: `zupat/related_post_gen`

- **Target Repository**: `https://github.com/zupat/related_post_gen`
- **Tier**: T1 (#1)
- **Pinned Compiler Version**: `xgo-dev/llgo` `v0.12.0`
- **Zero-Hack Policy**: Reuses upstream `go/` and `go_con/` source code verbatim with zero benchmark-specific changes.

## Upstream Integration Design

Add `go_llgo` and `go_llgo_con` compiler cases to upstream `run.sh`, reusing `go/` and `go_con/` directly:

```bash
run_go_llgo() {
  echo "Running Go (LLGo)" &&
    cd ./go &&
    llgo build -O2 -o related_llgo . &&
    check_output "related_posts_go.json" &&
    run_hyper "Go (LLGo)" ./related_llgo
}

run_go_llgo_con() {
  echo "Running Go Concurrent (LLGo)" &&
    cd ./go_con &&
    llgo build -O2 -o related_llgo_con . &&
    check_output "related_posts_go_con.json" &&
    run_hyper "Go Concurrent (LLGo)" ./related_llgo_con
}
```

## Local Verification Before Opening Upstream PR

1. Clone `https://github.com/zupat/related_post_gen`.
2. Generate reference output with stock `go`:
   ```bash
   ./run.sh go && sha256sum related_posts_go.json > /tmp/ref.sha256
   ```
3. Run the LLGo wrapper from this mirror against the upstream checkout:
   ```bash
   bash entries/related-post-gen/run_llgo.sh /path/to/related_post_gen
   sha256sum -c /tmp/ref.sha256
   ```
4. Open the PR against `zupat/related_post_gen`, then update `registry/boards.json` with `status: "submitted"` and `pr_url` and run `go run ./cmd/lbctl sync-readme`.
