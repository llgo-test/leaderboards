# LLGo Leaderboards & Multi-Compiler Benchmark Arena

Unified public leaderboard operations hub and reproducible 7-dimension multi-compiler benchmark + hardware ISA audit suite for **[LLGo (`xgo-dev/llgo`)](https://github.com/xgo-dev/llgo)**, comparing Go compilers (`llgo`, `go`, `marmot`, `tinygo`, `gccgo`) alongside systems and verified languages (`C`, `C++`, `Rust`, `Zig`, `Blood`, `Taut`, plus extensible slots in [`registry/compilers.json`](registry/compilers.json)).

> **Latest Multi-Compiler Visual Scorecard**: [`results/SCORECARD.md`](results/SCORECARD.md) (Mermaid `xychart-beta` + embedded dark/light SVG charts + `<details>` sub-tables) and live interactive HTML5 dashboard at **[`llgo-test.github.io/leaderboards`](https://llgo-test.github.io/leaderboards/)** ([`docs/index.html`](docs/index.html)).

## Principles

- **Single-Source Registries**: External leaderboard status (`registry/boards.json`), two-level progress checklist (`registry/roadmap.json`), and machine-checked hardware ISA rules (`registry/isa-rules.json`) are structured JSON. `README.md` tables and checklists are deterministically synchronized via `go run ./cmd/lbctl sync-readme` and verified in CI with `--check`.
- **100% Pure-Go Dogfooded Tooling**: Zero Python files. All tooling (`cmd/lbctl`, `cmd/benchrun`, `cmd/isa-audit`) uses only the Go standard library and compiles cleanly with both `go` and `llgo`.
- **Zero-Hack Benchmark Policy**: Idiomatic implementations only, strict IEEE-754 floating-point defaults (`-fno-fast-math`), anti-DCE sinks, and mandatory deterministic stdout checksum parity across every compiler before recording timings.
- **Machine-Checked Hardware ISA Audit**: `cmd/isa-audit` disassembles target kernel symbols with `llvm-objdump` / `objdump` to verify real SIMD/NEON/AVX2, FMA, POPCNT/CNT, CRC32C, SHA-256, and AES hardware instruction emission (`PASS` / `FALLBACK` / `MISSING`).

## Quick Start

```bash
# Validate all registries, entry mirrors, and public/private firewall rules
go run ./cmd/lbctl validate

# Synchronize or check generated README sections
go run ./cmd/lbctl sync-readme --check

# Run the multi-compiler benchmark arena and emit rich comparison artifacts
go run ./cmd/benchrun --llgo-bin=/path/to/llgo --allow-partial --measure-warm-build \
  --keep-bins=.bench-bins --json-out=results/latest.json \
  --scorecard-out=results/SCORECARD.md --charts-dir=results/charts --html-out=docs/index.html

# Run hardware ISA disassembly audit on compiled benchmark binaries and re-render with ISA section
go run ./cmd/isa-audit --bin-dir=.bench-bins --json-out=results/isa-audit.json
go run ./cmd/benchrun --render-from=results/latest.json --isa-audit=results/isa-audit.json \
  --scorecard-out=results/SCORECARD.md --charts-dir=results/charts --html-out=docs/index.html

# Check live PR CI status, unresolved review threads, and Tracking Issue drift (supports --watch=10m)
go run ./cmd/lbctl pr-status --repo=xgo-dev/llgo --base=dev --issue=3465
```

## Tracked Public Leaderboards & Reference Suites

<!-- BEGIN:BOARDS -->

### External Public Leaderboards

| Tier | Board | Upstream | Category | Status | Pin | Mirror / PR |
|---|---|---|---|---|---|---|
| T1 | **Related Post Gen** | [`zupat/related_post_gen`](https://github.com/zupat/related_post_gen) | `compute-json` | `ready` | `llgo@v0.12.0` | [`entries/related-post-gen`](entries/related-post-gen) |
| T1 | **HttpArena** | [`http-arena/HttpArena`](https://github.com/http-arena/HttpArena) | `http-server` | `ready` | `llgo@v0.12.0` | [`entries/http-arena`](entries/http-arena) |
| T1 | **Web Frameworks Benchmark** | [`the-benchmarker/web-frameworks`](https://github.com/the-benchmarker/web-frameworks) | `http-server` | `planned` | `llgo@v0.12.0` | - |
| T2 | **Kostya Benchmarks** | [`kostya/benchmarks`](https://github.com/kostya/benchmarks) | `compute-memory` | `planned` | `llgo@v0.12.0` | - |
| T2 | **Programming Language Benchmarks** | [`hanabi1224/Programming-Language-Benchmarks`](https://github.com/hanabi1224/Programming-Language-Benchmarks) | `compute-multi` | `ready` | `llgo@v0.12.0` | [`entries/programming-language-benchmarks`](entries/programming-language-benchmarks) |
| T2 | **Languages Benchmark** | [`bddicken/languages`](https://github.com/bddicken/languages) | `compute-micro` | `planned` | `llgo@v0.12.0` | - |

### Self-Hosted Reference Suites

| Suite | Upstream | Category | Status | Notes |
|---|---|---|---|---|
| **Go Official Benchmarks (sweet)** | [`golang/benchmarks`](https://github.com/golang/benchmarks) | `stdlib-applications` | `planned` | Self-hosted reference suite extending llgo-test/benchmarks rather than an external PR board. |

### Archived & Excluded Boards

| Board | Upstream | Excluded Since | Reason |
|---|---|---|---|
| TechEmpower FrameworkBenchmarks | [`TechEmpower/FrameworkBenchmarks`](https://github.com/TechEmpower/FrameworkBenchmarks) | `2026-03-24` | Upstream repository archived on 2026-03-24; replaced by HttpArena and the-benchmarker/web-frameworks plus self-hosted arena/concurrency/http_server. |
| One Billion Row Challenge (1BRC) | [`gunnarmorling/1brc`](https://github.com/gunnarmorling/1brc) | `2024-08-20` | Official challenge closed and restricted to Java implementations. |
| Regex Benchmark | [`mariomka/regex-benchmark`](https://github.com/mariomka/regex-benchmark) | `2024-04-12` | Upstream repository archived on 2024-04-12. |
| Debian Benchmarks Game | [`salsa.debian.org/benchmarksgame-team/benchmarksgame`](https://salsa.debian.org/benchmarksgame-team/benchmarksgame) | `2026-01-01` | Restrictive curation policy that dropped alternative Go compilers (gccgo); classic kernels (nbody, spectralnorm, binarytrees) are mirrored in arena/compute/ instead. |

<!-- END:BOARDS -->

## Roadmap & Progress Checklist

<!-- BEGIN:ROADMAP -->

Progress: **19 / 31** items completed (generated from `registry/roadmap.json`; run `go run ./cmd/lbctl sync-readme` after updates).

- [x] **1. Repository Foundation, Registry & Pure-Go Ops Tooling** (`4/4`)
  - [x] Single-source registry/boards.json, registry/compilers.json, registry/roadmap.json, and registry/isa-rules.json with Zero-Hack policy -- _Schema v1 with T1/T2 external boards, 16-competitor extensible compiler registry, REF suites, and arm64/amd64 ISA rules._
  - [x] Pure-Go cmd/lbctl (validate, sync-readme --check, monitor, pr-status --watch) with firewall scanner and unit tests -- _Zero Python files; compiles with both go and llgo; includes live PR CI & Tracking Issue drift dashboard._
  - [x] Pure-Go cmd/benchrun (extensible multi-compiler, Wasm32, SVG/Mermaid SCORECARD & HTML5 dashboard) and cmd/isa-audit -- _Registry-driven across go, llgo, llgo-o3, marmot, tinygo, clang, clang++, rustc, zig, blood, taut with exact checksum parity._
  - [x] GitHub Actions ci.yml (test, validate, sync-readme --check, build) and daily monitor.yml -- _Automated PR gate and daily upstream archival/PR/release-drift monitoring._
- [ ] **2. External Public Leaderboard Submissions (entries/)** (`0/7`)
  - [ ] T1 #1 zupat/related_post_gen: prepare entries/related-post-gen mirror and submit upstream PR -- _Mirror ready in entries/related-post-gen/; pending upstream PR submission._
  - [ ] T1 #2 http-arena/HttpArena: prepare Dockerized llgo-stdlib mirror and submit upstream PR -- _Mirror ready in entries/http-arena/; pending Http11Probe run and upstream PR._
  - [ ] T1 #3 the-benchmarker/web-frameworks: prepare llgo/nethttp mirror and submit upstream PR -- _Queued after T1 #1 and T1 #2._
  - [ ] T2 #4 kostya/benchmarks: add *_go_llgo Makefile targets across all 5 suites -- _Queued; reuses upstream go/ sources._
  - [ ] T2 #5 hanabi1224/Programming-Language-Benchmarks: prepare bench_go_llgo.yaml and submit upstream PR -- _Mirror ready in entries/programming-language-benchmarks/; pending official container image tag._
  - [ ] T2 #6 bddicken/languages: add llgo target for loops, fibonacci, levenshtein -- _Queued; tracks upstream merge cadence._
  - [ ] REF golang/benchmarks (sweet): automate llgo vs go benchstat scorecard -- _Self-hosted application-level comparison._
- [ ] **3. Arena Dimension 1: General Compute & Memory (arena/compute/)** (`5/6`)
  - [x] nbody (Go + LLGo + Marmot + C + C++ + Rust + Zig + Blood + Taut): FP64 solar system orbital simulation -- _Strict IEEE-754 checksum parity verified across Go compilers and 6 peer native languages._
  - [x] spectralnorm (Go + LLGo + Marmot + C + C++ + Rust + Zig + Blood + Taut): dense matrix-vector eigenvalue iteration -- _Exercises nested FP64 loops, math.Sqrt, and bounds-check elimination across all peer compilers._
  - [x] binarytrees (Go + LLGo + Marmot + C + C++ + Rust + Zig): balanced binary tree allocation and GC stress -- _Tracks wall time and peak RSS across GC vs ownership/manual allocators._
  - [x] json_gzip (Go + LLGo + Marmot): stdlib encoding/json + compress/gzip round-trip -- _Measures real-world serialization, compression, and slice throughput._
  - [x] sieve_sort_map (Go + LLGo + Marmot + C + C++ + Rust + Zig + Blood + Taut): prime sieve, stdlib sort, native hash map -- _Mirrors taut-arena#1 / kovalang / blood-benchmarks core algorithms with exact checksum parity._
  - [ ] Extended compute kernels: fannkuch-redux, mandelbrot, regex-redux, zero-copy JSON (Go + C + Rust + Zig + Blood + Taut) -- _Planned expansion after initial multi-language scorecard publication._
- [ ] **4. Arena Dimension 2: Callable Dispatch Overhead (arena/dispatch/)** (`1/2`)
  - [x] call_dispatch (Go + LLGo + Marmot + C + C++ + Rust + Zig): direct, func_ptr, closures, mono/mega interfaces/traits, reflect -- _Isolates per-call ns/op with anti-DCE sinks and exact step checksums across 7 compilers._
  - [ ] Extended dispatch: bimorphic interface WPD check and reflect.MakeFunc trampoline benchmark -- _Planned expansion for devirtualization and dynamic thunk profiling._
- [ ] **5. Arena Dimension 3: C Interop Cost (arena/cffi/)** (`1/2`)
  - [x] cffi_overhead (Go cgo + LLGo C.* + Marmot + C + C++ + Rust + Zig): noop, 6-scalar, struct/slice ptr, C->Go callback reentry -- _Compares Go cgo trampoline cost directly against LLGo native C ABI, C/C++, Rust extern C, and Zig._
  - [ ] Extended C interop: batch-size crossover sweep (1..4096) and joint C+Go ThinLTO inlining -- _Planned expansion quantifying FFI amortization curves._
- [x] **6. Arena Dimension 4: Concurrency & Network (arena/concurrency/)** (`3/3`)
  - [x] chan_pingpong (Go + LLGo + Marmot + C++ + Rust + Zig): unbuffered/buffered channel ping-pong, goroutine/thread fan-out, mutex/atomic contention -- _Contrasts Go/LLGo M:N goroutines & channels directly against OS threads in C++, Rust, and Zig._
  - [x] http_server (Go + LLGo + C++ + Rust): loopback HTTP/1.1 plaintext + JSON server with built-in Keep-Alive loadgen (QPS, p50, p99) -- _Zero external dependencies; compares net/http against stdlib POSIX/TCP C++ & Rust servers._
  - [x] sharded_kv (Go + LLGo + Marmot + C++ + Rust + Zig): 64-shard concurrent KV store under 8-worker skewed read/write/delete load -- _Mirrors taut-arena#1 / PRPL W4 concurrent systems workload with commutative deterministic checksum._
- [ ] **7. Arena Dimension 5: Hardware ISA, SIMD & AI Kernels (arena/isa/)** (`3/4`)
  - [x] simd_autovec (Go + LLGo + Marmot + C + C++ + Rust + Zig + Taut): scalar dot_f64/dot_f32/saxpy_f32/sum_i32/ascii_upper audited by cmd/isa-audit -- _Verifies automatic NEON (arm64) and AVX2/SSE (amd64) vector emission without intrinsics._
  - [x] hw_crypto_bits (Go + LLGo + Marmot + C + C++ + Rust + Zig + Taut): FMA, bitops, CRC32C, SHA-256, AES-GCM audited by cmd/isa-audit -- _Machine-checks FMA, CNT/POPCNT, CRC32, SHA256, and AES hardware instructions via objdump._
  - [x] thinmatmul_ai (Go + LLGo + Marmot + C + C++ + Rust + Zig + Blood + Taut): strict IEEE-754 F32 thin GEMM, ReLU^2, row softmax -- _Mirrors taut-arena#1 Case 5 AI/SIMD numeric operators across Go compilers and systems languages._
  - [ ] Explicit SIMD track: Go GOEXPERIMENT=simd (simd/archsimd) vs NEON/AVX2 C, Rust, Zig -- _Planned expansion tracking explicit portable SIMD vector codegen._
- [ ] **8. Arena Dimensions 6 & 7: Toolchain Footprint, Cold-Start CLI & Wasm32 (arena/toolchain/, arena/wasm/)** (`2/3`)
  - [x] minimal_cli (Go + LLGo + Marmot + C + C++ + Rust + Zig + Blood + Taut): stripped native binary size, build latency, and cold-start CLI -- _Mirrors taut-arena#1 Cases 2 & 3 across Go compilers and native systems/verified languages._
  - [x] wasm_kernel (Go + LLGo + Marmot + Zig + Rust + Taut): freestanding Wasm32 raw/gzip size and WASI runtime speed -- _Mirrors taut-arena#1 Case 4 with gzip-9 sizing and wasmtime/node WASI checksum verification._
  - [ ] Large-repo incremental check/build & multi-worktree K=1..16 cache scaling harness -- _Mirrors taut-arena#1 Cases 1 & 2 for large Go modules across go, llgo, and marmot._

<!-- END:ROADMAP -->

## Repository Layout

```text
leaderboards/
|-- .github/workflows/       # ci.yml, monitor.yml (daily drift audit), pages.yml (HTML5 dashboard)
|-- registry/                # boards.json, compilers.json (16 competitors), roadmap.json, isa-rules.json
|-- entries/                 # Verbatim external leaderboard PR mirrors
|   |-- related-post-gen/
|   |-- http-arena/
|   `-- programming-language-benchmarks/
|-- arena/                   # 7-dimension multi-compiler / multi-language benchmark arena
|   |-- compute/             # Dim 1: nbody, spectralnorm, binarytrees, json_gzip, sieve_sort_map
|   |-- dispatch/            # Dim 2: call_dispatch (direct, func ptr, closures, mono/mega iface, reflect)
|   |-- cffi/                # Dim 3: cffi_overhead (noop, 6-scalar, struct/slice, C->Go callback reentry)
|   |-- concurrency/         # Dim 4: chan_pingpong, http_server, sharded_kv (Go strengths vs C++/Rust/Zig)
|   |-- isa/                 # Dim 5: simd_autovec, hw_crypto_bits, thinmatmul_ai (audited by cmd/isa-audit)
|   |-- toolchain/           # Dim 6: minimal_cli (stripped size, cold/warm build latency, cold-start CLI)
|   `-- wasm/                # Dim 7: wasm_kernel (Wasm32 raw/gzip-9 size + wasmtime/node runtime speed)
|-- results/                 # latest.json, isa-audit.json, SCORECARD.md, charts/*.svg
|-- docs/                    # Self-contained interactive HTML5 dashboard (index.html, GitHub Pages)
|-- cmd/                     # Pure-Go CLIs: lbctl, benchrun, isa-audit
`-- internal/                # Shared stdlib-only packages: registry, bench, isa
```
