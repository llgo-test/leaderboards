# LLGo Multi-Compiler Benchmark Scorecard

| Field | Value |
|---|---|
| **Timestamp (UTC)** | `2026-12-27T03:24:02Z` |
| **Platform** | `darwin/arm64` |
| **Host CPU** | Apple M4 Max |
| **Methodology** | Interleaved alternating runs=`5`, warmup=`1`, quick=`false` |
| **Zero-Hack Checksum Parity** | **PASS (15/15 benchmarks bit-identical, 0 mismatches)** |

> **Metrics & Units Guide**: **↑ Higher is better** for `Speedup vs Go (x)`, `Relative Speed`, and HTTP throughput (`qps` = requests/sec). **↓ Lower is better** for `Median Time (ms)`, `IQR Jitter (ms)`, `Build Cold / Warm (ms)` (`cold / warm` cached rebuild), `Stripped / Wasm Size (KiB/MiB)`, `Peak RSS (KiB/MiB)`, per-op latency (`ns/op`, `us/op`), and HTTP tail latency (`p99 us`).

## Visual Overview

![Overview Speedup vs Go](charts/overview_speedup.svg)

![Go Compilers Matrix](charts/go_compilers_matrix.svg)

![Concurrency & Network Comparison](charts/concurrency_compare.svg)

![Footprint: Binary Size, Build Time & Wasm](charts/footprint_build_size.svg)

## Headline Charts (Mermaid)

```mermaid
xychart-beta
    title "Overall Geometric-Mean Speedup vs Go (higher is better)"
    x-axis ["go", "llgo", "llgo-o3", "marmot", "clang", "clang++", "rustc", "zig", "blood", "taut"]
    y-axis "Speedup vs Go (x, higher is better)" 0 --> 2.00
    bar [1.00, 1.18, 1.21, 1.18, 1.62, 1.16, 1.20, 1.01, 1.71, 0.87]
```

```mermaid
xychart-beta
    title "Median Stripped Binary Size in KiB (lower is better)"
    x-axis ["go", "llgo", "llgo-o3", "marmot", "clang", "clang++", "rustc", "zig", "blood", "taut"]
    y-axis "Binary Size (KiB, lower is better)" 0 --> 3000
    bar [2276.5, 1210.8, 1267.4, 731.1, 33.0, 33.2, 352.0, 344.5, 214.2, 67.6]
```

## Competitor Toolchain Matrix

| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go (x ↑) | Median Build Cold / Warm (ms ↓) | Median Stripped Size (↓) | Wasm |
|---|---|---|---|---:|---:|---:|---:|---|
| **Go (gc)** (`go`) | `go` | Go | `go version go1.27.4 darwin/arm64` | 15/15 | **1.00x** | 207 / 202 ms | 2.22 MiB | yes |
| **LLGo (-O2)** (`llgo`) | `go` | Go | `llgo version dev (darwin/arm64, clang=Homebrew clang ...` | 14/15 | **1.18x** | 67 / 49 ms | 1.18 MiB | yes |
| **LLGo (-O3)** (`llgo-o3`) | `go` | Go | `llgo version dev (darwin/arm64, clang=Homebrew clang ...` | 14/15 | **1.21x** | 55 / 54 ms | 1.24 MiB | yes |
| **Marmot (MLIR)** (`marmot`) | `go` | Go | `marmot v0.2.0 (f1b09e418f6b, 2026-12-19)` | 15/15 | **1.18x** | 93 / 53 ms | 731.1 KiB | yes |
| **TinyGo** (`tinygo`) | `go` | Go | `tinygo version 0.39.0 darwin/arm64 (using go version ...` | 0/15 | - | - | - | yes |
| **GCCGo** (`gccgo`) | `go` | Go | **UNAVAILABLE** (Install GCC with Go frontend (e.g. apt instal...) | - | - | - | - | no |
| **Clang (C)** (`clang`) | `systems` | C | `Homebrew clang version 23.1.7` | 10/10 | **1.62x** | 169 / 171 ms | 33.0 KiB | no |
| **Clang++ (C++20)** (`clang++`) | `systems` | C++ | `Homebrew clang version 23.1.7` | 13/13 | **1.16x** | 448 / 463 ms | 33.2 KiB | no |
| **Rust (rustc)** (`rustc`) | `systems` | Rust | `rustc 1.100.0 (0ef1bc386 2026-11-09)` | 13/14 | **1.20x** | 230 / 225 ms | 352.0 KiB | yes |
| **Zig** (`zig`) | `systems` | Zig | `0.16.0` | 13/13 | **1.01x** | 4386 / 4347 ms | 344.5 KiB | yes |
| **Blood** (`blood`) | `systems` | Blood | `blood 0.0.23 (#d1b78d0b, store vintage #ce5d0f30)` | 5/5 | **1.71x** | 417 / 406 ms | 214.2 KiB | yes |
| **Taut** (`taut`) | `verified` | Taut | `taut 0.6.1` | 7/8 | **0.87x** | 529 / 119 ms | 67.6 KiB | yes |
| **Kova (KIR)** (`kova`) | `verified` | KIR | `kova 1.3.4` | - | - | - | - | yes |
| **Mojo** (`mojo`) | `systems` | Mojo | **UNAVAILABLE** (Install Modular Mojo SDK (https://docs.modula...) | - | - | - | - | no |
| **Rattle** (`rattle`) | `systems` | Rattle | **UNAVAILABLE** (Install rattle toolchain into ~/.local/bin/ra...) | - | - | - | - | no |
| **PRPL** (`prpl`) | `verified` | PRPL | **UNAVAILABLE** (Install prpl toolchain into ~/.local/bin/prpl) | - | - | - | - | no |

## Dimension: Compute

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `binarytrees` | `go` | PASS | `██████████` | `1.00x (ref)` | 125.09 ms | 2.81 ms | 149 / 153 ms | 2.22 MiB | 16.52 MiB | `14985902` |
| `binarytrees` | `llgo` | PASS | `████████░░` | 0.77x | 162.68 ms | 2.18 ms | 52 / 43 ms | 1.17 MiB | 23.47 MiB | `14985902` |
| `binarytrees` | `llgo-o3` | PASS | `███████░░░` | 0.77x | 162.94 ms | 1.65 ms | 45 / 42 ms | 1.23 MiB | 23.45 MiB | `14985902` |
| `binarytrees` | `marmot` | PASS | `██████████` | 1.03x | 122.03 ms | 2.27 ms | 52 / 46 ms | 731.0 KiB | 15.44 MiB | `14985902` |
| `binarytrees` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 26 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `binarytrees` | `clang` | PASS | `████████░░` | 0.83x | 151.21 ms | 3.03 ms | 141 / 134 ms | 32.9 KiB | 5.81 MiB | `14985902` |
| `binarytrees` | `clang++` | PASS | `██████░░░░` | 0.59x | 212.81 ms | 1.81 ms | 361 / 355 ms | 33.1 KiB | 5.80 MiB | `14985902` |
| `binarytrees` | `rustc` | PASS | `███████░░░` | 0.67x | 185.57 ms | 3.78 ms | 161 / 147 ms | 352.0 KiB | 6.00 MiB | `14985902` |
| `binarytrees` | `zig` | PASS | `███████░░░` | 0.75x | 167.66 ms | 3.77 ms | 4033 / 3968 ms | 344.4 KiB | 5.95 MiB | `14985902` |
| `json_gzip` | `go` | PASS | `██████████` | `1.00x (ref)` | 17.01 ms | 0.65 ms | 207 / 171 ms | 3.67 MiB | 11.62 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo` | PASS | `█████████░` | 0.89x | 19.09 ms | 0.07 ms | 62 / 47 ms | 3.60 MiB | 9.20 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo-o3` | PASS | `████████░░` | 0.88x | 19.30 ms | 0.39 ms | 53 / 48 ms | 3.71 MiB | 9.27 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `marmot` | PASS | `██████████` | 1.04x | 16.29 ms | 0.72 ms | 99 / 50 ms | 1.47 MiB | 8.16 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 27 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `nbody` | `go` | PASS | `██████████` | `1.00x (ref)` | 163.74 ms | 1.51 ms | 147 / 143 ms | 2.22 MiB | 4.61 MiB | `-0.169075164_...` |
| `nbody` | `llgo` | PASS | `██████████` | 0.99x | 165.45 ms | 1.45 ms | 52 / 42 ms | 1.17 MiB | 3.06 MiB | `-0.169075164_...` |
| `nbody` | `llgo-o3` | PASS | `█████████░` | 0.94x | 174.31 ms | 0.39 ms | 47 / 43 ms | 1.23 MiB | 3.11 MiB | `-0.169075164_...` |
| `nbody` | `marmot` | PASS | `█████░░░░░` | 0.53x | 309.31 ms | 2.91 ms | 48 / 48 ms | 731.1 KiB | 3.09 MiB | `-0.169075164_...` |
| `nbody` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 26 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `nbody` | `clang` | PASS | `██████░░░░` | 0.57x | 286.38 ms | 2.51 ms | 159 / 159 ms | 32.9 KiB | 1.73 MiB | `-0.169075164_...` |
| `nbody` | `clang++` | PASS | `██████░░░░` | 0.57x | 288.58 ms | 0.82 ms | 358 / 358 ms | 32.9 KiB | 1.72 MiB | `-0.169075164_...` |
| `nbody` | `rustc` | PASS | `██████████` | 1.00x | 164.55 ms | 2.09 ms | 160 / 161 ms | 368.5 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `zig` | PASS | `██████████` | 1.00x | 164.02 ms | 2.34 ms | 4186 / 4148 ms | 360.6 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `blood` | PASS | `██████████` | 0.98x | 167.61 ms | 1.79 ms | 393 / 360 ms | 214.2 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `taut` | PASS | `███████░░░` | 0.69x | 235.96 ms | 1.10 ms | 217 / 70 ms | 67.7 KiB | 1.84 MiB | `-0.169075164_...` |
| `sieve_sort_map` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 65.38 ms | 0.19 ms | 147 / 146 ms | 2.22 MiB | 14.03 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo` | PASS | `████░░░░░░` | 1.01x | 64.96 ms | 0.03 ms | 50 / 42 ms | 1.18 MiB | 7.34 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo-o3` | PASS | `████░░░░░░` | 1.02x | 64.16 ms | 0.55 ms | 46 / 42 ms | 1.25 MiB | 7.39 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `marmot` | PASS | `████████░░` | **1.76x** | 37.10 ms | 0.09 ms | 48 / 47 ms | 731.1 KiB | 14.64 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 25 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `sieve_sort_map` | `clang` | PASS | `████░░░░░░` | 1.03x | 63.58 ms | 0.10 ms | 151 / 141 ms | 33.0 KiB | 11.61 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang++` | PASS | `██████░░░░` | 1.48x | 44.28 ms | 0.16 ms | 441 / 415 ms | 33.7 KiB | 9.45 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `rustc` | PASS | `████████░░` | **1.81x** | 36.03 ms | 0.69 ms | 237 / 225 ms | 352.3 KiB | 7.97 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `zig` | PASS | `████░░░░░░` | 1.00x | 65.50 ms | 0.56 ms | 4386 / 4347 ms | 360.6 KiB | 7.94 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `blood` | PASS | `██████████` | **2.29x** | 28.53 ms | 0.54 ms | 417 / 406 ms | 246.6 KiB | 9.02 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `taut` | PASS | `██████░░░░` | 1.42x | 46.09 ms | 0.64 ms | 74 / 72 ms | 84.5 KiB | 9.77 MiB | `730670ab7f3fdbb8` |
| `spectralnorm` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 83.77 ms | 0.44 ms | 156 / 146 ms | 2.22 MiB | 4.70 MiB | `1.274224151` |
| `spectralnorm` | `llgo` | PASS | `██████████` | 1.38x | 60.89 ms | 1.37 ms | 53 / 43 ms | 1.17 MiB | 3.09 MiB | `1.274224151` |
| `spectralnorm` | `llgo-o3` | PASS | `██████████` | 1.37x | 61.08 ms | 0.93 ms | 47 / 43 ms | 1.23 MiB | 3.14 MiB | `1.274224151` |
| `spectralnorm` | `marmot` | PASS | `████████░░` | 1.06x | 79.09 ms | 0.76 ms | 93 / 47 ms | 731.1 KiB | 3.11 MiB | `1.274224151` |
| `spectralnorm` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 26 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `spectralnorm` | `clang` | PASS | `█████████░` | 1.22x | 68.62 ms | 0.79 ms | 140 / 142 ms | 33.0 KiB | 1.78 MiB | `1.274224151` |
| `spectralnorm` | `clang++` | PASS | `█████████░` | 1.22x | 68.74 ms | 0.57 ms | 341 / 340 ms | 33.2 KiB | 1.78 MiB | `1.274224151` |
| `spectralnorm` | `rustc` | PASS | `██████████` | 1.41x | 59.61 ms | 0.05 ms | 153 / 155 ms | 368.6 KiB | 1.98 MiB | `1.274224151` |
| `spectralnorm` | `zig` | PASS | `██████████` | 1.41x | 59.43 ms | 0.75 ms | 4137 / 4179 ms | 360.6 KiB | 1.97 MiB | `1.274224151` |
| `spectralnorm` | `blood` | PASS | `██████████` | 1.41x | 59.41 ms | 0.05 ms | 372 / 362 ms | 214.3 KiB | 1.98 MiB | `1.274224151` |
| `spectralnorm` | `taut` | PASS | `██████████` | 1.41x | 59.35 ms | 0.79 ms | 74 / 73 ms | 67.6 KiB | 1.86 MiB | `1.274224151` |

<details>
<summary>Sub-benchmark breakdown: <code>binarytrees</code> (Binary Trees Allocation & GC Stress)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `binarytrees` | ns/op ↓ | 8.10 ns/op | 10.60 ns/op | 10.61 ns/op | **7.86 ns/op** | 9.85 ns/op | 13.89 ns/op | 12.08 ns/op | 10.93 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>json_gzip</code> (Stdlib encoding/json + compress/gzip Round-Trip)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` |
|---|---|---:|---:|---:|---:|
| `json_gzip` | us/op ↓ | 809.38 us/op | 922.29 us/op | 927.80 us/op | **740.51 us/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>nbody</code> (N-Body Orbital Simulation (FP64))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `nbody` | ns/op ↓ | **31.84 ns/op** | 32.33 ns/op | 34.14 ns/op | 61.02 ns/op | 56.66 ns/op | 57.09 ns/op | 32.24 ns/op | 32.08 ns/op | 32.84 ns/op | 46.51 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sieve_sort_map</code> (Sieve, In-Place Sort & Native HashMap Lookup)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `sieve` | ns/op ↓ | **1.84 ns/op** | 2.38 ns/op | 2.28 ns/op | 2.08 ns/op | 2.07 ns/op | 2.05 ns/op | 2.05 ns/op | 2.21 ns/op | 2.22 ns/op | 3.05 ns/op |
| `sort_i64` | ns/op ↓ | 55.14 ns/op | 52.77 ns/op | 52.33 ns/op | 6.68 ns/op | 69.87 ns/op | 15.91 ns/op | 9.60 ns/op | 61.20 ns/op | **5.97 ns/op** | 14.42 ns/op |
| `hashmap_lookup` | ns/op ↓ | 22.42 ns/op | 21.46 ns/op | 21.31 ns/op | 18.26 ns/op | 14.56 ns/op | 21.47 ns/op | 16.64 ns/op | 19.52 ns/op | **11.08 ns/op** | 19.72 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>spectralnorm</code> (Spectral Norm Eigenvalue Iteration)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `spectralnorm` | ns/op ↓ | 0.89 ns/op | 0.63 ns/op | 0.64 ns/op | 0.83 ns/op | 0.73 ns/op | 0.72 ns/op | 0.63 ns/op | 0.62 ns/op | **0.62 ns/op** | 0.62 ns/op |

</details>

## Dimension: Call Dispatch

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `call_dispatch` | `go` | PASS | `████████░░` | `1.00x (ref)` | 334.00 ms | 8.02 ms | 179 / 174 ms | 2.30 MiB | 10.73 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo` | PASS | `███████░░░` | 0.90x | 370.00 ms | 2.50 ms | 73 / 50 ms | 1.23 MiB | 7.42 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo-o3` | PASS | `███████░░░` | 0.91x | 366.96 ms | 14.01 ms | 57 / 59 ms | 1.29 MiB | 7.45 MiB | `28ed7b437019a453` |
| `call_dispatch` | `marmot` | PASS | `█████████░` | 1.15x | 291.32 ms | 2.20 ms | 121 / 53 ms | 828.2 KiB | 11.20 MiB | `28ed7b437019a453` |
| `call_dispatch` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 28 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `call_dispatch` | `clang` | PASS | `██████████` | 1.22x | 274.00 ms | 2.61 ms | 161 / 170 ms | 49.2 KiB | 1.80 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang++` | PASS | `██████████` | 1.27x | 262.64 ms | 3.20 ms | 526 / 523 ms | 50.9 KiB | 1.81 MiB | `28ed7b437019a453` |
| `call_dispatch` | `rustc` | PASS | `██████████` | 1.26x | 264.23 ms | 14.86 ms | 189 / 183 ms | 351.3 KiB | 1.98 MiB | `28ed7b437019a453` |
| `call_dispatch` | `zig` | PASS | `██████████` | 1.22x | 273.71 ms | 2.02 ms | 4773 / 4792 ms | 344.5 KiB | 1.98 MiB | `28ed7b437019a453` |

<details>
<summary>Sub-benchmark breakdown: <code>call_dispatch</code> (Callable Dispatch Overhead)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `direct` | ns/op ↓ | 1.67 ns/op | 1.39 ns/op | 1.39 ns/op | 1.39 ns/op | 1.41 ns/op | 1.39 ns/op | **1.38 ns/op** | 1.48 ns/op |
| `func_ptr` | ns/op ↓ | 1.54 ns/op | 1.42 ns/op | 1.41 ns/op | 1.40 ns/op | 1.41 ns/op | **1.38 ns/op** | 1.39 ns/op | 1.57 ns/op |
| `closure_nonescape` | ns/op ↓ | 1.82 ns/op | 1.70 ns/op | 1.69 ns/op | 1.67 ns/op | 1.39 ns/op | **1.11 ns/op** | 1.66 ns/op | 1.39 ns/op |
| `closure_escape` | ns/op ↓ | 1.83 ns/op | 1.70 ns/op | 1.71 ns/op | 1.67 ns/op | 1.39 ns/op | **1.12 ns/op** | 1.39 ns/op | 1.39 ns/op |
| `iface_mono` | ns/op ↓ | 1.52 ns/op | 1.39 ns/op | 1.48 ns/op | 1.39 ns/op | 1.39 ns/op | **1.38 ns/op** | 1.43 ns/op | 1.39 ns/op |
| `iface_mega` | ns/op ↓ | 6.98 ns/op | 6.09 ns/op | 6.04 ns/op | 6.19 ns/op | 6.57 ns/op | 6.55 ns/op | **5.84 ns/op** | 6.24 ns/op |
| `reflect_call` | ns/op ↓ | 122.52 ns/op | 458.19 ns/op | 449.30 ns/op | **64.88 ns/op** | - | - | - | - |

</details>

## Dimension: C FFI Interop

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `cffi_overhead` | `go` | PASS | `█░░░░░░░░░` | `1.00x (ref)` | 156.98 ms | 1.37 ms | 493 / 406 ms | 2.31 MiB | 4.64 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo` | PASS | `███████░░░` | **5.33x** | 29.45 ms | 0.26 ms | 53 / 43 ms | 1.18 MiB | 3.06 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo-o3` | PASS | `███████░░░` | **5.34x** | 29.40 ms | 0.48 ms | 47 / 42 ms | 1.23 MiB | 3.09 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `marmot` | PASS | `███░░░░░░░` | **2.48x** | 63.20 ms | 0.53 ms | 92 / 47 ms | 731.2 KiB | 3.06 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 26 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `cffi_overhead` | `clang` | PASS | `██████████` | **7.39x** | 21.25 ms | 0.36 ms | 192 / 187 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `clang++` | PASS | `██████████` | **7.45x** | 21.06 ms | 0.30 ms | 380 / 367 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `rustc` | PASS | `██████████` | **7.31x** | 21.47 ms | 0.45 ms | 136 / 137 ms | 351.6 KiB | 1.92 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `zig` | PASS | `█████████░` | **6.66x** | 23.57 ms | 0.21 ms | 4186 / 4104 ms | 344.5 KiB | 1.92 MiB | `105ffa5615529c30` |

<details>
<summary>Sub-benchmark breakdown: <code>cffi_overhead</code> (C Interop & Callback Reentrancy Cost)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `cffi_noop` | ns/op ↓ | 13.45 ns/op | 1.42 ns/op | 1.42 ns/op | 5.45 ns/op | 0.76 ns/op | **0.76 ns/op** | 0.77 ns/op | 1.27 ns/op |
| `cffi_scalars` | ns/op ↓ | 17.01 ns/op | 1.29 ns/op | 1.31 ns/op | 5.30 ns/op | **1.02 ns/op** | 1.02 ns/op | 1.02 ns/op | 1.02 ns/op |
| `cffi_struct_slice` | ns/op ↓ | 64.44 ns/op | 50.38 ns/op | 50.73 ns/op | 52.93 ns/op | 50.38 ns/op | 50.40 ns/op | 50.51 ns/op | **50.10 ns/op** |
| `cffi_callback_reentry` | ns/op ↓ | 44.54 ns/op | 11.94 ns/op | 11.99 ns/op | 14.25 ns/op | **1.54 ns/op** | 1.54 ns/op | 1.54 ns/op | 1.65 ns/op |

</details>

## Dimension: Concurrency & Net

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `chan_pingpong` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 179.60 ms | 8.78 ms | 146 / 143 ms | 2.22 MiB | 7.80 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo` | PASS | `██████████` | **1.51x** | 118.56 ms | 5.65 ms | 51 / 43 ms | 1.21 MiB | 5.53 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo-o3` | PASS | `██████████` | **1.52x** | 118.28 ms | 2.42 ms | 46 / 43 ms | 1.28 MiB | 5.38 MiB | `0000009520e10c10` |
| `chan_pingpong` | `marmot` | PASS | `█████████░` | 1.35x | 132.66 ms | 4.57 ms | 47 / 47 ms | 779.4 KiB | 5.66 MiB | `0000009520e10c10` |
| `chan_pingpong` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 26 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `chan_pingpong` | `clang++` | PASS | `█░░░░░░░░░` | 0.05x | 3792.35 ms | 48.65 ms | 494 / 463 ms | 35.3 KiB | 2.94 MiB | `0000009520e10c10` |
| `chan_pingpong` | `rustc` | PASS | `█░░░░░░░░░` | 0.06x | 3116.91 ms | 604.24 ms | 283 / 268 ms | 419.0 KiB | 3.88 MiB | `0000009520e10c10` |
| `chan_pingpong` | `zig` | PASS | `█░░░░░░░░░` | 0.05x | 3809.81 ms | 1486.95 ms | 4180 / 4271 ms | 344.5 KiB | 3.14 MiB | `0000009520e10c10` |
| `http_server` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 154.33 ms | 5.41 ms | 481 / 308 ms | 9.09 MiB | 22.05 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo` | PASS | `█████░░░░░` | 0.81x | 189.88 ms | 13.34 ms | 119 / 93 ms | 11.26 MiB | 24.77 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo-o3` | PASS | `█████░░░░░` | 0.84x | 183.28 ms | 33.47 ms | 94 / 93 ms | 11.53 MiB | 24.69 MiB | `7175e9adfcd7c...` |
| `http_server` | `marmot` | PASS | `██████░░░░` | 1.04x | 148.53 ms | 8.12 ms | 117 / 62 ms | 4.88 MiB | 17.12 MiB | `7175e9adfcd7c...` |
| `http_server` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 32 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `http_server` | `clang++` | PASS | `██████████` | **1.70x** | 90.71 ms | 19.10 ms | 702 / 681 ms | 52.8 KiB | 2.89 MiB | `7175e9adfcd7c...` |
| `http_server` | `rustc` | PASS | `█████████░` | **1.60x** | 96.40 ms | 16.13 ms | 553 / 477 ms | 453.4 KiB | 3.47 MiB | `7175e9adfcd7c...` |
| `sharded_kv` | `go` | PASS | `████████░░` | `1.00x (ref)` | 82.25 ms | 16.93 ms | 192 / 202 ms | 2.25 MiB | 7.38 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo` | PASS | `██████░░░░` | 0.78x | 106.09 ms | 25.66 ms | 79 / 67 ms | 1.21 MiB | 6.69 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo-o3` | PASS | `███████░░░` | 0.81x | 101.83 ms | 25.51 ms | 78 / 76 ms | 1.28 MiB | 6.80 MiB | `370332447e05be85` |
| `sharded_kv` | `marmot` | PASS | `████████░░` | 0.99x | 83.02 ms | 2.69 ms | 74 / 90 ms | 763.3 KiB | 5.97 MiB | `370332447e05be85` |
| `sharded_kv` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 44 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `sharded_kv` | `clang++` | PASS | `██████░░░░` | 0.67x | 122.35 ms | 4.17 ms | 625 / 651 ms | 35.0 KiB | 3.80 MiB | `370332447e05be85` |
| `sharded_kv` | `rustc` | PASS | `███████░░░` | 0.88x | 93.54 ms | 20.31 ms | 326 / 296 ms | 386.7 KiB | 5.16 MiB | `370332447e05be85` |
| `sharded_kv` | `zig` | PASS | `██████████` | 1.21x | 68.03 ms | 4.17 ms | 5203 / 5261 ms | 344.5 KiB | 5.08 MiB | `370332447e05be85` |

<details>
<summary>Sub-benchmark breakdown: <code>chan_pingpong</code> (Channels, Goroutine Fan-Out & Lock Contention)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `chan_unbuf_p1` | ns/op or us/op ↓ | 168.77 ns/op | **82.09 ns/op** | 85.52 ns/op | 131.11 ns/op | 5.87 us/op | 4.04 us/op | 6.33 us/op |
| `chan_unbuf_pn` | ns/op or us/op ↓ | 212.08 ns/op | 94.20 ns/op | **93.42 ns/op** | 162.54 ns/op | 6.54 us/op | 4.31 us/op | 6.15 us/op |
| `chan_buf64_pn` | ns/op or us/op ↓ | 188.63 ns/op | **92.10 ns/op** | 95.41 ns/op | 198.75 ns/op | 5.43 us/op | 3.96 us/op | 5.09 us/op |
| `goroutine_fanout` | ns/op or us/op ↓ | **218.05 ns/op** | 268.65 ns/op | 358.91 ns/op | 237.49 ns/op | 8.74 us/op | 10.46 us/op | 10.87 us/op |
| `mutex_atomic_contention` | ns/op ↓ | 90.76 ns/op | 86.63 ns/op | 80.35 ns/op | 41.25 ns/op | 23.34 ns/op | 21.59 ns/op | **12.07 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>http_server</code> (Loopback net/http Plaintext & JSON Server)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang++` | `rustc` |
|---|---|---:|---:|---:|---:|---:|---:|
| `http_plaintext` | qps ↑ (p99 us ↓) | 90152 qps (p99=817us) | 72961 qps (p99=1363us) | 80202 qps (p99=1777us) | 100117 qps (p99=1060us) | **167387 qps (p99=142us)** | 138425 qps (p99=212us) |
| `http_json` | qps ↑ (p99 us ↓) | 83461 qps (p99=971us) | 70356 qps (p99=1352us) | 76364 qps (p99=1394us) | 96738 qps (p99=1174us) | **170211 qps (p99=136us)** | 157805 qps (p99=178us) |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sharded_kv</code> (64-Shard Concurrent Key-Value Store)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `sharded_kv` | ns/op ↓ | 24.04 ns/op | 31.74 ns/op | 29.24 ns/op | 24.00 ns/op | 36.96 ns/op | 27.98 ns/op | **19.63 ns/op** |

</details>

## Dimension: ISA / SIMD / AI

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `hw_crypto_bits` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 65.74 ms | 0.78 ms | 220 / 219 ms | 2.53 MiB | 5.11 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo` | PASS | `███████░░░` | 1.06x | 62.03 ms | 1.01 ms | 77 / 78 ms | 1.47 MiB | 3.58 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo-o3` | PASS | `███████░░░` | 1.04x | 63.12 ms | 3.16 ms | 78 / 66 ms | 1.53 MiB | 3.61 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `marmot` | PASS | `██░░░░░░░░` | 0.34x | 190.83 ms | 1.94 ms | 58 / 65 ms | 892.5 KiB | 3.47 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 30 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `hw_crypto_bits` | `clang` | PASS | `██████████` | 1.43x | 46.09 ms | 0.10 ms | 177 / 172 ms | 32.9 KiB | 1.91 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang++` | PASS | `██████████` | 1.41x | 46.57 ms | 1.54 ms | 448 / 436 ms | 33.1 KiB | 1.89 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `rustc` | PASS | `████░░░░░░` | 0.55x | 118.60 ms | 2.33 ms | 229 / 230 ms | 351.4 KiB | 2.14 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `zig` | PASS | `████░░░░░░` | 0.55x | 119.15 ms | 4.56 ms | 6061 / 7525 ms | 360.6 KiB | 2.22 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `taut` | PASS | `██░░░░░░░░` | 0.28x | 234.40 ms | 4.60 ms | 4759 / 125 ms | 83.9 KiB | 2.23 MiB | `1dfde8833151c5ad` |
| `simd_autovec` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 215.15 ms | 16.53 ms | 277 / 261 ms | 2.22 MiB | 5.70 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo` | PASS | `█████░░░░░` | **1.58x** | 136.56 ms | 9.10 ms | 79 / 79 ms | 1.18 MiB | 4.03 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo-o3` | PASS | `█████░░░░░` | **1.59x** | 135.69 ms | 3.99 ms | 72 / 81 ms | 1.23 MiB | 4.06 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `marmot` | PASS | `█████████░` | **2.74x** | 78.39 ms | 0.16 ms | 172 / 85 ms | 731.0 KiB | 4.00 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 39 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `simd_autovec` | `clang` | PASS | `██████████` | **2.92x** | 73.66 ms | 0.15 ms | 205 / 202 ms | 32.9 KiB | 2.75 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang++` | PASS | `██████████` | **2.92x** | 73.57 ms | 4.52 ms | 529 / 548 ms | 33.2 KiB | 2.75 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `rustc` | PASS | `█████████░` | **2.57x** | 83.73 ms | 4.63 ms | 277 / 289 ms | 351.4 KiB | 2.92 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `zig` | PASS | `████░░░░░░` | 1.23x | 175.57 ms | 26.68 ms | 10304 / 12621 ms | 344.4 KiB | 2.91 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `taut` | PASS | `███░░░░░░░` | 0.84x | 255.78 ms | 4.35 ms | 1346 / 131 ms | 67.6 KiB | 3.47 MiB | `02627fca9c4ad234` |
| `thinmatmul_ai` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 131.59 ms | 4.94 ms | 264 / 253 ms | 2.22 MiB | 8.61 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo` | PASS | `████░░░░░░` | 1.37x | 96.09 ms | 4.25 ms | 136 / 62 ms | 1.18 MiB | 6.44 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo-o3` | PASS | `████░░░░░░` | 1.44x | 91.57 ms | 11.80 ms | 70 / 77 ms | 1.23 MiB | 6.48 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `marmot` | PASS | `█████░░░░░` | **1.69x** | 77.91 ms | 10.90 ms | 169 / 82 ms | 731.0 KiB | 6.33 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 48 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `thinmatmul_ai` | `clang` | PASS | `█████████░` | **3.36x** | 39.22 ms | 3.24 ms | 224 / 215 ms | 33.0 KiB | 5.02 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang++` | PASS | `██████████` | **3.74x** | 35.18 ms | 2.32 ms | 738 / 548 ms | 33.2 KiB | 5.02 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `rustc` | PASS | `█████████░` | **3.48x** | 37.83 ms | 6.00 ms | 303 / 298 ms | 352.0 KiB | 5.19 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `zig` | PASS | `████░░░░░░` | **1.52x** | 86.81 ms | 3.86 ms | 8117 / 8390 ms | 344.5 KiB | 5.17 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `blood` | PASS | `█████████░` | **3.43x** | 38.40 ms | 1.06 ms | 512 / 570 ms | 198.0 KiB | 4.67 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `taut` | PASS | `██░░░░░░░░` | 0.84x | 156.63 ms | 14.09 ms | 4522 / 119 ms | 67.6 KiB | 10.28 MiB | `cee18de387890440` |

<details>
<summary>Sub-benchmark breakdown: <code>hw_crypto_bits</code> (Hardware FMA, Bitmanip, CRC32C, SHA-256 & AES-GCM)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `fma_f64` | ns/op ↓ | 1.98 ns/op | 1.97 ns/op | 1.97 ns/op | **1.87 ns/op** | 1.92 ns/op | 1.93 ns/op | 1.91 ns/op | 1.95 ns/op | 7.78 ns/op |
| `bits_ops` | ns/op ↓ | 6.26 ns/op | **5.33 ns/op** | 5.37 ns/op | 5.42 ns/op | 5.48 ns/op | 5.45 ns/op | 5.46 ns/op | 5.42 ns/op | 5.64 ns/op |
| `crc32c` | ns/op ↓ | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | **0.11 ns/op** | 0.11 ns/op | 2.18 ns/op | 2.17 ns/op |
| `sha256` | ns/op ↓ | 0.38 ns/op | 0.45 ns/op | 0.45 ns/op | 0.44 ns/op | - | - | 2.67 ns/op | **0.38 ns/op** | 3.20 ns/op |
| `aes_gcm` | ns/op ↓ | 0.15 ns/op | **0.13 ns/op** | 0.13 ns/op | 5.08 ns/op | - | - | - | 0.25 ns/op | - |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>simd_autovec</code> (Pure-Scalar SIMD Auto-Vectorization)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `dot_f64` | ns/op ↓ | 0.35 ns/op | 0.28 ns/op | 0.33 ns/op | 0.30 ns/op | 0.41 ns/op | 0.40 ns/op | 0.39 ns/op | **0.24 ns/op** | 0.31 ns/op |
| `dot_f32` | ns/op ↓ | 0.28 ns/op | 0.27 ns/op | 0.28 ns/op | 0.26 ns/op | 0.27 ns/op | 0.26 ns/op | 0.26 ns/op | **0.21 ns/op** | 0.68 ns/op |
| `saxpy_f32` | ns/op ↓ | 0.29 ns/op | 0.06 ns/op | 0.06 ns/op | 0.08 ns/op | **0.05 ns/op** | 0.05 ns/op | 0.05 ns/op | 0.30 ns/op | 0.53 ns/op |
| `sum_i32` | ns/op ↓ | 0.30 ns/op | 0.06 ns/op | 0.05 ns/op | 0.05 ns/op | **0.04 ns/op** | 0.05 ns/op | 0.05 ns/op | 0.31 ns/op | 0.20 ns/op |
| `ascii_upper` | ns/op ↓ | 0.55 ns/op | 0.58 ns/op | 0.58 ns/op | 0.16 ns/op | **0.08 ns/op** | 0.09 ns/op | 0.17 ns/op | 0.37 ns/op | 0.97 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>thinmatmul_ai</code> (AI/SIMD ThinMatmul FP32 GEMM, Squared ReLU & Softmax)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `gemm_f32` | ns/op ↓ | 0.20 ns/op | 0.10 ns/op | 0.08 ns/op | 0.06 ns/op | 0.06 ns/op | 0.05 ns/op | **0.04 ns/op** | 0.17 ns/op | 0.06 ns/op | 0.31 ns/op |
| `relu2_gate` | ns/op ↓ | 0.55 ns/op | 0.54 ns/op | 0.59 ns/op | 0.57 ns/op | 0.09 ns/op | **0.08 ns/op** | 0.09 ns/op | 0.31 ns/op | 0.09 ns/op | 0.58 ns/op |
| `softmax_rows` | ns/op ↓ | 7.11 ns/op | 4.97 ns/op | 4.82 ns/op | 4.30 ns/op | 2.21 ns/op | **2.00 ns/op** | 2.46 ns/op | 2.52 ns/op | 2.09 ns/op | 5.17 ns/op |

</details>

## Dimension: Toolchain & Footprint

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `minimal_cli` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 8.97 ms | 4.25 ms | 250 / 238 ms | 2.22 MiB | 4.58 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo` | PASS | `███████░░░` | 1.07x | 8.36 ms | 3.90 ms | 113 / 73 ms | 1.17 MiB | 3.03 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo-o3` | PASS | `████████░░` | 1.33x | 6.76 ms | 6.49 ms | 68 / 68 ms | 1.23 MiB | 3.09 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `marmot` | PASS | `██████░░░░` | 1.06x | 8.43 ms | 2.33 ms | 147 / 78 ms | 731.0 KiB | 3.02 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 35 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `minimal_cli` | `clang` | PASS | `██████████` | **1.62x** | 5.53 ms | 0.50 ms | 188 / 173 ms | 32.8 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang++` | PASS | `█████████░` | 1.45x | 6.20 ms | 4.07 ms | 436 / 536 ms | 32.9 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `rustc` | PASS | `██████████` | **1.65x** | 5.45 ms | 1.20 ms | 230 / 201 ms | 351.9 KiB | 1.91 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `zig` | PASS | `████████░░` | 1.28x | 6.99 ms | 2.52 ms | 8103 / 9537 ms | 344.5 KiB | 1.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `blood` | PASS | `████████░░` | 1.34x | 6.69 ms | 3.54 ms | 684 / 726 ms | 198.0 KiB | 1.92 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `taut` | PASS | `████████░░` | 1.37x | 6.53 ms | 1.80 ms | 529 / 119 ms | 50.8 KiB | 1.84 MiB | `6583cf10576e82d4` |

<details>
<summary>Sub-benchmark breakdown: <code>minimal_cli</code> (Minimal CLI Binary Size, Build Speed & Cold-Start)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `cold_start` | ns/op ↓ | 4.57 ns/op | 4.42 ns/op | 4.42 ns/op | 6.18 ns/op | **4.40 ns/op** | 6.18 ns/op | 6.18 ns/op | 6.21 ns/op | 6.18 ns/op | 4.62 ns/op |

</details>

## Dimension: WebAssembly (Wasm32)

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Wasm Raw (↓) | Wasm Gzip (-9) (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `wasm_kernel` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 23.82 ms | 1.17 ms | 242 / 272 ms | 2.40 MiB | 724.0 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo` | **BUILD_FAIL** | - | - | - | - | 57 ms | - | - | llgo build failed: exit status 1 (llgo bu... |
| `wasm_kernel` | `llgo-o3` | **BUILD_FAIL** | - | - | - | - | 60 ms | - | - | llgo-o3 build failed: exit status 1 (llgo... |
| `wasm_kernel` | `marmot` | PASS | `█████████░` | **1.66x** | 14.39 ms | 1.59 ms | 1250 / 2137 ms | 677.7 KiB | 253.9 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 48 ms | - | - | tinygo build failed: exit status 1 (requi... |
| `wasm_kernel` | `rustc` | **BUILD_FAIL** | - | - | - | - | 48 ms | - | - | rustc build failed: exit status 1 (error[... |
| `wasm_kernel` | `zig` | PASS | `██████████` | **1.75x** | 13.59 ms | 0.13 ms | 1779 / 2317 ms | 1022.3 KiB | 312.6 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `taut` | **RUN_FAIL** | - | - | - | - | 6823 ms | - | - | exec wasm_kernel__taut.wasm: exit status ... |

<details>
<summary>Sub-benchmark breakdown: <code>wasm_kernel</code> (Wasm32 Compute Kernel (Sieve, Record Filter & FNV-1a))</summary>

| Subcase | Unit / Goal | `go` | `marmot` | `zig` |
|---|---|---:|---:|---:|
| `wasm_kernel` | ns/op ↓ | 10.94 ns/op | 10.74 ns/op | **8.97 ns/op** |

</details>

## Hardware ISA Audit Matrix (`arm64`, `llvm-objdump`)

| Rule | Benchmark | Feature | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `marmot` | `taut` |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `autovec-dot-f64` | `simd_autovec` | SIMD FP64 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.2d x1, fmla.2d x1, fmul.2d x4) | **PASS** (fadd.2d x1, fmla.2d x1, fmul.2d x4) | **PASS** (fmul.2d x16) | **PASS** (fmla.2d x2, fmul.2d x20) | **PASS** (fadd.2d x2, fmul.2d x18) | **PASS** (fadd.2d x3, fmul.2d x2) | - | MISSING | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-dot-f32` | `simd_autovec` | SIMD FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmul.4s x4) | **PASS** (fmul.4s x4) | **PASS** (fmul.4s x16) | **PASS** (fadd.4s x1, fmla.4s x1, fmul.4s x25) | **PASS** (fadd.4s x2, fmul.4s x21) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | MISSING | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-saxpy-f32` | `simd_autovec` | SIMD SAXPY FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x5) | **PASS** (fadd.4s x5, fmul.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | MISSING | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-sum-i32` | `simd_autovec` | SIMD Int32 Sum Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `autovec-ascii-upper` | `simd_autovec` | SIMD Byte Scan / ASCII Uppercase Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | FALLBACK (scalar/software fallback (0/1 hw ops)) | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x2, cmhi.16b x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-fma` | `hw_crypto_bits` | Hardware Fused Multiply-Add (FMA) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | - | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-bits-popcnt` | `hw_crypto_bits` | Hardware Bitmanip (POPCNT/CNT, CLZ/LZCNT, RBIT/TZCNT) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | MISSING | **PASS** (clz x2, cnt.8b x1, rbit x1) |
| `hw-crc32c` | `hw_crypto_bits` | Hardware CRC32C (Castagnoli) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cx x1) | **PASS** (crc32cb x8, crc32cx x1) | **PASS** (crc32cb x14, crc32cx x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-sha256` | `hw_crypto_bits` | Hardware SHA-256 | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | MISSING | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | - | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-aes-gcm` | `hw_crypto_bits` | Hardware AES / GCM | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | MISSING | MISSING | MISSING | **PASS** (aese x153, aesmc x130, pmull x50, pmull2 x12) | - | MISSING | MISSING |

