# LLGo Multi-Compiler Benchmark Scorecard

| Field | Value |
|---|---|
| **Timestamp (UTC)** | `2027-01-01T21:00:53Z` |
| **Platform** | `darwin/arm64` |
| **Host CPU** | Apple M4 Max |
| **Methodology** | Interleaved alternating runs=`3`, warmup=`1`, quick=`false` |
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
    x-axis ["go", "llgo", "llgo-o3", "gantry", "clang", "clang++", "carve", "rustc", "zig", "blood", "taut", "ichor", "grace"]
    y-axis "Speedup vs Go (x, higher is better)" 0 --> 2.00
    bar [1.00, 1.42, 1.39, 0.96, 1.76, 1.26, 0.77, 1.29, 1.08, 1.70, 0.58, 1.02, 1.40]
```

```mermaid
xychart-beta
    title "Median Stripped Binary Size in KiB (lower is better)"
    x-axis ["go", "llgo", "llgo-o3", "gantry", "clang", "clang++", "carve", "rustc", "zig", "blood", "taut", "ichor", "grace"]
    y-axis "Binary Size (KiB, lower is better)" 0 --> 3000
    bar [2276.5, 724.4, 756.7, 341.2, 33.0, 33.2, 50.2, 352.0, 344.5, 181.3, 99.9, 48.8, 49.0]
