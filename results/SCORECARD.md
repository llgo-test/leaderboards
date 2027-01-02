# LLGo Multi-Compiler Benchmark Scorecard

| Field | Value |
|---|---|
| **Timestamp (UTC)** | `2027-01-02T16:20:59Z` |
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
    bar [1.00, 1.44, 1.38, 0.62, 1.69, 1.24, 0.73, 1.19, 1.04, 1.66, 1.03, 1.05, 1.37]
```

```mermaid
xychart-beta
    title "Median Stripped Binary Size in KiB (lower is better)"
    x-axis ["go", "llgo", "llgo-o3", "gantry", "clang", "clang++", "carve", "rustc", "zig", "blood", "taut", "ichor", "grace"]
    y-axis "Binary Size (KiB, lower is better)" 0 --> 3000
    bar [2276.5, 708.2, 764.6, 341.3, 33.0, 33.2, 50.2, 352.0, 344.5, 181.3, 100.0, 48.8, 49.2]
```

## Competitor Toolchain Matrix

| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go (x ↑) | Median Build Cold / Warm (ms ↓) | Median Stripped Size (↓) | Wasm |
|---|---|---|---|---:|---:|---:|---:|---|
| **Go (gc)** (`go`) | `go` | Go | `go version go1.27.4 darwin/arm64` | 15/15 | **1.00x** | 148 / 144 ms | 2.22 MiB | yes |
| **LLGo (-O2)** (`llgo`) | `go` | Go | `llgo version v1.2.0-pre.1.0.20270102154238-e19301dd41...` | 15/15 | **1.44x** | 1627 / 35 ms | 708.2 KiB | yes |
| **LLGo (-O3)** (`llgo-o3`) | `go` | Go | `llgo version v1.2.0-pre.1.0.20270102154238-e19301dd41...` | 15/15 | **1.38x** | 1589 / 35 ms | 764.6 KiB | yes |
| **Gantry (-O3)** (`gantry`) | `go` | Go | `gantry 0.1.0` | 13/14 | **0.62x** | 1198 / 103 ms | 341.3 KiB | no |
| **Marmot (MLIR)** (`marmot`) | `go` | Go | `marmot v0.2.0 (f1b09e418f6b, 2026-12-19)` | - | - | - | - | yes |
| **TinyGo** (`tinygo`) | `go` | Go | `tinygo version 0.39.0 darwin/arm64 (using go version ...` | - | - | - | - | yes |
| **GCCGo** (`gccgo`) | `go` | Go | **UNAVAILABLE** (Install GCC with Go frontend (e.g. apt instal...) | - | - | - | - | no |
| **Clang (C)** (`clang`) | `systems` | C | `Apple clang version 21.0.0 (clang-2100.3.34.2)` | 10/10 | **1.69x** | 62 / 58 ms | 33.0 KiB | no |
| **Clang++ (C++20)** (`clang++`) | `systems` | C++ | `Apple clang version 21.0.0 (clang-2100.3.34.2)` | 13/13 | **1.24x** | 433 / 429 ms | 33.2 KiB | no |
| **Carve (C++20)** (`carve`) | `systems` | C++ | `carve++ 0.1.0 (Taut + Kova native backend, target=arm...` | 7/13 | **0.73x** | 276 / 270 ms | 50.2 KiB | no |
| **Rust (rustc)** (`rustc`) | `systems` | Rust | `rustc 1.100.1 (20ddd0171 2026-11-25) (Homebrew)` | 13/14 | **1.19x** | 146 / 148 ms | 352.0 KiB | yes |
| **Zig** (`zig`) | `systems` | Zig | `0.16.0` | 13/13 | **1.04x** | 4376 / 4418 ms | 344.5 KiB | yes |
| **Blood** (`blood`) | `systems` | Blood | `blood 0.0.30 (#76630ce8, store vintage #0a10e4f8)` | 5/5 | **1.66x** | 257 / 246 ms | 181.3 KiB | yes |
| **Ichor** (`ichor`) | `verified` | Ichor | `ichor 0.41.0 (100% pure-ichor self-hosted, 0% LLVM, 0...` | 5/5 | **1.05x** | 15 / 13 ms | 48.8 KiB | no |
| **Grace** (`grace`) | `verified` | Grace | `grace 0.5.7 (self-hosted, x86-64, arm64, wasm32, dbm-...` | 5/5 | **1.37x** | 7 / 6 ms | 49.2 KiB | no |
| **Taut** (`taut`) | `verified` | Taut | `tautc 0.9.0-next (Pure-Taut Stage-3, D-90 zero-legacy)` | 8/8 | **1.03x** | 70 / 67 ms | 100.0 KiB | yes |
| **Kova (KIR)** (`kova`) | `verified` | KIR | `kova 1.3.4` | - | - | - | - | yes |
| **Mojo** (`mojo`) | `systems` | Mojo | **UNAVAILABLE** (Install Modular Mojo SDK (https://docs.modula...) | - | - | - | - | no |
| **Rattle** (`rattle`) | `systems` | Rattle | **UNAVAILABLE** (Install rattle toolchain into ~/.local/bin/ra...) | - | - | - | - | no |
| **PRPL** (`prpl`) | `verified` | PRPL | **UNAVAILABLE** (Install prpl toolchain into ~/.local/bin/prpl) | - | - | - | - | no |

## Dimension: Compute

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `binarytrees` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 141.27 ms | 15.41 ms | 310 / 145 ms | 2.22 MiB | 16.95 MiB | `14985902` |
| `binarytrees` | `llgo` | PASS | `████░░░░░░` | 0.74x | 191.96 ms | 5.57 ms | 1691 / 37 ms | 667.6 KiB | 10.92 MiB | `14985902` |
| `binarytrees` | `llgo-o3` | PASS | `████░░░░░░` | 0.78x | 181.95 ms | 3.12 ms | 1632 / 33 ms | 716.0 KiB | 11.00 MiB | `14985902` |
| `binarytrees` | `gantry` | PASS | `███░░░░░░░` | 0.61x | 231.84 ms | 1.48 ms | 1186 / 100 ms | 341.3 KiB | 54.36 MiB | `14985902` |
| `binarytrees` | `clang` | PASS | `█████░░░░░` | 0.90x | 157.76 ms | 7.43 ms | 50 / 50 ms | 32.9 KiB | 5.80 MiB | `14985902` |
| `binarytrees` | `clang++` | PASS | `████░░░░░░` | 0.68x | 208.50 ms | 3.57 ms | 387 / 384 ms | 33.1 KiB | 5.78 MiB | `14985902` |
| `binarytrees` | `carve` | PASS | `████░░░░░░` | 0.77x | 183.25 ms | 5.60 ms | 211 / 209 ms | 33.2 KiB | 9.50 MiB | `14985902` |
| `binarytrees` | `rustc` | PASS | `████░░░░░░` | 0.74x | 191.43 ms | 5.01 ms | 131 / 114 ms | 352.0 KiB | 6.02 MiB | `14985902` |
| `binarytrees` | `zig` | PASS | `█████░░░░░` | 0.83x | 170.84 ms | 2.20 ms | 4335 / 4392 ms | 344.4 KiB | 5.97 MiB | `14985902` |
| `binarytrees` | `ichor` | PASS | `██████░░░░` | 1.15x | 122.50 ms | 1.46 ms | 15 / 10 ms | 48.8 KiB | 460.94 MiB | `14985902` |
| `binarytrees` | `grace` | PASS | `██████████` | **1.80x** | 78.38 ms | 5.59 ms | 10 / 5 ms | 49.2 KiB | 229.16 MiB | `14985902` |
| `json_gzip` | `go` | PASS | `████████░░` | `1.00x (ref)` | 17.54 ms | 0.92 ms | 204 / 176 ms | 3.67 MiB | 11.92 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo` | PASS | `██████████` | 1.18x | 14.82 ms | 0.57 ms | 2699 / 40 ms | 1.79 MiB | 8.30 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo-o3` | PASS | `██████████` | 1.13x | 15.54 ms | 0.19 ms | 2299 / 40 ms | 1.87 MiB | 8.33 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `gantry` | PASS | `███████░░░` | 0.87x | 20.25 ms | 0.05 ms | 3536 / 109 ms | 783.2 KiB | 12.97 MiB | `49eab9ef112d6c85` |
| `nbody` | `go` | PASS | `██████████` | `1.00x (ref)` | 168.74 ms | 2.38 ms | 145 / 143 ms | 2.22 MiB | 4.61 MiB | `-0.169075164_...` |
| `nbody` | `llgo` | PASS | `██████████` | 1.05x | 160.90 ms | 4.10 ms | 508 / 36 ms | 667.6 KiB | 2.88 MiB | `-0.169075164_...` |
| `nbody` | `llgo-o3` | PASS | `██████░░░░` | 0.66x | 255.25 ms | 1.49 ms | 487 / 33 ms | 732.1 KiB | 2.94 MiB | `-0.169075164_...` |
| `nbody` | `gantry` | PASS | `█████████░` | 0.92x | 183.31 ms | 3.09 ms | 1265 / 104 ms | 341.3 KiB | 2.38 MiB | `-0.169075164_...` |
| `nbody` | `clang` | PASS | `████████░░` | 0.84x | 199.72 ms | 1.33 ms | 70 / 68 ms | 32.9 KiB | 1.73 MiB | `-0.169075164_...` |
| `nbody` | `clang++` | PASS | `████████░░` | 0.85x | 197.42 ms | 2.65 ms | 411 / 409 ms | 32.9 KiB | 1.72 MiB | `-0.169075164_...` |
| `nbody` | `carve` | **BUILD_FAIL** | - | - | - | - | 178 ms | - | - | carve build failed: exit status 1 (carve:... |
| `nbody` | `rustc` | PASS | `█████████░` | 0.97x | 173.57 ms | 2.99 ms | 139 / 122 ms | 368.6 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `zig` | PASS | `██████████` | 1.00x | 168.57 ms | 0.55 ms | 4519 / 4585 ms | 360.6 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `blood` | PASS | `█████████░` | 0.98x | 172.72 ms | 2.82 ms | 462 / 249 ms | 181.3 KiB | 1.89 MiB | `-0.169075164_...` |
| `nbody` | `taut` | PASS | `█████████░` | 0.90x | 187.43 ms | 3.67 ms | 79 / 67 ms | 100.0 KiB | 1.77 MiB | `-0.169075164_...` |
| `nbody` | `ichor` | PASS | `█████░░░░░` | 0.55x | 308.20 ms | 10.11 ms | 15 / 14 ms | 48.8 KiB | 1.77 MiB | `-0.169075164_...` |
| `nbody` | `grace` | PASS | `█████████░` | 0.91x | 184.57 ms | 7.40 ms | 7 / 6 ms | 49.2 KiB | 1.83 MiB | `-0.169075164_...` |
| `sieve_sort_map` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 64.98 ms | 0.45 ms | 135 / 136 ms | 2.22 MiB | 14.98 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo` | PASS | `████░░░░░░` | 1.04x | 62.76 ms | 0.29 ms | 567 / 34 ms | 667.7 KiB | 10.61 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo-o3` | PASS | `████░░░░░░` | 1.04x | 62.47 ms | 0.53 ms | 528 / 34 ms | 732.2 KiB | 10.62 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `gantry` | PASS | `█████░░░░░` | 1.21x | 53.83 ms | 0.36 ms | 1189 / 101 ms | 341.3 KiB | 11.23 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang` | PASS | `████░░░░░░` | 1.00x | 64.94 ms | 0.80 ms | 55 / 55 ms | 33.0 KiB | 11.61 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang++` | PASS | `██████░░░░` | 1.44x | 45.21 ms | 0.27 ms | 428 / 421 ms | 33.7 KiB | 9.47 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `carve` | PASS | `█████░░░░░` | 1.11x | 58.68 ms | 0.36 ms | 438 / 434 ms | 50.3 KiB | 10.03 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `rustc` | PASS | `████████░░` | **1.83x** | 35.57 ms | 0.16 ms | 215 / 174 ms | 352.3 KiB | 7.97 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `zig` | PASS | `████░░░░░░` | 0.99x | 65.43 ms | 0.08 ms | 4571 / 4508 ms | 360.6 KiB | 7.95 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `blood` | PASS | `██████████` | **2.35x** | 27.70 ms | 0.28 ms | 339 / 316 ms | 197.5 KiB | 9.00 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `taut` | PASS | `████░░░░░░` | 0.88x | 74.09 ms | 0.62 ms | 67 / 64 ms | 133.5 KiB | 15.45 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `ichor` | PASS | `██████░░░░` | 1.45x | 44.75 ms | 0.38 ms | 16 / 16 ms | 64.9 KiB | 11.38 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `grace` | PASS | `███████░░░` | **1.54x** | 42.30 ms | 0.46 ms | 6 / 5 ms | 65.4 KiB | 7.66 MiB | `730670ab7f3fdbb8` |
| `spectralnorm` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 83.77 ms | 0.35 ms | 139 / 136 ms | 2.22 MiB | 4.66 MiB | `1.274224151` |
| `spectralnorm` | `llgo` | PASS | `███████░░░` | 1.06x | 78.86 ms | 0.37 ms | 167 / 33 ms | 667.7 KiB | 2.92 MiB | `1.274224151` |
| `spectralnorm` | `llgo-o3` | PASS | `███████░░░` | 1.06x | 79.00 ms | 0.26 ms | 126 / 33 ms | 732.2 KiB | 2.98 MiB | `1.274224151` |
| `spectralnorm` | `gantry` | PASS | `██████████` | 1.41x | 59.21 ms | 0.63 ms | 1198 / 98 ms | 341.3 KiB | 2.44 MiB | `1.274224151` |
| `spectralnorm` | `clang` | PASS | `█████████░` | 1.21x | 68.95 ms | 0.28 ms | 55 / 57 ms | 33.0 KiB | 1.81 MiB | `1.274224151` |
| `spectralnorm` | `clang++` | PASS | `████████░░` | 1.21x | 69.23 ms | 0.16 ms | 394 / 397 ms | 33.2 KiB | 1.80 MiB | `1.274224151` |
| `spectralnorm` | `carve` | PASS | `█████████░` | 1.23x | 68.16 ms | 0.69 ms | 247 / 245 ms | 50.3 KiB | 9.53 MiB | `1.274224151` |
| `spectralnorm` | `rustc` | PASS | `██████████` | 1.39x | 60.18 ms | 0.07 ms | 117 / 116 ms | 368.6 KiB | 2.00 MiB | `1.274224151` |
| `spectralnorm` | `zig` | PASS | `██████████` | 1.41x | 59.54 ms | 0.17 ms | 4311 / 4459 ms | 360.6 KiB | 1.97 MiB | `1.274224151` |
| `spectralnorm` | `blood` | PASS | `██████████` | 1.40x | 59.75 ms | 0.54 ms | 250 / 235 ms | 181.5 KiB | 1.95 MiB | `1.274224151` |
| `spectralnorm` | `taut` | PASS | `██████████` | 1.41x | 59.22 ms | 0.14 ms | 66 / 65 ms | 100.0 KiB | 1.84 MiB | `1.274224151` |
| `spectralnorm` | `ichor` | PASS | `████████░░` | 1.09x | 76.99 ms | 0.27 ms | 13 / 13 ms | 48.8 KiB | 1.81 MiB | `1.274224151` |
| `spectralnorm` | `grace` | PASS | `██████████` | 1.43x | 58.78 ms | 0.16 ms | 6 / 6 ms | 49.2 KiB | 1.95 MiB | `1.274224151` |

<details>
<summary>Sub-benchmark breakdown: <code>binarytrees</code> (Binary Trees Allocation & GC Stress)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `binarytrees` | ns/op ↓ | 9.18 ns/op | 12.60 ns/op | 11.93 ns/op | 15.21 ns/op | 10.34 ns/op | 13.66 ns/op | 11.71 ns/op | 12.49 ns/op | 11.18 ns/op | 7.67 ns/op | **4.84 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>json_gzip</code> (Stdlib encoding/json + compress/gzip Round-Trip)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` |
|---|---|---:|---:|---:|---:|
| `json_gzip` | us/op ↓ | 859.01 us/op | **717.66 us/op** | 754.45 us/op | 1059.06 us/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>nbody</code> (N-Body Orbital Simulation (FP64))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `nbody` | ns/op ↓ | 33.01 ns/op | **31.50 ns/op** | 50.44 ns/op | 36.05 ns/op | 39.43 ns/op | 38.89 ns/op | 34.17 ns/op | 33.03 ns/op | 33.88 ns/op | 36.97 ns/op | 60.95 ns/op | 36.32 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sieve_sort_map</code> (Sieve, In-Place Sort & Native HashMap Lookup)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `sieve` | ns/op ↓ | 1.85 ns/op | 2.24 ns/op | 2.23 ns/op | 1.88 ns/op | 2.06 ns/op | 2.05 ns/op | 2.52 ns/op | 2.08 ns/op | 2.22 ns/op | 2.08 ns/op | 2.61 ns/op | **1.77 ns/op** | 2.22 ns/op |
| `sort_i64` | ns/op ↓ | 55.28 ns/op | 50.03 ns/op | 49.87 ns/op | 53.42 ns/op | 70.61 ns/op | 16.01 ns/op | 20.55 ns/op | 9.60 ns/op | 61.34 ns/op | **5.84 ns/op** | 49.58 ns/op | 14.63 ns/op | 7.32 ns/op |
| `hashmap_lookup` | ns/op ↓ | 22.67 ns/op | 21.71 ns/op | 21.97 ns/op | 13.94 ns/op | 15.73 ns/op | 22.35 ns/op | 27.00 ns/op | 16.76 ns/op | 19.66 ns/op | **11.17 ns/op** | 30.99 ns/op | 23.45 ns/op | 23.53 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>spectralnorm</code> (Spectral Norm Eigenvalue Iteration)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `spectralnorm` | ns/op ↓ | 0.89 ns/op | 0.84 ns/op | 0.84 ns/op | **0.62 ns/op** | 0.73 ns/op | 0.74 ns/op | 0.68 ns/op | 0.64 ns/op | 0.63 ns/op | 0.63 ns/op | 0.63 ns/op | 0.82 ns/op | 0.62 ns/op |

</details>

## Dimension: Call Dispatch

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `call_dispatch` | `go` | PASS | `████████░░` | `1.00x (ref)` | 305.99 ms | 1.24 ms | 147 / 144 ms | 2.30 MiB | 10.17 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo` | PASS | `████████░░` | 1.07x | 284.75 ms | 1.97 ms | 1627 / 34 ms | 861.7 KiB | 7.41 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo-o3` | PASS | `████████░░` | 1.08x | 282.13 ms | 1.24 ms | 1682 / 38 ms | 926.2 KiB | 7.45 MiB | `28ed7b437019a453` |
| `call_dispatch` | `gantry` | PASS | `███████░░░` | 0.91x | 337.03 ms | 0.81 ms | 1166 / 100 ms | 358.0 KiB | 3.59 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang` | PASS | `██████████` | 1.23x | 248.99 ms | 3.03 ms | 64 / 56 ms | 49.2 KiB | 1.80 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang++` | PASS | `██████████` | 1.28x | 238.51 ms | 2.59 ms | 476 / 477 ms | 50.9 KiB | 1.80 MiB | `28ed7b437019a453` |
| `call_dispatch` | `carve` | **BUILD_FAIL** | - | - | - | - | 1583 ms | - | - | carve build failed: exit status 1 (/opt/h... |
| `call_dispatch` | `rustc` | PASS | `██████████` | 1.25x | 244.80 ms | 1.61 ms | 132 / 121 ms | 351.3 KiB | 2.00 MiB | `28ed7b437019a453` |
| `call_dispatch` | `zig` | PASS | `█████████░` | 1.19x | 256.51 ms | 4.44 ms | 4329 / 4418 ms | 344.5 KiB | 2.00 MiB | `28ed7b437019a453` |

<details>
<summary>Sub-benchmark breakdown: <code>call_dispatch</code> (Callable Dispatch Overhead)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `direct` | ns/op ↓ | 1.45 ns/op | 1.28 ns/op | 1.29 ns/op | 1.27 ns/op | **1.27 ns/op** | 1.28 ns/op | 1.30 ns/op | 1.38 ns/op |
| `func_ptr` | ns/op ↓ | 1.39 ns/op | 1.28 ns/op | 1.28 ns/op | 1.29 ns/op | 1.28 ns/op | **1.27 ns/op** | 1.29 ns/op | 1.45 ns/op |
| `closure_nonescape` | ns/op ↓ | 1.67 ns/op | 1.54 ns/op | 1.54 ns/op | 1.28 ns/op | 1.29 ns/op | **1.03 ns/op** | 1.54 ns/op | 1.28 ns/op |
| `closure_escape` | ns/op ↓ | 1.68 ns/op | 1.54 ns/op | 1.55 ns/op | 2.30 ns/op | 1.28 ns/op | **1.04 ns/op** | 1.29 ns/op | 1.28 ns/op |
| `iface_mono` | ns/op ↓ | 1.38 ns/op | 1.29 ns/op | 1.28 ns/op | 1.30 ns/op | **1.28 ns/op** | 1.28 ns/op | 1.30 ns/op | 1.29 ns/op |
| `iface_mega` | ns/op ↓ | 6.40 ns/op | 6.07 ns/op | 5.93 ns/op | 8.58 ns/op | 5.90 ns/op | 5.84 ns/op | **5.37 ns/op** | 5.93 ns/op |
| `reflect_call` | ns/op ↓ | 114.13 ns/op | 106.40 ns/op | 103.53 ns/op | **66.62 ns/op** | - | - | - | - |

</details>

## Dimension: C FFI Interop

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `cffi_overhead` | `go` | PASS | `█░░░░░░░░░` | `1.00x (ref)` | 156.33 ms | 3.94 ms | 456 / 356 ms | 2.31 MiB | 4.69 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo` | PASS | `███████░░░` | **5.41x** | 28.92 ms | 0.17 ms | 2206 / 35 ms | 748.7 KiB | 2.98 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo-o3` | PASS | `███████░░░` | **5.38x** | 29.04 ms | 0.21 ms | 1637 / 33 ms | 797.1 KiB | 3.00 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `gantry` | **BUILD_FAIL** | - | - | - | - | 49 ms | - | - | gantry build failed: exit status 1 (ERROR... |
| `cffi_overhead` | `clang` | PASS | `██████████` | **7.50x** | 20.83 ms | 0.30 ms | 73 / 65 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `clang++` | PASS | `██████████` | **7.62x** | 20.52 ms | 3.09 ms | 480 / 392 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `carve` | **BUILD_FAIL** | - | - | - | - | 1293 ms | - | - | carve build failed: exit status 1 (carve:... |
| `cffi_overhead` | `rustc` | PASS | `██████████` | **7.58x** | 20.62 ms | 0.14 ms | 141 / 103 ms | 351.6 KiB | 1.92 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `zig` | PASS | `█████████░` | **6.81x** | 22.94 ms | 0.32 ms | 4258 / 4289 ms | 344.5 KiB | 1.92 MiB | `105ffa5615529c30` |

<details>
<summary>Sub-benchmark breakdown: <code>cffi_overhead</code> (C Interop & Callback Reentrancy Cost)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `cffi_noop` | ns/op ↓ | 13.59 ns/op | 1.23 ns/op | 1.23 ns/op | 0.77 ns/op | 0.77 ns/op | **0.77 ns/op** | 1.28 ns/op |
| `cffi_scalars` | ns/op ↓ | 16.92 ns/op | 1.54 ns/op | 1.54 ns/op | 1.02 ns/op | 1.03 ns/op | **1.02 ns/op** | 1.02 ns/op |
| `cffi_struct_slice` | ns/op ↓ | 64.47 ns/op | **50.03 ns/op** | 51.11 ns/op | 50.66 ns/op | 50.49 ns/op | 50.38 ns/op | 50.52 ns/op |
| `cffi_callback_reentry` | ns/op ↓ | 45.89 ns/op | 11.51 ns/op | 11.59 ns/op | 1.54 ns/op | 1.52 ns/op | **1.52 ns/op** | 1.67 ns/op |

</details>

## Dimension: Concurrency & Net

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `chan_pingpong` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 186.08 ms | 11.87 ms | 148 / 146 ms | 2.22 MiB | 7.39 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo` | PASS | `██████████` | **1.79x** | 103.70 ms | 9.72 ms | 1638 / 37 ms | 781.0 KiB | 4.89 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo-o3` | PASS | `██████████` | **1.77x** | 104.88 ms | 1.54 ms | 1674 / 34 ms | 829.3 KiB | 4.86 MiB | `0000009520e10c10` |
| `chan_pingpong` | `gantry` | PASS | `████████░░` | 1.46x | 127.86 ms | 14.79 ms | 1219 / 104 ms | 375.6 KiB | 3.78 MiB | `0000009520e10c10` |
| `chan_pingpong` | `clang++` | PASS | `█░░░░░░░░░` | 0.07x | 2606.03 ms | 217.72 ms | 530 / 519 ms | 35.3 KiB | 2.89 MiB | `0000009520e10c10` |
| `chan_pingpong` | `carve` | **RUN_FAIL** | - | - | - | - | 389 ms | - | - | exec chan_pingpong__carve: signal: killed... |
| `chan_pingpong` | `rustc` | PASS | `█░░░░░░░░░` | 0.09x | 2119.15 ms | 78.37 ms | 271 / 221 ms | 419.0 KiB | 3.22 MiB | `0000009520e10c10` |
| `chan_pingpong` | `zig` | PASS | `█░░░░░░░░░` | 0.08x | 2352.48 ms | 53.50 ms | 4376 / 4532 ms | 344.5 KiB | 3.20 MiB | `0000009520e10c10` |
| `http_server` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 169.30 ms | 5.25 ms | 461 / 292 ms | 9.09 MiB | 22.12 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo` | PASS | `█████████░` | 1.37x | 123.30 ms | 1.49 ms | 6802 / 72 ms | 5.66 MiB | 23.00 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo-o3` | PASS | `████████░░` | 1.30x | 129.88 ms | 11.10 ms | 6504 / 74 ms | 5.85 MiB | 23.48 MiB | `7175e9adfcd7c...` |
| `http_server` | `gantry` | PASS | `█░░░░░░░░░` | 0.01x | 14036.16 ms | 668.70 ms | 30005 / 239 ms | 6.53 MiB | 36.67 MiB | `7175e9adfcd7c...` |
| `http_server` | `clang++` | PASS | `█████████░` | 1.46x | 115.57 ms | 9.95 ms | 887 / 814 ms | 52.8 KiB | 2.91 MiB | `7175e9adfcd7c...` |
| `http_server` | `carve` | **BUILD_FAIL** | - | - | - | - | 4089 ms | - | - | carve build failed: exit status 1 (/Libra... |
| `http_server` | `rustc` | PASS | `██████████` | **1.60x** | 105.69 ms | 1.39 ms | 362 / 318 ms | 453.4 KiB | 3.44 MiB | `7175e9adfcd7c...` |
| `sharded_kv` | `go` | PASS | `█████████░` | `1.00x (ref)` | 56.21 ms | 4.47 ms | 135 / 137 ms | 2.25 MiB | 7.48 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo` | PASS | `██████████` | 1.06x | 52.83 ms | 7.22 ms | 1255 / 35 ms | 764.8 KiB | 6.44 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo-o3` | PASS | `█████████░` | 0.96x | 58.36 ms | 4.92 ms | 1337 / 32 ms | 813.2 KiB | 6.48 MiB | `370332447e05be85` |
| `sharded_kv` | `gantry` | PASS | `█████░░░░░` | 0.51x | 110.97 ms | 2.60 ms | 1199 / 101 ms | 375.2 KiB | 5.56 MiB | `370332447e05be85` |
| `sharded_kv` | `clang++` | PASS | `███████░░░` | 0.69x | 81.08 ms | 5.12 ms | 540 / 535 ms | 35.0 KiB | 3.89 MiB | `370332447e05be85` |
| `sharded_kv` | `carve` | **BUILD_FAIL** | - | - | - | - | 373 ms | - | - | carve build failed: exit status 1 (carve:... |
| `sharded_kv` | `rustc` | PASS | `███████░░░` | 0.71x | 79.66 ms | 1.75 ms | 186 / 181 ms | 386.7 KiB | 5.16 MiB | `370332447e05be85` |
| `sharded_kv` | `zig` | PASS | `██████████` | 1.06x | 52.90 ms | 2.40 ms | 4248 / 4224 ms | 344.5 KiB | 5.09 MiB | `370332447e05be85` |

<details>
<summary>Sub-benchmark breakdown: <code>chan_pingpong</code> (Channels, Goroutine Fan-Out & Lock Contention)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `chan_unbuf_p1` | ns/op or us/op ↓ | 148.67 ns/op | **51.45 ns/op** | 53.07 ns/op | 101.13 ns/op | 4.31 us/op | 3.14 us/op | 3.66 us/op |
| `chan_unbuf_pn` | ns/op or us/op ↓ | 177.56 ns/op | 57.77 ns/op | **57.33 ns/op** | 102.70 ns/op | 4.06 us/op | 3.26 us/op | 3.52 us/op |
| `chan_buf64_pn` | ns/op or us/op ↓ | 167.10 ns/op | 61.28 ns/op | 55.23 ns/op | **46.46 ns/op** | 3.97 us/op | 3.32 us/op | 3.52 us/op |
| `goroutine_fanout` | ns/op or us/op ↓ | **195.97 ns/op** | 287.18 ns/op | 339.59 ns/op | 2.38 us/op | 7.48 us/op | 8.68 us/op | 10.48 us/op |
| `mutex_atomic_contention` | ns/op ↓ | 124.76 ns/op | 93.90 ns/op | 95.57 ns/op | 41.47 ns/op | 18.54 ns/op | 18.81 ns/op | **7.76 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>http_server</code> (Loopback net/http Plaintext & JSON Server)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang++` | `rustc` |
|---|---|---:|---:|---:|---:|---:|---:|
| `http_plaintext` | qps ↑ (p99 us ↓) | 87231 qps (p99=587us) | 106316 qps (p99=459us) | 102193 qps (p99=527us) | 923 qps (p99=122576us) | 92626 qps (p99=370us) | **123190 qps (p99=177us)** |
| `http_json` | qps ↑ (p99 us ↓) | 68062 qps (p99=979us) | 106852 qps (p99=474us) | 105614 qps (p99=609us) | 903 qps (p99=155501us) | **149442 qps (p99=150us)** | 132392 qps (p99=158us) |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sharded_kv</code> (64-Shard Concurrent Key-Value Store)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `sharded_kv` | ns/op ↓ | 16.21 ns/op | **15.20 ns/op** | 16.98 ns/op | 33.37 ns/op | 24.19 ns/op | 23.63 ns/op | 15.48 ns/op |

</details>

## Dimension: ISA / SIMD / AI

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `hw_crypto_bits` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 51.56 ms | 0.14 ms | 152 / 150 ms | 2.53 MiB | 5.05 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo` | PASS | `███████░░░` | 1.07x | 48.41 ms | 0.25 ms | 1934 / 46 ms | 845.9 KiB | 3.39 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo-o3` | PASS | `███████░░░` | 1.06x | 48.70 ms | 0.36 ms | 1911 / 43 ms | 910.4 KiB | 3.44 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `gantry` | PASS | `█░░░░░░░░░` | 0.14x | 378.53 ms | 2.87 ms | 2331 / 111 ms | 749.5 KiB | 3.48 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang` | PASS | `██████████` | 1.45x | 35.64 ms | 0.11 ms | 60 / 59 ms | 32.9 KiB | 1.89 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang++` | PASS | `██████████` | 1.44x | 35.82 ms | 0.29 ms | 423 / 423 ms | 33.1 KiB | 1.89 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `carve` | PASS | `█░░░░░░░░░` | 0.20x | 261.47 ms | 0.60 ms | 335 / 343 ms | 50.2 KiB | 9.53 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `rustc` | PASS | `████░░░░░░` | 0.52x | 99.93 ms | 1.97 ms | 155 / 151 ms | 351.4 KiB | 2.16 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `zig` | PASS | `████░░░░░░` | 0.52x | 99.53 ms | 0.70 ms | 4610 / 4474 ms | 360.6 KiB | 2.22 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `taut` | PASS | `██░░░░░░░░` | 0.29x | 178.31 ms | 0.24 ms | 70 / 67 ms | 100.4 KiB | 2.50 MiB | `1dfde8833151c5ad` |
| `simd_autovec` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 163.28 ms | 0.69 ms | 144 / 135 ms | 2.22 MiB | 5.58 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo` | PASS | `████████░░` | **2.58x** | 63.35 ms | 0.36 ms | 462 / 34 ms | 667.6 KiB | 3.86 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo-o3` | PASS | `████████░░` | **2.61x** | 62.64 ms | 0.05 ms | 437 / 35 ms | 716.0 KiB | 3.89 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `gantry` | PASS | `█████░░░░░` | **1.66x** | 98.23 ms | 4.58 ms | 1065 / 102 ms | 341.0 KiB | 3.38 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang` | PASS | `██████████` | **3.09x** | 52.76 ms | 0.23 ms | 64 / 66 ms | 32.9 KiB | 2.75 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang++` | PASS | `██████████` | **3.08x** | 53.10 ms | 0.40 ms | 442 / 443 ms | 33.2 KiB | 2.73 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `carve` | PASS | `████░░░░░░` | 1.25x | 130.59 ms | 1.29 ms | 383 / 382 ms | 50.2 KiB | 9.53 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `rustc` | PASS | `████████░░` | **2.45x** | 66.76 ms | 0.51 ms | 146 / 148 ms | 351.4 KiB | 2.92 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `zig` | PASS | `████░░░░░░` | 1.18x | 138.61 ms | 0.10 ms | 4434 / 4309 ms | 344.4 KiB | 2.89 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `taut` | PASS | `███░░░░░░░` | 1.01x | 160.89 ms | 0.77 ms | 68 / 66 ms | 99.8 KiB | 6.44 MiB | `02627fca9c4ad234` |
| `thinmatmul_ai` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 104.78 ms | 1.63 ms | 148 / 139 ms | 2.22 MiB | 8.58 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo` | PASS | `██████░░░░` | **2.48x** | 42.29 ms | 0.84 ms | 236 / 34 ms | 667.7 KiB | 6.12 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo-o3` | PASS | `██████░░░░` | **2.49x** | 42.07 ms | 1.36 ms | 189 / 35 ms | 732.1 KiB | 6.16 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `gantry` | PASS | `███░░░░░░░` | 1.34x | 78.22 ms | 2.13 ms | 1148 / 103 ms | 341.0 KiB | 5.70 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang` | PASS | `██████████` | **3.91x** | 26.77 ms | 1.76 ms | 81 / 88 ms | 33.0 KiB | 5.02 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang++` | PASS | `██████████` | **3.84x** | 27.30 ms | 0.22 ms | 428 / 430 ms | 33.2 KiB | 5.03 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `carve` | PASS | `██░░░░░░░░` | 0.89x | 118.20 ms | 4.08 ms | 276 / 270 ms | 50.3 KiB | 9.53 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `rustc` | PASS | `█████████░` | **3.59x** | 29.20 ms | 5.85 ms | 175 / 172 ms | 352.0 KiB | 5.20 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `zig` | PASS | `████░░░░░░` | 1.47x | 71.38 ms | 2.34 ms | 4384 / 4366 ms | 344.5 KiB | 5.17 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `blood` | PASS | `████████░░` | **3.12x** | 33.56 ms | 0.70 ms | 257 / 246 ms | 181.3 KiB | 4.64 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `taut` | PASS | `███░░░░░░░` | 1.07x | 98.32 ms | 1.36 ms | 76 / 69 ms | 100.2 KiB | 8.95 MiB | `cee18de387890440` |

<details>
<summary>Sub-benchmark breakdown: <code>hw_crypto_bits</code> (Hardware FMA, Bitmanip, CRC32C, SHA-256 & AES-GCM)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `fma_f64` | ns/op ↓ | 1.32 ns/op | 1.35 ns/op | 1.36 ns/op | 1.43 ns/op | 1.31 ns/op | 1.35 ns/op | **1.31 ns/op** | 1.34 ns/op | 1.35 ns/op | 1.31 ns/op |
| `bits_ops` | ns/op ↓ | 5.41 ns/op | 4.75 ns/op | 4.77 ns/op | 5.03 ns/op | 4.77 ns/op | 4.75 ns/op | 5.47 ns/op | **4.74 ns/op** | 4.78 ns/op | 5.01 ns/op |
| `crc32c` | ns/op ↓ | 0.10 ns/op | 0.10 ns/op | 0.10 ns/op | 0.36 ns/op | **0.09 ns/op** | 0.10 ns/op | 8.43 ns/op | 0.10 ns/op | 1.93 ns/op | 1.92 ns/op |
| `sha256` | ns/op ↓ | 0.34 ns/op | 0.34 ns/op | **0.34 ns/op** | 1.91 ns/op | - | - | - | 2.42 ns/op | 0.34 ns/op | 3.58 ns/op |
| `aes_gcm` | ns/op ↓ | 0.13 ns/op | 0.12 ns/op | **0.12 ns/op** | 10.68 ns/op | - | - | - | - | 0.23 ns/op | - |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>simd_autovec</code> (Pure-Scalar SIMD Auto-Vectorization)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `dot_f64` | ns/op ↓ | 0.24 ns/op | 0.24 ns/op | 0.23 ns/op | 0.19 ns/op | 0.26 ns/op | 0.26 ns/op | 0.22 ns/op | 0.31 ns/op | **0.18 ns/op** | 0.18 ns/op |
| `dot_f32` | ns/op ↓ | 0.24 ns/op | 0.23 ns/op | 0.23 ns/op | 0.19 ns/op | 0.19 ns/op | 0.19 ns/op | 0.58 ns/op | 0.22 ns/op | 0.17 ns/op | **0.17 ns/op** |
| `saxpy_f32` | ns/op ↓ | 0.26 ns/op | **0.05 ns/op** | 0.05 ns/op | 0.06 ns/op | 0.05 ns/op | 0.05 ns/op | 0.32 ns/op | 0.05 ns/op | 0.26 ns/op | 0.07 ns/op |
| `sum_i32` | ns/op ↓ | 0.26 ns/op | 0.04 ns/op | 0.04 ns/op | **0.04 ns/op** | 0.04 ns/op | 0.04 ns/op | 0.04 ns/op | 0.04 ns/op | 0.26 ns/op | 0.16 ns/op |
| `ascii_upper` | ns/op ↓ | 0.43 ns/op | 0.14 ns/op | 0.14 ns/op | 0.45 ns/op | **0.07 ns/op** | 0.07 ns/op | 0.43 ns/op | 0.14 ns/op | 0.31 ns/op | 0.69 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>thinmatmul_ai</code> (AI/SIMD ThinMatmul FP32 GEMM, Squared ReLU & Softmax)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `gemm_f32` | ns/op ↓ | 0.14 ns/op | 0.04 ns/op | 0.04 ns/op | 0.06 ns/op | **0.03 ns/op** | 0.04 ns/op | 0.18 ns/op | 0.04 ns/op | 0.14 ns/op | 0.05 ns/op | 0.15 ns/op |
| `relu2_gate` | ns/op ↓ | 0.47 ns/op | 0.07 ns/op | 0.07 ns/op | 0.51 ns/op | 0.08 ns/op | **0.07 ns/op** | 0.69 ns/op | 0.08 ns/op | 0.27 ns/op | 0.07 ns/op | 0.49 ns/op |
| `softmax_rows` | ns/op ↓ | 5.53 ns/op | 4.32 ns/op | 4.30 ns/op | 4.95 ns/op | 1.81 ns/op | **1.70 ns/op** | 3.47 ns/op | 1.85 ns/op | 2.13 ns/op | 2.36 ns/op | 3.50 ns/op |

</details>

## Dimension: Toolchain & Footprint

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `minimal_cli` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 3.34 ms | 0.15 ms | 151 / 158 ms | 2.22 MiB | 4.62 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo` | PASS | `████████░░` | 1.11x | 3.02 ms | 0.13 ms | 561 / 35 ms | 667.6 KiB | 2.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo-o3` | PASS | `████████░░` | 1.07x | 3.12 ms | 0.30 ms | 507 / 38 ms | 716.0 KiB | 2.94 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `gantry` | PASS | `████████░░` | 1.09x | 3.06 ms | 0.13 ms | 1124 / 114 ms | 341.2 KiB | 2.34 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang` | PASS | `██████████` | 1.30x | 2.57 ms | 0.16 ms | 58 / 56 ms | 32.8 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang++` | PASS | `██████████` | 1.29x | 2.58 ms | 0.29 ms | 433 / 429 ms | 32.9 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `carve` | PASS | `████░░░░░░` | 0.48x | 7.02 ms | 0.47 ms | 221 / 206 ms | 33.0 KiB | 9.50 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `rustc` | PASS | `█████████░` | 1.21x | 2.76 ms | 0.20 ms | 119 / 117 ms | 351.9 KiB | 1.94 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `zig` | PASS | `████████░░` | 1.03x | 3.24 ms | 0.18 ms | 4863 / 4438 ms | 344.5 KiB | 1.91 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `blood` | PASS | `█████████░` | 1.26x | 2.65 ms | 0.25 ms | 235 / 241 ms | 165.1 KiB | 1.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `taut` | PASS | `██████████` | 1.32x | 2.53 ms | 0.22 ms | 71 / 70 ms | 83.7 KiB | 1.78 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `ichor` | PASS | `█████████░` | 1.28x | 2.61 ms | 0.26 ms | 13 / 12 ms | 48.8 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `grace` | PASS | `██████████` | 1.35x | 2.46 ms | 0.42 ms | 7 / 6 ms | 49.2 KiB | 1.83 MiB | `6583cf10576e82d4` |

<details>
<summary>Sub-benchmark breakdown: <code>minimal_cli</code> (Minimal CLI Binary Size, Build Speed & Cold-Start)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `cold_start` | ns/op ↓ | 4.21 ns/op | 4.11 ns/op | 4.12 ns/op | 4.10 ns/op | 4.10 ns/op | 4.05 ns/op | 4.11 ns/op | 4.12 ns/op | 4.11 ns/op | 4.12 ns/op | 4.10 ns/op | **4.00 ns/op** | 4.10 ns/op |

</details>

## Dimension: WebAssembly (Wasm32)

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Wasm Raw (↓) | Wasm Gzip (-9) (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `wasm_kernel` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 20.54 ms | 0.85 ms | 202 / 126 ms | 2.40 MiB | 724.0 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo` | PASS | `████████░░` | **2.00x** | 10.24 ms | 0.38 ms | 1991 / 38 ms | 489.8 KiB | 181.5 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo-o3` | PASS | `████████░░` | **2.03x** | 10.09 ms | 0.32 ms | 1589 / 38 ms | 508.1 KiB | 186.5 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `rustc` | **BUILD_FAIL** | - | - | - | - | 29 ms | - | - | rustc build failed: exit status 1 (error[... |
| `wasm_kernel` | `zig` | PASS | `████████░░` | **2.18x** | 9.43 ms | 0.35 ms | 779 / 793 ms | 1022.3 KiB | 312.6 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `taut` | PASS | `██████████` | **2.66x** | 7.73 ms | 0.60 ms | 102 / 77 ms | 40.5 KiB | 19.0 KiB | `f98b260ace97b39f` |

<details>
<summary>Sub-benchmark breakdown: <code>wasm_kernel</code> (Wasm32 Compute Kernel (Sieve, Record Filter & FNV-1a))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|
| `wasm_kernel` | ns/op ↓ | 10.10 ns/op | 8.60 ns/op | 8.32 ns/op | **8.25 ns/op** | 10.25 ns/op |

</details>

## Hardware ISA Audit Matrix (`arm64`, `llvm-objdump`)

| Rule | Benchmark | Feature | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `carve` | `rustc` | `zig` | `blood` | `gantry` | `grace` | `ichor` | `taut` |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `autovec-dot-f64` | `simd_autovec` | SIMD FP64 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.2d x2, fmul.2d x4) | **PASS** (fmla.2d x2, fmul.2d x4) | **PASS** (fmul.2d x8) | **PASS** (fmul.2d x12) | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.2d x2, fmul.2d x18) | **PASS** (fadd.2d x3, fmul.2d x2) | - | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-dot-f32` | `simd_autovec` | SIMD FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmul.4s x5) | **PASS** (fmul.4s x5) | **PASS** (fmul.4s x8) | **PASS** (fmla.4s x1, fmul.4s x13) | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.4s x2, fmul.4s x21) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-saxpy-f32` | `simd_autovec` | SIMD SAXPY FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.4s x5, fmul.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | **PASS** (fadd.4s x1, fmul.4s x1) | - | - | **PASS** (fadd.4s x1, fmul.4s x1) |
| `autovec-sum-i32` | `simd_autovec` | SIMD Int32 Sum Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | **PASS** (add.4s x7, addv.4s x1) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `autovec-ascii-upper` | `simd_autovec` | SIMD Byte Scan / ASCII Uppercase Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x4, cmhi.16b x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x2, cmhi.16b x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-fma` | `hw_crypto_bits` | Hardware Fused Multiply-Add (FMA) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x2) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | - | **PASS** (fmadd x1) | - | - | **PASS** (fmadd x2) |
| `hw-bits-popcnt` | `hw_crypto_bits` | Hardware Bitmanip (POPCNT/CNT, CLZ/LZCNT, RBIT/TZCNT) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | - | **PASS** (clz x2, cnt.8b x1, rbit x1) |
| `hw-crc32c` | `hw_crypto_bits` | Hardware CRC32C (Castagnoli) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cx x1) | **PASS** (crc32cb x8, crc32cx x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (crc32cb x14, crc32cx x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-sha256` | `hw_crypto_bits` | Hardware SHA-256 | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | MISSING | MISSING | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-aes-gcm` | `hw_crypto_bits` | Hardware AES / GCM | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | MISSING | MISSING | MISSING | MISSING | **PASS** (aese x153, aesmc x130, pmull x50, pmull2 x12) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | MISSING |

