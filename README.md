# LLGo Leaderboards & Multi-Compiler Benchmark Arena

Unified public leaderboard operations hub and reproducible 5-dimension multi-compiler benchmark + hardware ISA audit suite for **[LLGo (`xgo-dev/llgo`)](https://github.com/xgo-dev/llgo)**.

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

# Run the multi-compiler benchmark arena (auto-detects go, llgo, clang, clang++, rustc, zig)
go run ./cmd/benchrun --quick --llgo-bin=/path/to/llgo --keep-bins=.bench-bins

# Run hardware ISA disassembly audit on compiled benchmark binaries
go run ./cmd/isa-audit --bin-dir=.bench-bins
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

Progress: **14 / 25** items completed (generated from `registry/roadmap.json`; run `go run ./cmd/lbctl sync-readme` after updates).

- [x] **1. Repository Foundation, Registry & Pure-Go Ops Tooling** (`4/4`)
  - [x] Single-source registry/boards.json, registry/roadmap.json, and registry/isa-rules.json with Zero-Hack policy -- _Schema v1 with T1/T2 external boards, REF suites, archived exclusions, and arm64/amd64 ISA rules._
  - [x] Pure-Go cmd/lbctl (validate, sync-readme --check, monitor) with firewall scanner and unit tests -- _Zero Python files; compiles with both go and llgo._
  - [x] Pure-Go cmd/benchrun (checksum gate, interleaved timing, RSS, binary size) and cmd/isa-audit (objdump ISA matrix) -- _Supports go, llgo, clang, clang++, rustc, zig with exact output verification._
  - [x] GitHub Actions ci.yml (test, validate, sync-readme --check, build) and daily monitor.yml -- _Automated PR gate and daily upstream archival/PR/release-drift monitoring._
- [ ] **2. External Public Leaderboard Submissions (entries/)** (`0/7`)
  - [ ] T1 #1 zupat/related_post_gen: prepare entries/related-post-gen mirror and submit upstream PR -- _Mirror ready in entries/related-post-gen/; pending upstream PR submission._
  - [ ] T1 #2 http-arena/HttpArena: prepare Dockerized llgo-stdlib mirror and submit upstream PR -- _Mirror ready in entries/http-arena/; pending Http11Probe run and upstream PR._
  - [ ] T1 #3 the-benchmarker/web-frameworks: prepare llgo/nethttp mirror and submit upstream PR -- _Queued after T1 #1 and T1 #2._
  - [ ] T2 #4 kostya/benchmarks: add *_go_llgo Makefile targets across all 5 suites -- _Queued; reuses upstream go/ sources._
  - [ ] T2 #5 hanabi1224/Programming-Language-Benchmarks: prepare bench_go_llgo.yaml and submit upstream PR -- _Mirror ready in entries/programming-language-benchmarks/; pending official container image tag._
  - [ ] T2 #6 bddicken/languages: add llgo target for loops, fibonacci, levenshtein -- _Queued; tracks upstream merge cadence._
  - [ ] REF golang/benchmarks (sweet): automate llgo vs go benchstat scorecard -- _Self-hosted application-level comparison._
- [ ] **3. Arena Dimension 1: General Compute & Memory (arena/compute/)** (`4/5`)
  - [x] nbody (Go + LLGo + C): FP64 solar system orbital simulation -- _Strict IEEE-754 checksum parity verified across go, llgo, and clang._
  - [x] spectralnorm (Go + LLGo + C): dense matrix-vector eigenvalue iteration -- _Exercises nested FP64 loops, math.Sqrt, and bounds-check elimination._
  - [x] binarytrees (Go + LLGo + C): balanced binary tree allocation and GC stress -- _Tracks wall time and peak RSS across GC vs manual allocator._
  - [x] json_gzip (Go + LLGo): stdlib encoding/json + compress/gzip round-trip -- _Measures real-world serialization, compression, and slice throughput._
  - [ ] Extended compute kernels: fannkuch-redux, mandelbrot, regex-redux, sort-int-struct (Go + C + Rust + Zig) -- _Planned expansion after initial baseline publication._
- [ ] **4. Arena Dimension 2: Callable Dispatch Overhead (arena/dispatch/)** (`1/2`)
  - [x] call_dispatch (Go + LLGo + C): direct, func_ptr, non-escaping & escaping closures, mono & mega interfaces, reflect.Value.Call -- _Isolates per-call ns/op with anti-DCE sinks and exact step checksums._
  - [ ] Extended dispatch: bimorphic interface WPD check and reflect.MakeFunc trampoline benchmark -- _Planned expansion for devirtualization and dynamic thunk profiling._
- [ ] **5. Arena Dimension 3: C Interop Cost (arena/cffi/)** (`1/2`)
  - [x] cffi_overhead (shared C lib + Go cgo + LLGo direct //go:linkname C.* + C baseline): noop, 6-scalar, struct/slice pointer, C->Go callback reentry -- _Compares Go cgo trampoline cost directly against LLGo native C ABI and clang._
  - [ ] Extended C interop: batch-size crossover sweep (1..4096) and joint C+Go ThinLTO inlining -- _Planned expansion quantifying FFI amortization curves._
- [x] **6. Arena Dimension 4: Concurrency & Network (arena/concurrency/)** (`2/2`)
  - [x] chan_pingpong (Go + LLGo): unbuffered/buffered channel ping-pong (GOMAXPROCS=1 and N), goroutine fan-out, mutex/atomic contention -- _Measures coroutine park/wake latency, spawn/join cost, and lock contention._
  - [x] http_server (Go + LLGo): loopback net/http plaintext + JSON server with built-in Keep-Alive load generator (QPS, p50, p99) -- _Zero external dependencies; supports standalone --serve mode for wrk/oha._
- [ ] **7. Arena Dimension 5: Hardware ISA & Extended Instructions (arena/isa/)** (`2/3`)
  - [x] simd_autovec (Go + LLGo + C): pure-scalar dot_f64, dot_f32, saxpy_f32, sum_i32, ascii_upper audited by cmd/isa-audit -- _Verifies automatic NEON (arm64) and AVX2/SSE (amd64) vector emission without intrinsics._
  - [x] hw_crypto_bits (Go + LLGo + C): math.FMA, math/bits, hash/crc32 Castagnoli, crypto/sha256, crypto/aes GCM audited by cmd/isa-audit -- _Machine-checks FMA, CNT/POPCNT, CRC32, SHA256, and AES hardware instructions via objdump._
  - [ ] Explicit SIMD track: Go GOEXPERIMENT=simd (simd/archsimd) vs NEON/AVX2 C, Rust, Zig -- _Planned expansion tracking explicit portable SIMD vector codegen._

<!-- END:ROADMAP -->

## Repository Layout

```text
llgo-leaderboards/
|-- .github/workflows/       # ci.yml (test/validate/sync-readme/smoke) & monitor.yml (daily drift audit)
|-- registry/                # boards.json, roadmap.json, isa-rules.json
|-- entries/                 # Verbatim external leaderboard PR mirrors
|   |-- related-post-gen/
|   |-- http-arena/
|   `-- programming-language-benchmarks/
|-- arena/                   # 5-dimension multi-compiler / multi-language benchmark arena
|   |-- compute/             # Dim 1: nbody, spectralnorm, binarytrees, json_gzip
|   |-- dispatch/            # Dim 2: call_dispatch (direct, func ptr, closures, mono/mega iface, reflect)
|   |-- cffi/                # Dim 3: cffi_overhead (noop, 6-scalar, struct/slice, C->Go callback reentry)
|   |-- concurrency/         # Dim 4: chan_pingpong, http_server (loopback net/http + loadgen)
|   `-- isa/                 # Dim 5: simd_autovec, hw_crypto_bits (audited by cmd/isa-audit)
|-- cmd/                     # Pure-Go CLIs: lbctl, benchrun, isa-audit
`-- internal/                # Shared stdlib-only packages: registry, bench, isa
```