```

## Competitor Toolchain Matrix

| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go (x ↑) | Median Build Cold / Warm (ms ↓) | Median Stripped Size (↓) | Wasm |
|---|---|---|---|---:|---:|---:|---:|---|
| **Go (gc)** (`go`) | `go` | Go | `go version go1.27.4 darwin/arm64` | 15/15 | **1.00x** | 220 / 216 ms | 2.22 MiB | yes |
| **LLGo (-O2)** (`llgo`) | `go` | Go | `llgo version v1.2.0-pre.1.0.20270101194646-92a3cb2f53...` | 15/15 | **1.42x** | 1858 / 44 ms | 724.4 KiB | yes |
| **LLGo (-O3)** (`llgo-o3`) | `go` | Go | `llgo version v1.2.0-pre.1.0.20270101194646-92a3cb2f53...` | 15/15 | **1.39x** | 2093 / 51 ms | 756.7 KiB | yes |
| **Gantry (-O3)** (`gantry`) | `go` | Go | `gantry 0.1.0` | 11/14 | **0.96x** | 1336 / 129 ms | 341.2 KiB | no |
| **Marmot (MLIR)** (`marmot`) | `go` | Go | `marmot v0.2.0 (f1b09e418f6b, 2026-12-19)` | - | - | - | - | yes |
| **TinyGo** (`tinygo`) | `go` | Go | `tinygo version 0.39.0 darwin/arm64 (using go version ...` | - | - | - | - | yes |
| **GCCGo** (`gccgo`) | `go` | Go | **UNAVAILABLE** (Install GCC with Go frontend (e.g. apt instal...) | - | - | - | - | no |
| **Clang (C)** (`clang`) | `systems` | C | `Apple clang version 21.0.0 (clang-2100.3.34.2)` | 10/10 | **1.76x** | 64 / 68 ms | 33.0 KiB | no |
| **Clang++ (C++20)** (`clang++`) | `systems` | C++ | `Apple clang version 21.0.0 (clang-2100.3.34.2)` | 13/13 | **1.26x** | 459 / 447 ms | 33.2 KiB | no |
| **Carve (C++20)** (`carve`) | `systems` | C++ | `carve++ 0.1.0 (Taut + Kova native backend, target=arm...` | 7/13 | **0.77x** | 389 / 364 ms | 50.2 KiB | no |
| **Rust (rustc)** (`rustc`) | `systems` | Rust | `rustc 1.100.1 (20ddd0171 2026-11-25) (Homebrew)` | 13/14 | **1.29x** | 194 / 173 ms | 352.0 KiB | yes |
| **Zig** (`zig`) | `systems` | Zig | `0.16.0` | 13/13 | **1.08x** | 4658 / 4595 ms | 344.5 KiB | yes |
| **Blood** (`blood`) | `systems` | Blood | `blood 0.0.30 (#76630ce8, store vintage #0a10e4f8)` | 5/5 | **1.70x** | 260 / 235 ms | 181.3 KiB | yes |
| **Ichor** (`ichor`) | `verified` | Ichor | `ichor 0.13.0 (100% pure-ichor self-hosted, 0% LLVM, 0...` | 5/5 | **1.02x** | 17 / 16 ms | 48.8 KiB | no |
| **Grace** (`grace`) | `verified` | Grace | `grace 0.5.5 (self-hosted, x86-64, arm64, wasm32, dbm-...` | 5/5 | **1.40x** | 6 / 5 ms | 49.0 KiB | no |
| **Taut** (`taut`) | `verified` | Taut | `tautc 0.9.0-next (Pure-Taut Stage-3, D-90 zero-legacy)` | 8/8 | **0.58x** | 111 / 108 ms | 99.9 KiB | yes |
| **Kova (KIR)** (`kova`) | `verified` | KIR | `kova 1.3.4` | - | - | - | - | yes |
| **Mojo** (`mojo`) | `systems` | Mojo | **UNAVAILABLE** (Install Modular Mojo SDK (https://docs.modula...) | - | - | - | - | no |
| **Rattle** (`rattle`) | `systems` | Rattle | **UNAVAILABLE** (Install rattle toolchain into ~/.local/bin/ra...) | - | - | - | - | no |
| **PRPL** (`prpl`) | `verified` | PRPL | **UNAVAILABLE** (Install prpl toolchain into ~/.local/bin/prpl) | - | - | - | - | no |

## Dimension: Compute

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `binarytrees` | `go` | PASS | `██░░░░░░░░` | `1.00x (ref)` | 434.70 ms | 13.20 ms | 452 / 463 ms | 2.22 MiB | 16.86 MiB | `14985902` |
| `binarytrees` | `llgo` | PASS | `████░░░░░░` | **1.61x** | 269.68 ms | 19.48 ms | 1105 / 119 ms | 683.8 KiB | 11.66 MiB | `14985902` |
| `binarytrees` | `llgo-o3` | PASS | `████░░░░░░` | **1.52x** | 285.67 ms | 16.82 ms | 1074 / 103 ms | 716.1 KiB | 11.59 MiB | `14985902` |
| `binarytrees` | `gantry` | PASS | `███░░░░░░░` | 1.39x | 313.52 ms | 47.79 ms | 2327 / 268 ms | 341.2 KiB | 67.55 MiB | `14985902` |
| `binarytrees` | `clang` | PASS | `█████░░░░░` | **1.82x** | 238.30 ms | 66.55 ms | 142 / 99 ms | 32.9 KiB | 5.80 MiB | `14985902` |
| `binarytrees` | `clang++` | PASS | `████░░░░░░` | **1.55x** | 281.27 ms | 19.19 ms | 532 / 447 ms | 33.1 KiB | 5.80 MiB | `14985902` |
| `binarytrees` | `carve` | PASS | `█████░░░░░` | **1.83x** | 237.47 ms | 32.74 ms | 494 / 364 ms | 33.2 KiB | 9.48 MiB | `14985902` |
| `binarytrees` | `rustc` | PASS | `█████░░░░░` | **1.82x** | 239.42 ms | 13.53 ms | 272 / 215 ms | 352.0 KiB | 6.00 MiB | `14985902` |
| `binarytrees` | `zig` | PASS | `████░░░░░░` | **1.80x** | 241.08 ms | 13.24 ms | 9573 / 8717 ms | 344.4 KiB | 5.98 MiB | `14985902` |
| `binarytrees` | `ichor` | PASS | `██████░░░░` | **2.46x** | 176.50 ms | 8.05 ms | 19 / 17 ms | 48.8 KiB | 460.94 MiB | `14985902` |
| `binarytrees` | `grace` | PASS | `██████████` | **4.03x** | 107.97 ms | 3.15 ms | 10 / 10 ms | 49.0 KiB | 229.16 MiB | `14985902` |
| `json_gzip` | `go` | PASS | `█████████░` | `1.00x (ref)` | 21.47 ms | 1.16 ms | 454 / 855 ms | 3.67 MiB | 11.67 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo` | PASS | `██████████` | 1.15x | 18.68 ms | 0.48 ms | 5379 / 87 ms | 2.21 MiB | 9.27 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo-o3` | PASS | `██████████` | 1.14x | 18.78 ms | 0.09 ms | 5106 / 51 ms | 2.29 MiB | 9.30 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `gantry` | PASS | `████████░░` | 0.93x | 22.99 ms | 0.32 ms | 3940 / 144 ms | 783.2 KiB | 11.72 MiB | `49eab9ef112d6c85` |
| `nbody` | `go` | PASS | `██████████` | `1.00x (ref)` | 165.01 ms | 0.28 ms | 221 / 216 ms | 2.22 MiB | 4.50 MiB | `-0.169075164_...` |
| `nbody` | `llgo` | PASS | `██████████` | 1.04x | 159.14 ms | 0.72 ms | 527 / 44 ms | 683.8 KiB | 3.14 MiB | `-0.169075164_...` |
| `nbody` | `llgo-o3` | PASS | `███████░░░` | 0.76x | 218.19 ms | 0.89 ms | 477 / 40 ms | 716.1 KiB | 3.19 MiB | `-0.169075164_...` |
| `nbody` | `gantry` | PASS | `█████████░` | 0.92x | 179.52 ms | 0.67 ms | 1436 / 135 ms | 341.2 KiB | 2.36 MiB | `-0.169075164_...` |
| `nbody` | `clang` | PASS | `████████░░` | 0.84x | 196.90 ms | 1.44 ms | 74 / 73 ms | 32.9 KiB | 1.73 MiB | `-0.169075164_...` |
| `nbody` | `clang++` | PASS | `████████░░` | 0.83x | 197.74 ms | 0.51 ms | 441 / 439 ms | 32.9 KiB | 1.73 MiB | `-0.169075164_...` |
| `nbody` | `carve` | **BUILD_FAIL** | - | - | - | - | 185 ms | - | - | carve build failed: exit status 1 (carve:... |
| `nbody` | `rustc` | PASS | `█████████░` | 0.97x | 169.61 ms | 0.72 ms | 144 / 122 ms | 368.6 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `zig` | PASS | `██████████` | 0.99x | 166.17 ms | 0.16 ms | 4719 / 4767 ms | 360.6 KiB | 1.94 MiB | `-0.169075164_...` |
| `nbody` | `blood` | PASS | `█████████░` | 0.97x | 169.37 ms | 0.28 ms | 249 / 223 ms | 181.3 KiB | 1.89 MiB | `-0.169075164_...` |
| `nbody` | `taut` | PASS | `█████████░` | 0.91x | 180.96 ms | 1.03 ms | 96 / 91 ms | 99.9 KiB | 1.77 MiB | `-0.169075164_...` |
| `nbody` | `ichor` | PASS | `████░░░░░░` | 0.42x | 391.66 ms | 141.76 ms | 16 / 14 ms | 48.8 KiB | 1.75 MiB | `-0.169075164_...` |
| `nbody` | `grace` | PASS | `█████████░` | 0.95x | 173.14 ms | 57.59 ms | 6 / 5 ms | 49.0 KiB | 1.83 MiB | `-0.169075164_...` |
| `sieve_sort_map` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 65.58 ms | 0.45 ms | 293 / 275 ms | 2.22 MiB | 13.67 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo` | PASS | `████░░░░░░` | 1.04x | 63.06 ms | 0.39 ms | 1242 / 39 ms | 683.9 KiB | 10.94 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo-o3` | PASS | `████░░░░░░` | 1.05x | 62.54 ms | 0.57 ms | 578 / 41 ms | 716.1 KiB | 10.98 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `gantry` | PASS | `█████░░░░░` | 1.21x | 54.06 ms | 0.38 ms | 1359 / 124 ms | 341.2 KiB | 11.19 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang` | PASS | `████░░░░░░` | 1.01x | 64.99 ms | 0.33 ms | 58 / 58 ms | 33.0 KiB | 11.61 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang++` | PASS | `██████░░░░` | 1.43x | 45.74 ms | 0.34 ms | 459 / 457 ms | 33.7 KiB | 9.47 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `carve` | PASS | `█████░░░░░` | 1.19x | 55.23 ms | 0.51 ms | 482 / 477 ms | 50.3 KiB | 10.03 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `rustc` | PASS | `████████░░` | **1.81x** | 36.33 ms | 0.21 ms | 230 / 173 ms | 352.3 KiB | 7.97 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `zig` | PASS | `████░░░░░░` | 0.99x | 66.09 ms | 0.46 ms | 4658 / 4595 ms | 360.6 KiB | 7.95 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `blood` | PASS | `██████████` | **2.36x** | 27.82 ms | 0.28 ms | 321 / 291 ms | 197.5 KiB | 9.00 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `taut` | PASS | `█░░░░░░░░░` | 0.02x | 4100.86 ms | 22.59 ms | 115 / 111 ms | 133.3 KiB | 29.41 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `ichor` | PASS | `██████░░░░` | 1.39x | 47.27 ms | 1.43 ms | 17 / 16 ms | 64.9 KiB | 11.41 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `grace` | PASS | `██████░░░░` | **1.51x** | 43.43 ms | 1.23 ms | 6 / 5 ms | 65.2 KiB | 7.66 MiB | `730670ab7f3fdbb8` |
| `spectralnorm` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 83.80 ms | 0.34 ms | 200 / 182 ms | 2.22 MiB | 4.70 MiB | `1.274224151` |
| `spectralnorm` | `llgo` | PASS | `████████░░` | 1.07x | 78.25 ms | 0.49 ms | 140 / 38 ms | 683.9 KiB | 3.19 MiB | `1.274224151` |
| `spectralnorm` | `llgo-o3` | PASS | `███████░░░` | 1.06x | 79.37 ms | 0.33 ms | 115 / 38 ms | 716.2 KiB | 3.23 MiB | `1.274224151` |
| `spectralnorm` | `gantry` | PASS | `██████████` | 1.35x | 61.91 ms | 0.16 ms | 1336 / 121 ms | 341.2 KiB | 2.44 MiB | `1.274224151` |
| `spectralnorm` | `clang` | PASS | `█████████░` | 1.21x | 69.00 ms | 0.11 ms | 59 / 60 ms | 33.0 KiB | 1.80 MiB | `1.274224151` |
| `spectralnorm` | `clang++` | PASS | `█████████░` | 1.22x | 68.86 ms | 0.15 ms | 406 / 404 ms | 33.2 KiB | 1.80 MiB | `1.274224151` |
| `spectralnorm` | `carve` | PASS | `█████████░` | 1.23x | 68.05 ms | 0.24 ms | 258 / 251 ms | 50.3 KiB | 9.52 MiB | `1.274224151` |
| `spectralnorm` | `rustc` | PASS | `██████████` | 1.39x | 60.13 ms | 0.16 ms | 119 / 114 ms | 368.6 KiB | 2.00 MiB | `1.274224151` |
| `spectralnorm` | `zig` | PASS | `██████████` | 1.40x | 60.05 ms | 0.09 ms | 4363 / 4175 ms | 360.6 KiB | 1.97 MiB | `1.274224151` |
| `spectralnorm` | `blood` | PASS | `██████████` | 1.40x | 59.81 ms | 0.15 ms | 223 / 219 ms | 181.5 KiB | 1.95 MiB | `1.274224151` |
| `spectralnorm` | `taut` | PASS | `██████████` | 1.42x | 59.07 ms | 0.60 ms | 85 / 83 ms | 99.9 KiB | 1.84 MiB | `1.274224151` |
| `spectralnorm` | `ichor` | PASS | `████████░░` | 1.07x | 78.64 ms | 0.15 ms | 14 / 14 ms | 48.8 KiB | 1.81 MiB | `1.274224151` |
| `spectralnorm` | `grace` | PASS | `██████████` | 1.42x | 59.16 ms | 0.29 ms | 5 / 4 ms | 49.0 KiB | 1.95 MiB | `1.274224151` |

<details>
<summary>Sub-benchmark breakdown: <code>binarytrees</code> (Binary Trees Allocation & GC Stress)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `binarytrees` | ns/op ↓ | 27.06 ns/op | 17.48 ns/op | 18.68 ns/op | 20.46 ns/op | 14.34 ns/op | 18.01 ns/op | 14.92 ns/op | 15.40 ns/op | 15.61 ns/op | 10.65 ns/op | **6.57 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>json_gzip</code> (Stdlib encoding/json + compress/gzip Round-Trip)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` |
|---|---|---:|---:|---:|---:|
| `json_gzip` | us/op ↓ | 1052.43 us/op | 906.93 us/op | **900.71 us/op** | 1199.25 us/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>nbody</code> (N-Body Orbital Simulation (FP64))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `nbody` | ns/op ↓ | 32.23 ns/op | **31.21 ns/op** | 43.00 ns/op | 35.33 ns/op | 38.83 ns/op | 38.95 ns/op | 33.30 ns/op | 32.57 ns/op | 33.21 ns/op | 35.59 ns/op | 77.72 ns/op | 34.03 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sieve_sort_map</code> (Sieve, In-Place Sort & Native HashMap Lookup)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `sieve` | ns/op ↓ | 1.88 ns/op | 2.23 ns/op | 2.25 ns/op | 1.92 ns/op | 2.09 ns/op | 2.08 ns/op | 2.52 ns/op | 2.10 ns/op | 2.24 ns/op | 2.09 ns/op | 2.70 ns/op | **1.86 ns/op** | 2.29 ns/op |
| `sort_i64` | ns/op ↓ | 55.72 ns/op | 50.65 ns/op | 49.47 ns/op | 53.31 ns/op | 71.22 ns/op | 16.06 ns/op | 21.05 ns/op | 9.72 ns/op | 62.33 ns/op | **5.96 ns/op** | 49.88 ns/op | 17.66 ns/op | 7.63 ns/op |
| `hashmap_lookup` | ns/op or us/op ↓ | 22.87 ns/op | 21.82 ns/op | 21.89 ns/op | 13.94 ns/op | 15.49 ns/op | 22.97 ns/op | 23.94 ns/op | 16.85 ns/op | 19.66 ns/op | **11.31 ns/op** | 3.69 us/op | 24.26 ns/op | 24.01 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>spectralnorm</code> (Spectral Norm Eigenvalue Iteration)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `spectralnorm` | ns/op ↓ | 0.89 ns/op | 0.83 ns/op | 0.85 ns/op | 0.65 ns/op | 0.74 ns/op | 0.73 ns/op | 0.68 ns/op | 0.64 ns/op | 0.63 ns/op | 0.63 ns/op | **0.62 ns/op** | 0.84 ns/op | 0.63 ns/op |

</details>

## Dimension: Call Dispatch

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `call_dispatch` | `go` | PASS | `████████░░` | `1.00x (ref)` | 308.40 ms | 1.63 ms | 200 / 179 ms | 2.30 MiB | 10.30 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo` | PASS | `████████░░` | 1.08x | 285.20 ms | 2.02 ms | 2063 / 40 ms | 910.3 KiB | 7.81 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo-o3` | PASS | `████████░░` | 1.07x | 288.18 ms | 0.93 ms | 2254 / 39 ms | 958.6 KiB | 7.86 MiB | `28ed7b437019a453` |
| `call_dispatch` | `gantry` | PASS | `██████░░░░` | 0.77x | 402.99 ms | 5.78 ms | 1213 / 117 ms | 358.0 KiB | 3.59 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang` | PASS | `█████████░` | 1.23x | 250.93 ms | 0.48 ms | 54 / 54 ms | 49.2 KiB | 1.80 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang++` | PASS | `██████████` | 1.30x | 237.79 ms | 3.98 ms | 473 / 459 ms | 50.9 KiB | 1.78 MiB | `28ed7b437019a453` |
| `call_dispatch` | `carve` | **BUILD_FAIL** | - | - | - | - | 1596 ms | - | - | carve build failed: exit status 1 (/opt/h... |
| `call_dispatch` | `rustc` | PASS | `██████████` | 1.26x | 244.57 ms | 5.22 ms | 118 / 116 ms | 351.3 KiB | 2.00 MiB | `28ed7b437019a453` |
| `call_dispatch` | `zig` | PASS | `██████████` | 1.24x | 248.54 ms | 7.85 ms | 4229 / 5063 ms | 344.5 KiB | 1.97 MiB | `28ed7b437019a453` |

<details>
<summary>Sub-benchmark breakdown: <code>call_dispatch</code> (Callable Dispatch Overhead)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `direct` | ns/op ↓ | 1.48 ns/op | **1.28 ns/op** | 1.28 ns/op | 2.85 ns/op | 1.29 ns/op | 1.28 ns/op | 1.29 ns/op | 1.37 ns/op |
| `func_ptr` | ns/op ↓ | 1.40 ns/op | 1.29 ns/op | **1.28 ns/op** | 2.31 ns/op | 1.29 ns/op | 1.29 ns/op | 1.30 ns/op | 1.46 ns/op |
| `closure_nonescape` | ns/op ↓ | 1.67 ns/op | 1.55 ns/op | 1.55 ns/op | 1.29 ns/op | 1.29 ns/op | **1.03 ns/op** | 1.55 ns/op | 1.29 ns/op |
| `closure_escape` | ns/op ↓ | 1.70 ns/op | 1.56 ns/op | 1.54 ns/op | 2.85 ns/op | 1.28 ns/op | **1.05 ns/op** | 1.29 ns/op | 1.29 ns/op |
| `iface_mono` | ns/op ↓ | 1.40 ns/op | 1.29 ns/op | 1.29 ns/op | 1.31 ns/op | 1.28 ns/op | **1.28 ns/op** | 1.29 ns/op | 1.29 ns/op |
| `iface_mega` | ns/op ↓ | 6.39 ns/op | 6.00 ns/op | 6.10 ns/op | 8.62 ns/op | 5.95 ns/op | 5.64 ns/op | **5.38 ns/op** | 5.53 ns/op |
| `reflect_call` | ns/op ↓ | 112.73 ns/op | 113.38 ns/op | 112.80 ns/op | **65.83 ns/op** | - | - | - | - |

</details>

## Dimension: C FFI Interop

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `cffi_overhead` | `go` | PASS | `█░░░░░░░░░` | `1.00x (ref)` | 279.52 ms | 21.31 ms | 823 / 421 ms | 2.31 MiB | 4.53 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo` | PASS | `███████░░░` | **6.64x** | 42.09 ms | 2.67 ms | 2367 / 54 ms | 764.9 KiB | 3.22 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo-o3` | PASS | `███████░░░` | **6.00x** | 46.61 ms | 18.56 ms | 3610 / 81 ms | 797.2 KiB | 3.27 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `gantry` | **BUILD_FAIL** | - | - | - | - | 108 ms | - | - | gantry build failed: exit status 1 (ERROR... |
| `cffi_overhead` | `clang` | PASS | `██████████` | **8.91x** | 31.38 ms | 16.78 ms | 108 / 101 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `clang++` | PASS | `████████░░` | **7.40x** | 37.78 ms | 26.41 ms | 1060 / 923 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `carve` | **BUILD_FAIL** | - | - | - | - | 2509 ms | - | - | carve build failed: exit status 1 (carve:... |
| `cffi_overhead` | `rustc` | PASS | `████████░░` | **7.30x** | 38.27 ms | 11.59 ms | 220 / 189 ms | 351.6 KiB | 1.92 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `zig` | PASS | `██████████` | **9.10x** | 30.73 ms | 2.52 ms | 9084 / 9355 ms | 344.5 KiB | 1.92 MiB | `105ffa5615529c30` |

<details>
<summary>Sub-benchmark breakdown: <code>cffi_overhead</code> (C Interop & Callback Reentrancy Cost)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `cffi_noop` | ns/op ↓ | 20.08 ns/op | 1.68 ns/op | 1.87 ns/op | **0.97 ns/op** | 2.03 ns/op | 1.97 ns/op | 1.62 ns/op |
| `cffi_scalars` | ns/op ↓ | 27.20 ns/op | 2.06 ns/op | 1.94 ns/op | 1.30 ns/op | **1.29 ns/op** | 1.38 ns/op | 1.29 ns/op |
| `cffi_struct_slice` | ns/op ↓ | 104.06 ns/op | **63.51 ns/op** | 64.07 ns/op | 65.72 ns/op | 72.49 ns/op | 66.37 ns/op | 63.61 ns/op |
| `cffi_callback_reentry` | ns/op ↓ | 69.55 ns/op | 14.26 ns/op | 15.20 ns/op | **1.94 ns/op** | 1.96 ns/op | 1.94 ns/op | 2.10 ns/op |

</details>

## Dimension: Concurrency & Net

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `chan_pingpong` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 170.92 ms | 8.01 ms | 186 / 179 ms | 2.22 MiB | 7.25 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo` | PASS | `██████████` | **1.60x** | 106.60 ms | 2.93 ms | 2084 / 38 ms | 781.0 KiB | 5.27 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo-o3` | PASS | `██████████` | **1.62x** | 105.38 ms | 2.13 ms | 2143 / 39 ms | 829.4 KiB | 5.58 MiB | `0000009520e10c10` |
| `chan_pingpong` | `gantry` | PASS | `█████████░` | 1.40x | 121.87 ms | 3.78 ms | 1333 / 129 ms | 375.5 KiB | 3.81 MiB | `0000009520e10c10` |
| `chan_pingpong` | `clang++` | PASS | `█░░░░░░░░░` | 0.05x | 3440.97 ms | 296.44 ms | 505 / 503 ms | 35.3 KiB | 2.95 MiB | `0000009520e10c10` |
| `chan_pingpong` | `carve` | **RUN_FAIL** | - | - | - | - | 406 ms | - | - | exec chan_pingpong__carve: signal: killed... |
| `chan_pingpong` | `rustc` | PASS | `█░░░░░░░░░` | 0.07x | 2564.01 ms | 201.64 ms | 279 / 230 ms | 419.0 KiB | 3.36 MiB | `0000009520e10c10` |
| `chan_pingpong` | `zig` | PASS | `█░░░░░░░░░` | 0.07x | 2558.62 ms | 129.60 ms | 4440 / 4729 ms | 344.5 KiB | 3.27 MiB | `0000009520e10c10` |
| `http_server` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 204.46 ms | 15.72 ms | 559 / 330 ms | 9.09 MiB | 22.44 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo` | PASS | `███████░░░` | 1.41x | 145.32 ms | 8.81 ms | 7769 / 78 ms | 6.70 MiB | 33.75 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo-o3` | PASS | `███████░░░` | 1.27x | 160.50 ms | 13.61 ms | 7764 / 81 ms | 6.88 MiB | 30.45 MiB | `7175e9adfcd7c...` |
| `http_server` | `gantry` | **BUILD_FAIL** | - | - | - | - | 24905 ms | - | - | gantry build failed: exit status 1 (KOVA ... |
| `http_server` | `clang++` | PASS | `██████████` | **1.89x** | 108.37 ms | 19.65 ms | 669 / 652 ms | 52.8 KiB | 2.91 MiB | `7175e9adfcd7c...` |
| `http_server` | `carve` | **BUILD_FAIL** | - | - | - | - | 3427 ms | - | - | carve build failed: exit status 1 (/Libra... |
| `http_server` | `rustc` | PASS | `██████████` | **1.79x** | 113.91 ms | 7.46 ms | 464 / 387 ms | 453.4 KiB | 3.47 MiB | `7175e9adfcd7c...` |
| `sharded_kv` | `go` | PASS | `████████░░` | `1.00x (ref)` | 68.81 ms | 5.99 ms | 193 / 173 ms | 2.25 MiB | 7.44 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo` | PASS | `████████░░` | 1.01x | 68.32 ms | 5.70 ms | 1858 / 39 ms | 764.9 KiB | 6.72 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo-o3` | PASS | `█████████░` | 1.06x | 64.96 ms | 1.74 ms | 2093 / 97 ms | 813.2 KiB | 6.73 MiB | `370332447e05be85` |
| `sharded_kv` | `gantry` | **BUILD_FAIL** | - | - | - | - | 1466 ms | - | - | gantry build failed: exit status 1 (KOVA ... |
| `sharded_kv` | `clang++` | PASS | `██████░░░░` | 0.74x | 92.83 ms | 11.24 ms | 651 / 597 ms | 35.0 KiB | 3.77 MiB | `370332447e05be85` |
| `sharded_kv` | `carve` | **BUILD_FAIL** | - | - | - | - | 412 ms | - | - | carve build failed: exit status 1 (carve:... |
| `sharded_kv` | `rustc` | PASS | `███████░░░` | 0.81x | 84.64 ms | 5.21 ms | 194 / 198 ms | 386.7 KiB | 5.16 MiB | `370332447e05be85` |
| `sharded_kv` | `zig` | PASS | `██████████` | 1.19x | 57.76 ms | 2.10 ms | 5164 / 4444 ms | 344.5 KiB | 5.06 MiB | `370332447e05be85` |

<details>
<summary>Sub-benchmark breakdown: <code>chan_pingpong</code> (Channels, Goroutine Fan-Out & Lock Contention)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `chan_unbuf_p1` | ns/op or us/op ↓ | 155.40 ns/op | **55.21 ns/op** | 55.58 ns/op | 101.78 ns/op | 5.18 us/op | 3.69 us/op | 3.81 us/op |
| `chan_unbuf_pn` | ns/op or us/op ↓ | 172.01 ns/op | **60.47 ns/op** | 61.29 ns/op | 100.73 ns/op | 5.80 us/op | 3.64 us/op | 4.02 us/op |
| `chan_buf64_pn` | ns/op or us/op ↓ | 170.29 ns/op | 62.95 ns/op | 59.64 ns/op | **45.28 ns/op** | 4.38 us/op | 4.08 us/op | 3.96 us/op |
| `goroutine_fanout` | ns/op or us/op ↓ | **256.39 ns/op** | 298.22 ns/op | 326.82 ns/op | 2.14 us/op | 8.99 us/op | 9.47 us/op | 9.24 us/op |
| `mutex_atomic_contention` | ns/op ↓ | 99.84 ns/op | 97.75 ns/op | 94.26 ns/op | 42.75 ns/op | 21.16 ns/op | 21.15 ns/op | **8.80 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>http_server</code> (Loopback net/http Plaintext & JSON Server)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang++` | `rustc` |
|---|---|---:|---:|---:|---:|---:|
| `http_plaintext` | qps ↑ (p99 us ↓) | 64468 qps (p99=1276us) | 97898 qps (p99=709us) | 96459 qps (p99=808us) | **122908 qps (p99=207us)** | 114097 qps (p99=181us) |
| `http_json` | qps ↑ (p99 us ↓) | 70370 qps (p99=1146us) | 88910 qps (p99=1169us) | 99595 qps (p99=1211us) | **122112 qps (p99=203us)** | 116853 qps (p99=195us) |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sharded_kv</code> (64-Shard Concurrent Key-Value Store)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|
| `sharded_kv` | ns/op ↓ | 20.15 ns/op | 20.10 ns/op | 18.95 ns/op | 27.79 ns/op | 25.26 ns/op | **16.82 ns/op** |

</details>

## Dimension: ISA / SIMD / AI

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `hw_crypto_bits` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 52.23 ms | 0.75 ms | 203 / 182 ms | 2.53 MiB | 5.02 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo` | PASS | `███████░░░` | 1.08x | 48.44 ms | 0.36 ms | 2369 / 46 ms | 862.1 KiB | 3.61 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo-o3` | PASS | `███████░░░` | 1.08x | 48.19 ms | 0.19 ms | 2194 / 52 ms | 910.5 KiB | 3.64 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `gantry` | PASS | `█░░░░░░░░░` | 0.13x | 388.37 ms | 12.15 ms | 2673 / 129 ms | 765.6 KiB | 3.48 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang` | PASS | `██████████` | 1.44x | 36.20 ms | 14.05 ms | 63 / 59 ms | 32.9 KiB | 1.89 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang++` | PASS | `██████████` | 1.46x | 35.87 ms | 190.21 ms | 412 / 431 ms | 33.1 KiB | 1.89 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `carve` | PASS | `█░░░░░░░░░` | 0.20x | 266.73 ms | 23.67 ms | 427 / 434 ms | 50.2 KiB | 9.52 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `rustc` | PASS | `████░░░░░░` | 0.53x | 98.99 ms | 2.55 ms | 215 / 182 ms | 351.4 KiB | 2.16 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `zig` | PASS | `████░░░░░░` | 0.53x | 98.80 ms | 0.62 ms | 4798 / 4150 ms | 360.6 KiB | 2.20 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `taut` | PASS | `██░░░░░░░░` | 0.30x | 175.85 ms | 2.18 ms | 107 / 106 ms | 100.3 KiB | 2.45 MiB | `1dfde8833151c5ad` |
| `simd_autovec` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 164.08 ms | 0.34 ms | 194 / 169 ms | 2.22 MiB | 5.53 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo` | PASS | `████████░░` | **2.61x** | 62.97 ms | 0.27 ms | 463 / 40 ms | 683.8 KiB | 4.09 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo-o3` | PASS | `████████░░` | **2.62x** | 62.67 ms | 0.57 ms | 412 / 39 ms | 716.1 KiB | 4.16 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `gantry` | PASS | `█████░░░░░` | **1.66x** | 98.64 ms | 1.63 ms | 1117 / 123 ms | 341.0 KiB | 3.36 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang` | PASS | `██████████` | **3.09x** | 53.13 ms | 0.67 ms | 65 / 64 ms | 32.9 KiB | 2.73 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang++` | PASS | `██████████` | **3.06x** | 53.57 ms | 0.39 ms | 435 / 434 ms | 33.2 KiB | 2.72 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `carve` | PASS | `█████░░░░░` | 1.42x | 115.25 ms | 3.02 ms | 389 / 408 ms | 50.2 KiB | 9.52 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `rustc` | PASS | `████████░░` | **2.41x** | 68.02 ms | 0.29 ms | 145 / 142 ms | 351.4 KiB | 2.92 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `zig` | PASS | `████░░░░░░` | 1.15x | 142.31 ms | 2.78 ms | 4364 / 4358 ms | 344.4 KiB | 2.89 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `taut` | PASS | `███░░░░░░░` | 1.03x | 159.80 ms | 3.95 ms | 104 / 103 ms | 99.7 KiB | 6.50 MiB | `02627fca9c4ad234` |
| `thinmatmul_ai` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 99.33 ms | 3.40 ms | 194 / 174 ms | 2.22 MiB | 8.53 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo` | PASS | `██████░░░░` | **2.48x** | 39.97 ms | 1.23 ms | 207 / 38 ms | 683.9 KiB | 6.45 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo-o3` | PASS | `██████░░░░` | **2.49x** | 39.88 ms | 0.56 ms | 187 / 40 ms | 716.1 KiB | 6.53 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `gantry` | PASS | `████░░░░░░` | 1.40x | 70.87 ms | 0.99 ms | 1214 / 124 ms | 341.0 KiB | 5.69 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang` | PASS | `██████████` | **3.88x** | 25.61 ms | 0.46 ms | 82 / 81 ms | 33.0 KiB | 5.00 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang++` | PASS | `██████████` | **3.73x** | 26.63 ms | 0.26 ms | 416 / 413 ms | 33.2 KiB | 5.00 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `carve` | PASS | `██░░░░░░░░` | 0.82x | 121.11 ms | 0.27 ms | 266 / 267 ms | 50.3 KiB | 9.52 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `rustc` | PASS | `█████████░` | **3.67x** | 27.03 ms | 0.46 ms | 161 / 160 ms | 352.0 KiB | 5.20 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `zig` | PASS | `████░░░░░░` | 1.44x | 68.96 ms | 10.10 ms | 4147 / 4148 ms | 344.5 KiB | 5.17 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `blood` | PASS | `████████░░` | **3.10x** | 31.99 ms | 29.34 ms | 260 / 235 ms | 181.3 KiB | 4.64 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `taut` | PASS | `███░░░░░░░` | 1.00x | 99.38 ms | 4.63 ms | 117 / 117 ms | 100.1 KiB | 8.56 MiB | `cee18de387890440` |

<details>
<summary>Sub-benchmark breakdown: <code>hw_crypto_bits</code> (Hardware FMA, Bitmanip, CRC32C, SHA-256 & AES-GCM)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `fma_f64` | ns/op ↓ | 1.32 ns/op | 1.34 ns/op | 1.35 ns/op | 1.43 ns/op | **1.32 ns/op** | 1.35 ns/op | 1.33 ns/op | 1.34 ns/op | 1.34 ns/op | 1.33 ns/op |
| `bits_ops` | ns/op ↓ | 5.46 ns/op | 4.75 ns/op | 4.74 ns/op | 5.00 ns/op | 4.82 ns/op | 4.76 ns/op | 5.51 ns/op | 4.77 ns/op | **4.72 ns/op** | 5.00 ns/op |
| `crc32c` | ns/op ↓ | 0.10 ns/op | **0.10 ns/op** | 0.10 ns/op | 0.35 ns/op | 0.10 ns/op | 0.10 ns/op | 8.66 ns/op | 0.10 ns/op | 1.92 ns/op | 1.91 ns/op |
| `sha256` | ns/op ↓ | 0.34 ns/op | **0.34 ns/op** | 0.34 ns/op | 1.94 ns/op | - | - | - | 2.34 ns/op | 0.34 ns/op | 3.49 ns/op |
| `aes_gcm` | ns/op ↓ | 0.13 ns/op | 0.12 ns/op | **0.12 ns/op** | 11.14 ns/op | - | - | - | - | 0.22 ns/op | - |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>simd_autovec</code> (Pure-Scalar SIMD Auto-Vectorization)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `dot_f64` | ns/op ↓ | 0.24 ns/op | 0.23 ns/op | 0.23 ns/op | 0.19 ns/op | 0.26 ns/op | 0.26 ns/op | 0.22 ns/op | 0.31 ns/op | **0.18 ns/op** | 0.19 ns/op |
| `dot_f32` | ns/op ↓ | 0.24 ns/op | 0.23 ns/op | 0.22 ns/op | 0.19 ns/op | 0.19 ns/op | 0.19 ns/op | 0.58 ns/op | 0.22 ns/op | 0.18 ns/op | **0.18 ns/op** |
| `saxpy_f32` | ns/op ↓ | 0.26 ns/op | 0.05 ns/op | 0.05 ns/op | 0.05 ns/op | 0.05 ns/op | 0.05 ns/op | 0.32 ns/op | 0.05 ns/op | 0.29 ns/op | **0.05 ns/op** |
| `sum_i32` | ns/op ↓ | 0.26 ns/op | 0.04 ns/op | 0.04 ns/op | **0.04 ns/op** | 0.04 ns/op | 0.04 ns/op | 0.04 ns/op | 0.04 ns/op | 0.26 ns/op | 0.17 ns/op |
| `ascii_upper` | ns/op ↓ | 0.43 ns/op | 0.14 ns/op | 0.14 ns/op | 0.45 ns/op | 0.07 ns/op | **0.07 ns/op** | 0.31 ns/op | 0.14 ns/op | 0.31 ns/op | 0.61 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>thinmatmul_ai</code> (AI/SIMD ThinMatmul FP32 GEMM, Squared ReLU & Softmax)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `gemm_f32` | ns/op ↓ | 0.14 ns/op | 0.04 ns/op | 0.04 ns/op | 0.04 ns/op | **0.03 ns/op** | 0.04 ns/op | 0.16 ns/op | 0.04 ns/op | 0.14 ns/op | 0.05 ns/op | 0.16 ns/op |
| `relu2_gate` | ns/op ↓ | 0.46 ns/op | 0.07 ns/op | 0.07 ns/op | 0.52 ns/op | 0.07 ns/op | **0.07 ns/op** | 0.70 ns/op | 0.07 ns/op | 0.27 ns/op | 0.07 ns/op | 0.47 ns/op |
| `softmax_rows` | ns/op ↓ | 5.21 ns/op | 4.10 ns/op | 4.11 ns/op | 4.45 ns/op | 1.72 ns/op | 1.70 ns/op | 4.53 ns/op | **1.70 ns/op** | 2.09 ns/op | 2.27 ns/op | 3.39 ns/op |

</details>

## Dimension: Toolchain & Footprint

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `minimal_cli` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 6.65 ms | 0.92 ms | 220 / 375 ms | 2.22 MiB | 4.56 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo` | PASS | `██████████` | **1.52x** | 4.36 ms | 1.02 ms | 177 / 109 ms | 667.7 KiB | 3.12 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo-o3` | PASS | `██████░░░░` | 0.91x | 7.34 ms | 0.03 ms | 150 / 54 ms | 716.1 KiB | 3.30 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `gantry` | PASS | `███████░░░` | 1.00x | 6.65 ms | 0.70 ms | 132 / 137 ms | 341.2 KiB | 2.33 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang` | PASS | `█████░░░░░` | 0.78x | 8.49 ms | 2.68 ms | 64 / 81 ms | 32.8 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang++` | PASS | `█████░░░░░` | 0.83x | 8.04 ms | 5.32 ms | 434 / 384 ms | 32.9 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `carve` | PASS | `██░░░░░░░░` | 0.26x | 25.96 ms | 9.09 ms | 187 / 188 ms | 33.0 KiB | 9.48 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `rustc` | PASS | `██████████` | 1.45x | 4.58 ms | 1.79 ms | 97 / 124 ms | 351.9 KiB | 1.94 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `zig` | PASS | `██████░░░░` | 0.94x | 7.06 ms | 2.18 ms | 4718 / 8625 ms | 344.5 KiB | 1.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `blood` | PASS | `█████████░` | 1.41x | 4.71 ms | 2.87 ms | 356 / 342 ms | 165.1 KiB | 1.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `taut` | PASS | `████████░░` | 1.28x | 5.22 ms | 15.40 ms | 230 / 169 ms | 83.6 KiB | 1.78 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `ichor` | PASS | `█████░░░░░` | 0.73x | 9.08 ms | 8.94 ms | 30 / 17 ms | 48.8 KiB | 1.77 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `grace` | PASS | `████░░░░░░` | 0.64x | 10.33 ms | 7.54 ms | 11 / 13 ms | 49.0 KiB | 1.83 MiB | `6583cf10576e82d4` |

<details>
<summary>Sub-benchmark breakdown: <code>minimal_cli</code> (Minimal CLI Binary Size, Build Speed & Cold-Start)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `cold_start` | ns/op ↓ | 6.41 ns/op | 4.42 ns/op | 6.21 ns/op | 7.10 ns/op | 6.80 ns/op | 4.26 ns/op | 4.26 ns/op | 4.42 ns/op | 4.42 ns/op | 4.18 ns/op | **4.10 ns/op** | 6.40 ns/op | 4.40 ns/op |

</details>

## Dimension: WebAssembly (Wasm32)

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Wasm Raw (↓) | Wasm Gzip (-9) (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `wasm_kernel` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 21.34 ms | 5.35 ms | 399 / 331 ms | 2.40 MiB | 724.0 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo` | PASS | `███░░░░░░░` | 0.53x | 40.39 ms | 32.40 ms | 3299 / 67 ms | 519.4 KiB | 190.1 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo-o3` | PASS | `██████░░░░` | 1.05x | 20.41 ms | 6.30 ms | 2683 / 81 ms | 536.6 KiB | 193.9 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `rustc` | **BUILD_FAIL** | - | - | - | - | 45 ms | - | - | rustc build failed: exit status 1 (error[... |
| `wasm_kernel` | `zig` | PASS | `█████████░` | 1.49x | 14.33 ms | 16.15 ms | 1529 / 1650 ms | 1022.3 KiB | 312.6 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `taut` | PASS | `██████████` | **1.62x** | 13.16 ms | 50.47 ms | 212 / 205 ms | 40.5 KiB | 19.0 KiB | `f98b260ace97b39f` |

<details>
<summary>Sub-benchmark breakdown: <code>wasm_kernel</code> (Wasm32 Compute Kernel (Sieve, Record Filter & FNV-1a))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|
| `wasm_kernel` | ns/op ↓ | 10.54 ns/op | 8.90 ns/op | 9.15 ns/op | **8.65 ns/op** | 10.47 ns/op |

</details>

## Hardware ISA Audit Matrix (`arm64`, `llvm-objdump`)

| Rule | Benchmark | Feature | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `gantry` | `grace` | `ichor` | `taut` |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `autovec-dot-f64` | `simd_autovec` | SIMD FP64 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmul.2d x4) | **PASS** (fmul.2d x4) | **PASS** (fmul.2d x8) | **PASS** (fmul.2d x12) | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.2d x2, fmul.2d x18) | **PASS** (fadd.2d x3, fmul.2d x2) | - | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-dot-f32` | `simd_autovec` | SIMD FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.4s x1, fmla.4s x1, fmul.4s x5) | **PASS** (fadd.4s x1, fmla.4s x1, fmul.4s x5) | **PASS** (fmul.4s x8) | **PASS** (fmla.4s x1, fmul.4s x13) | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.4s x2, fmul.4s x21) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-saxpy-f32` | `simd_autovec` | SIMD SAXPY FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.4s x5, fmul.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | **PASS** (fadd.4s x5, fmul.4s x5) | - | - | **PASS** (fadd.4s x5, fmul.4s x5) |
| `autovec-sum-i32` | `simd_autovec` | SIMD Int32 Sum Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | **PASS** (add.4s x8, addv.4s x1) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `autovec-ascii-upper` | `simd_autovec` | SIMD Byte Scan / ASCII Uppercase Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x4, cmhi.16b x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x2, cmhi.16b x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-fma` | `hw_crypto_bits` | Hardware Fused Multiply-Add (FMA) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x2) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | - | **PASS** (fmadd x1) | - | - | **PASS** (fmadd x2) |
| `hw-bits-popcnt` | `hw_crypto_bits` | Hardware Bitmanip (POPCNT/CNT, CLZ/LZCNT, RBIT/TZCNT) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | - | **PASS** (clz x2, cnt.8b x1, rbit x1) |
| `hw-crc32c` | `hw_crypto_bits` | Hardware CRC32C (Castagnoli) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cx x1) | **PASS** (crc32cb x8, crc32cx x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (crc32cb x14, crc32cx x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-sha256` | `hw_crypto_bits` | Hardware SHA-256 | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | MISSING | MISSING | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-aes-gcm` | `hw_crypto_bits` | Hardware AES / GCM | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | MISSING | MISSING | MISSING | MISSING | **PASS** (aese x153, aesmc x130, pmull x50, pmull2 x12) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | MISSING |

