# LLGo Multi-Compiler Benchmark Scorecard

| Field | Value |
|---|---|
| **Timestamp (UTC)** | `2027-01-01T03:27:41Z` |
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
    x-axis ["go", "llgo", "llgo-o3", "gantry", "clang", "clang++", "rustc", "zig", "blood", "taut", "ichor", "grace"]
    y-axis "Speedup vs Go (x, higher is better)" 0 --> 2.50
    bar [1.00, 1.39, 1.38, 1.12, 1.83, 1.18, 1.15, 0.93, 1.35, 0.54, 1.18, 1.40]
```

```mermaid
xychart-beta
    title "Median Stripped Binary Size in KiB (lower is better)"
    x-axis ["go", "llgo", "llgo-o3", "gantry", "clang", "clang++", "rustc", "zig", "blood", "taut", "ichor", "grace"]
    y-axis "Binary Size (KiB, lower is better)" 0 --> 3000
    bar [2276.5, 847.2, 911.6, 356.4, 33.0, 33.2, 352.0, 344.5, 181.3, 67.6, 48.8, 49.0]
```

## Competitor Toolchain Matrix

| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go (x ↑) | Median Build Cold / Warm (ms ↓) | Median Stripped Size (↓) | Wasm |
|---|---|---|---|---:|---:|---:|---:|---|
| **Go (gc)** (`go`) | `go` | Go | `go version go1.27.4 darwin/arm64` | 15/15 | **1.00x** | 358 / 307 ms | 2.22 MiB | yes |
| **LLGo (-O2)** (`llgo`) | `go` | Go | `llgo version v1.2.0-pre.1.0.20270101021238-d606c34462...` | 15/15 | **1.39x** | 406 / 71 ms | 847.2 KiB | yes |
| **LLGo (-O3)** (`llgo-o3`) | `go` | Go | `llgo version v1.2.0-pre.1.0.20270101021238-d606c34462...` | 15/15 | **1.38x** | 272 / 80 ms | 911.6 KiB | yes |
| **Gantry (-O3)** (`gantry`) | `go` | Go | `gantry 0.1.0` | 11/14 | **1.12x** | 2392 / 244 ms | 356.4 KiB | no |
| **Marmot (MLIR)** (`marmot`) | `go` | Go | `marmot v0.2.0 (f1b09e418f6b, 2026-12-19)` | - | - | - | - | yes |
| **TinyGo** (`tinygo`) | `go` | Go | `tinygo version 0.39.0 darwin/arm64 (using go version ...` | - | - | - | - | yes |
| **GCCGo** (`gccgo`) | `go` | Go | **UNAVAILABLE** (Install GCC with Go frontend (e.g. apt instal...) | - | - | - | - | no |
| **Clang (C)** (`clang`) | `systems` | C | `Homebrew clang version 22.1.8` | 10/10 | **1.83x** | 272 / 253 ms | 33.0 KiB | no |
| **Clang++ (C++20)** (`clang++`) | `systems` | C++ | `Homebrew clang version 22.1.8` | 13/13 | **1.18x** | 1263 / 1364 ms | 33.2 KiB | no |
| **Rust (rustc)** (`rustc`) | `systems` | Rust | `rustc 1.100.1 (20ddd0171 2026-11-25) (Homebrew)` | 13/14 | **1.15x** | 637 / 337 ms | 352.0 KiB | yes |
| **Zig** (`zig`) | `systems` | Zig | `0.16.0` | 13/13 | **0.93x** | 8418 / 6739 ms | 344.5 KiB | yes |
| **Blood** (`blood`) | `systems` | Blood | `blood 0.0.30 (#76630ce8, store vintage #0a10e4f8)` | 5/5 | **1.35x** | 837 / 460 ms | 181.3 KiB | yes |
| **Ichor** (`ichor`) | `verified` | Ichor | `ichor 0.13.0 (100% pure-ichor self-hosted, 0% LLVM, 0...` | 5/5 | **1.18x** | 23 / 22 ms | 48.8 KiB | no |
| **Grace** (`grace`) | `verified` | Grace | `grace 0.5.5 (self-hosted, x86-64, arm64, wasm32, dbm-...` | 5/5 | **1.40x** | 10 / 9 ms | 49.0 KiB | no |
| **Taut** (`taut`) | `verified` | Taut | `taut 0.6.1` | 7/8 | **0.54x** | 956 / 122 ms | 67.6 KiB | yes |
| **Kova (KIR)** (`kova`) | `verified` | KIR | `kova 1.3.4` | - | - | - | - | yes |
| **Mojo** (`mojo`) | `systems` | Mojo | **UNAVAILABLE** (Install Modular Mojo SDK (https://docs.modula...) | - | - | - | - | no |
| **Rattle** (`rattle`) | `systems` | Rattle | **UNAVAILABLE** (Install rattle toolchain into ~/.local/bin/ra...) | - | - | - | - | no |
| **PRPL** (`prpl`) | `verified` | PRPL | **UNAVAILABLE** (Install prpl toolchain into ~/.local/bin/prpl) | - | - | - | - | no |

## Dimension: Compute

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `binarytrees` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 299.97 ms | 27.14 ms | 313 / 307 ms | 2.22 MiB | 16.80 MiB | `14985902` |
| `binarytrees` | `llgo` | PASS | `██████░░░░` | 1.37x | 219.68 ms | 10.96 ms | 330 / 88 ms | 830.9 KiB | 10.70 MiB | `14985902` |
| `binarytrees` | `llgo-o3` | PASS | `██████░░░░` | 1.32x | 227.60 ms | 9.55 ms | 248 / 99 ms | 895.4 KiB | 10.53 MiB | `14985902` |
| `binarytrees` | `gantry` | PASS | `█████░░░░░` | 0.97x | 308.34 ms | 15.30 ms | 2544 / 166 ms | 356.4 KiB | 63.66 MiB | `14985902` |
| `binarytrees` | `clang` | PASS | `███████░░░` | **1.51x** | 199.08 ms | 25.76 ms | 221 / 296 ms | 32.9 KiB | 5.80 MiB | `14985902` |
| `binarytrees` | `clang++` | PASS | `█████░░░░░` | 1.01x | 295.84 ms | 52.23 ms | 1170 / 1331 ms | 33.1 KiB | 5.81 MiB | `14985902` |
| `binarytrees` | `rustc` | PASS | `█████░░░░░` | 1.06x | 283.15 ms | 136.73 ms | 259 / 217 ms | 352.0 KiB | 6.00 MiB | `14985902` |
| `binarytrees` | `zig` | PASS | `██████░░░░` | 1.29x | 232.94 ms | 16.19 ms | 9011 / 6513 ms | 344.4 KiB | 5.97 MiB | `14985902` |
| `binarytrees` | `ichor` | PASS | `███████░░░` | **1.59x** | 188.58 ms | 69.80 ms | 19 / 17 ms | 48.8 KiB | 460.95 MiB | `14985902` |
| `binarytrees` | `grace` | PASS | `██████████` | **2.13x** | 140.79 ms | 12.13 ms | 10 / 7 ms | 49.0 KiB | 229.16 MiB | `14985902` |
| `json_gzip` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 41.16 ms | 6.37 ms | 358 / 289 ms | 3.67 MiB | 12.08 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo` | PASS | `██████████` | **1.94x** | 21.20 ms | 3.42 ms | 346 / 56 ms | 2.33 MiB | 8.48 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo-o3` | PASS | `████████░░` | **1.53x** | 26.84 ms | 3.84 ms | 350 / 64 ms | 2.44 MiB | 8.67 MiB | `49eab9ef112d6c85` |
| `json_gzip` | `gantry` | PASS | `████████░░` | 1.47x | 28.05 ms | 4.12 ms | 4133 / 169 ms | 814.4 KiB | 13.55 MiB | `49eab9ef112d6c85` |
| `nbody` | `go` | PASS | `██████████` | `1.00x (ref)` | 219.26 ms | 2.95 ms | 305 / 274 ms | 2.22 MiB | 4.56 MiB | `-0.169075164_...` |
| `nbody` | `llgo` | PASS | `██████████` | 1.04x | 210.06 ms | 9.21 ms | 237 / 69 ms | 830.9 KiB | 2.95 MiB | `-0.169075164_...` |
| `nbody` | `llgo-o3` | PASS | `███████░░░` | 0.73x | 299.61 ms | 19.27 ms | 234 / 63 ms | 895.4 KiB | 3.00 MiB | `-0.169075164_...` |
| `nbody` | `gantry` | PASS | `█████████░` | 0.90x | 243.34 ms | 10.18 ms | 1390 / 142 ms | 356.3 KiB | 2.36 MiB | `-0.169075164_...` |
| `nbody` | `clang` | PASS | `████████░░` | 0.84x | 260.56 ms | 3.09 ms | 219 / 203 ms | 32.9 KiB | 1.75 MiB | `-0.169075164_...` |
| `nbody` | `clang++` | PASS | `████████░░` | 0.85x | 258.90 ms | 17.40 ms | 943 / 933 ms | 32.9 KiB | 1.73 MiB | `-0.169075164_...` |
| `nbody` | `rustc` | PASS | `█████████░` | 0.89x | 246.77 ms | 29.01 ms | 209 / 191 ms | 368.6 KiB | 1.92 MiB | `-0.169075164_...` |
| `nbody` | `zig` | PASS | `███████░░░` | 0.70x | 315.24 ms | 57.20 ms | 6948 / 6558 ms | 360.6 KiB | 1.91 MiB | `-0.169075164_...` |
| `nbody` | `blood` | PASS | `█████████░` | 0.93x | 236.11 ms | 7.14 ms | 837 / 366 ms | 181.3 KiB | 1.89 MiB | `-0.169075164_...` |
| `nbody` | `taut` | PASS | `██████░░░░` | 0.62x | 356.39 ms | 16.28 ms | 1500 / 101 ms | 67.7 KiB | 1.84 MiB | `-0.169075164_...` |
| `nbody` | `ichor` | PASS | `████░░░░░░` | 0.38x | 578.58 ms | 308.26 ms | 21 / 22 ms | 48.8 KiB | 1.75 MiB | `-0.169075164_...` |
| `nbody` | `grace` | PASS | `████████░░` | 0.86x | 254.30 ms | 54.03 ms | 8 / 11 ms | 49.0 KiB | 1.83 MiB | `-0.169075164_...` |
| `sieve_sort_map` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 104.86 ms | 29.23 ms | 554 / 331 ms | 2.22 MiB | 13.95 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo` | PASS | `██████░░░░` | 1.14x | 91.76 ms | 8.85 ms | 351 / 78 ms | 830.9 KiB | 6.88 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo-o3` | PASS | `██████░░░░` | 1.15x | 90.99 ms | 12.54 ms | 330 / 72 ms | 895.4 KiB | 6.95 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `gantry` | PASS | `███████░░░` | 1.33x | 78.82 ms | 3.95 ms | 1830 / 279 ms | 356.3 KiB | 11.25 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang` | PASS | `████░░░░░░` | 0.81x | 128.87 ms | 35.36 ms | 252 / 256 ms | 33.0 KiB | 11.62 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang++` | PASS | `███████░░░` | 1.27x | 82.80 ms | 35.34 ms | 1242 / 1281 ms | 33.7 KiB | 9.48 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `rustc` | PASS | `██████████` | **1.84x** | 56.98 ms | 76.77 ms | 353 / 310 ms | 352.3 KiB | 7.97 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `zig` | PASS | `█████░░░░░` | 0.92x | 113.81 ms | 20.86 ms | 8371 / 9170 ms | 360.6 KiB | 7.92 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `blood` | PASS | `███████░░░` | 1.37x | 76.74 ms | 43.20 ms | 913 / 551 ms | 197.5 KiB | 9.00 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `taut` | PASS | `██████░░░░` | 1.16x | 90.49 ms | 15.97 ms | 905 / 122 ms | 84.3 KiB | 10.81 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `ichor` | PASS | `███████░░░` | 1.35x | 77.94 ms | 4.15 ms | 27 / 31 ms | 64.9 KiB | 11.41 MiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `grace` | PASS | `█████████░` | **1.57x** | 66.68 ms | 2.39 ms | 9 / 9 ms | 65.2 KiB | 7.77 MiB | `730670ab7f3fdbb8` |
| `spectralnorm` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 132.99 ms | 3.95 ms | 250 / 261 ms | 2.22 MiB | 4.56 MiB | `1.274224151` |
| `spectralnorm` | `llgo` | PASS | `███████░░░` | 1.02x | 130.05 ms | 11.09 ms | 224 / 62 ms | 831.0 KiB | 3.05 MiB | `1.274224151` |
| `spectralnorm` | `llgo-o3` | PASS | `███████░░░` | 1.03x | 129.09 ms | 10.95 ms | 225 / 69 ms | 895.5 KiB | 3.11 MiB | `1.274224151` |
| `spectralnorm` | `gantry` | PASS | `██████████` | 1.45x | 91.72 ms | 0.83 ms | 1765 / 244 ms | 356.4 KiB | 2.38 MiB | `1.274224151` |
| `spectralnorm` | `clang` | PASS | `████████░░` | 1.22x | 108.70 ms | 6.83 ms | 284 / 274 ms | 33.0 KiB | 1.80 MiB | `1.274224151` |
| `spectralnorm` | `clang++` | PASS | `████████░░` | 1.21x | 110.22 ms | 10.07 ms | 1248 / 1118 ms | 33.2 KiB | 1.78 MiB | `1.274224151` |
| `spectralnorm` | `rustc` | PASS | `██████████` | 1.40x | 95.03 ms | 3.64 ms | 264 / 219 ms | 368.6 KiB | 2.02 MiB | `1.274224151` |
| `spectralnorm` | `zig` | PASS | `██████████` | 1.42x | 93.80 ms | 2.51 ms | 8614 / 6739 ms | 360.6 KiB | 1.95 MiB | `1.274224151` |
| `spectralnorm` | `blood` | PASS | `██████████` | 1.41x | 94.15 ms | 4.35 ms | 563 / 428 ms | 181.5 KiB | 1.95 MiB | `1.274224151` |
| `spectralnorm` | `taut` | PASS | `█████████░` | 1.25x | 106.75 ms | 4.49 ms | 611 / 130 ms | 67.6 KiB | 1.88 MiB | `1.274224151` |
| `spectralnorm` | `ichor` | PASS | `███████░░░` | 1.02x | 130.97 ms | 0.57 ms | 23 / 22 ms | 48.8 KiB | 1.81 MiB | `1.274224151` |
| `spectralnorm` | `grace` | PASS | `█████████░` | 1.32x | 100.58 ms | 8.56 ms | 10 / 9 ms | 49.0 KiB | 1.98 MiB | `1.274224151` |

<details>
<summary>Sub-benchmark breakdown: <code>binarytrees</code> (Binary Trees Allocation & GC Stress)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `binarytrees` | ns/op ↓ | 19.57 ns/op | 14.19 ns/op | 14.88 ns/op | 20.18 ns/op | 12.80 ns/op | 19.35 ns/op | 17.00 ns/op | 14.80 ns/op | 11.01 ns/op | **6.50 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>json_gzip</code> (Stdlib encoding/json + compress/gzip Round-Trip)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` |
|---|---|---:|---:|---:|---:|
| `json_gzip` | us/op ↓ | 1813.14 us/op | **1001.73 us/op** | 1055.49 us/op | 1473.25 us/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>nbody</code> (N-Body Orbital Simulation (FP64))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `nbody` | ns/op ↓ | 42.85 ns/op | **41.28 ns/op** | 59.02 ns/op | 47.89 ns/op | 50.88 ns/op | 50.68 ns/op | 47.70 ns/op | 61.86 ns/op | 45.43 ns/op | 70.02 ns/op | 114.41 ns/op | 49.16 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sieve_sort_map</code> (Sieve, In-Place Sort & Native HashMap Lookup)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `sieve` | ns/op ↓ | 2.99 ns/op | 3.08 ns/op | 3.56 ns/op | **2.89 ns/op** | 3.57 ns/op | 3.14 ns/op | 3.18 ns/op | 3.85 ns/op | 3.70 ns/op | 4.34 ns/op | 3.07 ns/op | 3.85 ns/op |
| `sort_i64` | ns/op ↓ | 81.18 ns/op | 72.20 ns/op | 69.45 ns/op | 77.46 ns/op | 108.69 ns/op | 25.17 ns/op | 14.59 ns/op | 90.24 ns/op | **10.34 ns/op** | 17.18 ns/op | 26.35 ns/op | 11.13 ns/op |
| `hashmap_lookup` | ns/op ↓ | 40.07 ns/op | 33.60 ns/op | 32.36 ns/op | 19.47 ns/op | 26.07 ns/op | 35.65 ns/op | 24.48 ns/op | 29.05 ns/op | **16.08 ns/op** | 32.58 ns/op | 40.87 ns/op | 35.88 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>spectralnorm</code> (Spectral Norm Eigenvalue Iteration)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `spectralnorm` | ns/op ↓ | 1.39 ns/op | 1.35 ns/op | 1.33 ns/op | **0.96 ns/op** | 1.16 ns/op | 1.14 ns/op | 0.99 ns/op | 0.96 ns/op | 0.97 ns/op | 1.14 ns/op | 1.35 ns/op | 1.02 ns/op |

</details>

## Dimension: Call Dispatch

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `call_dispatch` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 673.26 ms | 59.18 ms | 242 / 189 ms | 2.30 MiB | 10.53 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo` | PASS | `████░░░░░░` | 0.79x | 846.94 ms | 315.78 ms | 271 / 44 ms | 976.6 KiB | 7.59 MiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo-o3` | PASS | `███████░░░` | 1.25x | 538.75 ms | 164.29 ms | 273 / 47 ms | 1.02 MiB | 7.45 MiB | `28ed7b437019a453` |
| `call_dispatch` | `gantry` | PASS | `█████░░░░░` | 0.91x | 735.87 ms | 611.60 ms | 1351 / 121 ms | 425.0 KiB | 3.61 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang` | PASS | `███████░░░` | 1.43x | 470.92 ms | 166.45 ms | 155 / 158 ms | 49.2 KiB | 1.81 MiB | `28ed7b437019a453` |
| `call_dispatch` | `clang++` | PASS | `██████████` | **1.91x** | 352.69 ms | 179.85 ms | 882 / 850 ms | 50.9 KiB | 1.80 MiB | `28ed7b437019a453` |
| `call_dispatch` | `rustc` | PASS | `████████░░` | 1.48x | 455.77 ms | 157.60 ms | 165 / 144 ms | 351.3 KiB | 2.02 MiB | `28ed7b437019a453` |
| `call_dispatch` | `zig` | PASS | `████████░░` | **1.60x** | 422.06 ms | 313.11 ms | 4886 / 5616 ms | 344.5 KiB | 1.95 MiB | `28ed7b437019a453` |

<details>
<summary>Sub-benchmark breakdown: <code>call_dispatch</code> (Callable Dispatch Overhead)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `direct` | ns/op ↓ | 2.01 ns/op | 1.67 ns/op | 1.59 ns/op | 3.62 ns/op | **1.54 ns/op** | 1.62 ns/op | 1.56 ns/op | 1.62 ns/op |
| `func_ptr` | ns/op ↓ | 1.74 ns/op | 1.53 ns/op | 1.60 ns/op | 2.80 ns/op | **1.52 ns/op** | 1.53 ns/op | 1.52 ns/op | 1.72 ns/op |
| `closure_nonescape` | ns/op ↓ | 3.42 ns/op | 1.96 ns/op | 1.89 ns/op | 1.61 ns/op | 1.65 ns/op | **1.28 ns/op** | 1.82 ns/op | 1.55 ns/op |
| `closure_escape` | ns/op ↓ | 4.13 ns/op | 1.96 ns/op | 1.88 ns/op | 4.74 ns/op | 1.52 ns/op | **1.23 ns/op** | 1.52 ns/op | 1.52 ns/op |
| `iface_mono` | ns/op ↓ | 4.90 ns/op | 4.24 ns/op | 1.57 ns/op | 1.64 ns/op | 1.52 ns/op | **1.51 ns/op** | 1.52 ns/op | 1.63 ns/op |
| `iface_mega` | ns/op ↓ | 12.77 ns/op | 20.50 ns/op | 12.72 ns/op | 15.84 ns/op | 10.68 ns/op | 10.05 ns/op | 14.35 ns/op | **7.44 ns/op** |
| `reflect_call` | ns/op ↓ | 552.53 ns/op | 711.35 ns/op | 138.99 ns/op | **76.06 ns/op** | - | - | - | - |

</details>

## Dimension: C FFI Interop

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `cffi_overhead` | `go` | PASS | `█░░░░░░░░░` | `1.00x (ref)` | 240.96 ms | 19.33 ms | 867 / 664 ms | 2.31 MiB | 4.55 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo` | PASS | `███████░░░` | **5.56x** | 43.32 ms | 1.10 ms | 505 / 63 ms | 863.3 KiB | 3.00 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo-o3` | PASS | `███████░░░` | **5.86x** | 41.13 ms | 2.14 ms | 247 / 55 ms | 927.8 KiB | 3.03 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `gantry` | **BUILD_FAIL** | - | - | - | - | 64 ms | - | - | gantry build failed: exit status 1 (ERROR... |
| `cffi_overhead` | `clang` | PASS | `██████████` | **7.91x** | 30.45 ms | 0.44 ms | 259 / 242 ms | 33.0 KiB | 1.75 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `clang++` | PASS | `██████████` | **7.69x** | 31.34 ms | 2.98 ms | 1188 / 1025 ms | 33.0 KiB | 1.77 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `rustc` | PASS | `██████████` | **7.99x** | 30.15 ms | 1.91 ms | 466 / 206 ms | 351.6 KiB | 1.92 MiB | `105ffa5615529c30` |
| `cffi_overhead` | `zig` | PASS | `█████████░` | **7.18x** | 33.56 ms | 1.55 ms | 7639 / 7462 ms | 344.5 KiB | 1.91 MiB | `105ffa5615529c30` |

<details>
<summary>Sub-benchmark breakdown: <code>cffi_overhead</code> (C Interop & Callback Reentrancy Cost)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `cffi_noop` | ns/op ↓ | 22.57 ns/op | 1.76 ns/op | 2.11 ns/op | 1.23 ns/op | 1.11 ns/op | **1.05 ns/op** | 2.04 ns/op |
| `cffi_scalars` | ns/op ↓ | 23.83 ns/op | 2.10 ns/op | 1.94 ns/op | **1.30 ns/op** | 1.36 ns/op | 1.40 ns/op | 1.30 ns/op |
| `cffi_struct_slice` | ns/op ↓ | 91.65 ns/op | 67.83 ns/op | 69.17 ns/op | 68.04 ns/op | 69.46 ns/op | 75.64 ns/op | **67.39 ns/op** |
| `cffi_callback_reentry` | ns/op ↓ | 62.97 ns/op | 13.14 ns/op | 13.07 ns/op | **2.09 ns/op** | 2.09 ns/op | 2.10 ns/op | 2.27 ns/op |

</details>

## Dimension: Concurrency & Net

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `chan_pingpong` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 192.68 ms | 13.93 ms | 301 / 302 ms | 2.22 MiB | 21.41 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo` | PASS | `█████████░` | **1.64x** | 117.71 ms | 7.43 ms | 368 / 84 ms | 895.6 KiB | 7.09 MiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo-o3` | PASS | `█████████░` | **1.68x** | 114.78 ms | 14.53 ms | 341 / 79 ms | 960.1 KiB | 5.08 MiB | `0000009520e10c10` |
| `chan_pingpong` | `gantry` | PASS | `██████████` | **1.85x** | 104.08 ms | 6.70 ms | 2392 / 566 ms | 374.5 KiB | 4.58 MiB | `0000009520e10c10` |
| `chan_pingpong` | `clang++` | PASS | `█░░░░░░░░░` | 0.02x | 9258.63 ms | 1809.04 ms | 1748 / 1624 ms | 35.3 KiB | 2.91 MiB | `0000009520e10c10` |
| `chan_pingpong` | `rustc` | PASS | `█░░░░░░░░░` | 0.02x | 9581.70 ms | 6969.99 ms | 637 / 478 ms | 419.0 KiB | 3.41 MiB | `0000009520e10c10` |
| `chan_pingpong` | `zig` | PASS | `█░░░░░░░░░` | 0.02x | 7878.08 ms | 915.66 ms | 8418 / 8052 ms | 344.5 KiB | 3.12 MiB | `0000009520e10c10` |
| `http_server` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 309.92 ms | 7.52 ms | 2329 / 948 ms | 9.09 MiB | 22.27 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo` | PASS | `████░░░░░░` | 1.01x | 305.40 ms | 30.46 ms | 1750 / 170 ms | 7.44 MiB | 30.30 MiB | `7175e9adfcd7c...` |
| `http_server` | `llgo-o3` | PASS | `███░░░░░░░` | 0.92x | 337.49 ms | 141.06 ms | 795 / 136 ms | 7.68 MiB | 29.45 MiB | `7175e9adfcd7c...` |
| `http_server` | `gantry` | **BUILD_FAIL** | - | - | - | - | 92254 ms | - | - | gantry build failed: exit status 1 (KOVA ... |
| `http_server` | `clang++` | PASS | `███████░░░` | **1.88x** | 164.42 ms | 57.18 ms | 3465 / 3506 ms | 52.8 KiB | 2.92 MiB | `7175e9adfcd7c...` |
| `http_server` | `rustc` | PASS | `██████████` | **2.68x** | 115.67 ms | 4.45 ms | 1134 / 1030 ms | 453.4 KiB | 3.44 MiB | `7175e9adfcd7c...` |
| `sharded_kv` | `go` | PASS | `██████████` | `1.00x (ref)` | 58.51 ms | 5.49 ms | 355 / 214 ms | 2.25 MiB | 7.41 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo` | PASS | `███████░░░` | 0.73x | 80.63 ms | 5.97 ms | 406 / 61 ms | 879.5 KiB | 6.45 MiB | `370332447e05be85` |
| `sharded_kv` | `llgo-o3` | PASS | `████████░░` | 0.84x | 69.80 ms | 4.34 ms | 362 / 345 ms | 944.0 KiB | 6.45 MiB | `370332447e05be85` |
| `sharded_kv` | `gantry` | **BUILD_FAIL** | - | - | - | - | 1659 ms | - | - | gantry build failed: exit status 1 (KOVA ... |
| `sharded_kv` | `clang++` | PASS | `███████░░░` | 0.65x | 89.41 ms | 20.58 ms | 1537 / 1462 ms | 35.0 KiB | 3.77 MiB | `370332447e05be85` |
| `sharded_kv` | `rustc` | PASS | `███████░░░` | 0.72x | 81.48 ms | 19.25 ms | 746 / 337 ms | 386.7 KiB | 5.16 MiB | `370332447e05be85` |
| `sharded_kv` | `zig` | PASS | `█████████░` | 0.87x | 67.58 ms | 3.38 ms | 7364 / 5864 ms | 344.5 KiB | 5.06 MiB | `370332447e05be85` |

<details>
<summary>Sub-benchmark breakdown: <code>chan_pingpong</code> (Channels, Goroutine Fan-Out & Lock Contention)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `chan_unbuf_p1` | ns/op or us/op ↓ | 200.75 ns/op | 68.32 ns/op | **62.73 ns/op** | 103.08 ns/op | 17.69 us/op | 18.26 us/op | 10.64 us/op |
| `chan_unbuf_pn` | ns/op or us/op ↓ | 265.34 ns/op | 86.97 ns/op | **80.33 ns/op** | 107.48 ns/op | 18.10 us/op | 13.80 us/op | 10.52 us/op |
| `chan_buf64_pn` | ns/op or us/op ↓ | 249.96 ns/op | 88.16 ns/op | 76.43 ns/op | **50.45 ns/op** | 13.14 us/op | 14.63 us/op | 13.52 us/op |
| `goroutine_fanout` | ns/op or us/op ↓ | 306.75 ns/op | **230.33 ns/op** | 366.58 ns/op | 1.70 us/op | 11.84 us/op | 23.71 us/op | 16.84 us/op |
| `mutex_atomic_contention` | ns/op ↓ | 46.88 ns/op | 85.76 ns/op | 86.34 ns/op | 15.06 ns/op | 21.30 ns/op | 15.91 ns/op | **10.88 ns/op** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>http_server</code> (Loopback net/http Plaintext & JSON Server)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang++` | `rustc` |
|---|---|---:|---:|---:|---:|---:|
| `http_plaintext` | qps ↑ (p99 us ↓) | 50880 qps (p99=1892us) | 86824 qps (p99=1207us) | 79132 qps (p99=1321us) | **114993 qps (p99=226us)** | 103173 qps (p99=512us) |
| `http_json` | qps ↑ (p99 us ↓) | 38405 qps (p99=3008us) | 72016 qps (p99=1578us) | 89106 qps (p99=1126us) | 107667 qps (p99=356us) | **114440 qps (p99=237us)** |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sharded_kv</code> (64-Shard Concurrent Key-Value Store)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `clang++` | `rustc` | `zig` |
|---|---|---:|---:|---:|---:|---:|---:|
| `sharded_kv` | ns/op ↓ | **16.67 ns/op** | 21.88 ns/op | 20.28 ns/op | 26.64 ns/op | 24.05 ns/op | 19.76 ns/op |

</details>

## Dimension: ISA / SIMD / AI

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `hw_crypto_bits` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 62.30 ms | 96.56 ms | 1168 / 646 ms | 2.53 MiB | 5.06 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo` | PASS | `████████░░` | 1.12x | 55.68 ms | 39.24 ms | 850 / 101 ms | 1.02 MiB | 3.48 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo-o3` | PASS | `███████░░░` | 1.08x | 57.94 ms | 35.54 ms | 272 / 132 ms | 1.08 MiB | 3.64 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `gantry` | PASS | `█░░░░░░░░░` | 0.15x | 429.42 ms | 605.52 ms | 3438 / 324 ms | 796.7 KiB | 3.48 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang` | PASS | `██████████` | 1.44x | 43.34 ms | 5.58 ms | 442 / 250 ms | 32.9 KiB | 1.91 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang++` | PASS | `█████████░` | 1.35x | 46.08 ms | 4.32 ms | 1263 / 1364 ms | 33.1 KiB | 1.91 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `rustc` | PASS | `████░░░░░░` | 0.54x | 115.76 ms | 39.00 ms | 861 / 516 ms | 351.4 KiB | 2.16 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `zig` | PASS | `███░░░░░░░` | 0.50x | 124.67 ms | 25.33 ms | 13845 / 15273 ms | 360.6 KiB | 2.20 MiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `taut` | PASS | `█░░░░░░░░░` | 0.01x | 8543.27 ms | 8505.47 ms | 5261 / 113 ms | 83.9 KiB | 2.50 MiB | `1dfde8833151c5ad` |
| `simd_autovec` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 181.59 ms | 2.44 ms | 2884 / 1401 ms | 2.22 MiB | 5.39 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo` | PASS | `█████████░` | **2.59x** | 70.02 ms | 0.67 ms | 3119 / 588 ms | 830.9 KiB | 3.92 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo-o3` | PASS | `█████████░` | **2.45x** | 74.18 ms | 0.96 ms | 1700 / 569 ms | 895.4 KiB | 3.98 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `gantry` | PASS | `█████░░░░░` | 1.49x | 121.56 ms | 47.43 ms | 9156 / 592 ms | 356.1 KiB | 3.39 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang` | PASS | `██████████` | **2.82x** | 64.32 ms | 14.37 ms | 2926 / 1820 ms | 32.9 KiB | 2.75 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang++` | PASS | `██████████` | **2.87x** | 63.32 ms | 2.61 ms | 12517 / 10074 ms | 33.2 KiB | 2.75 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `rustc` | PASS | `███████░░░` | **2.10x** | 86.37 ms | 24.33 ms | 2801 / 1081 ms | 351.4 KiB | 2.92 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `zig` | PASS | `████░░░░░░` | 1.14x | 159.77 ms | 18.01 ms | 64785 / 5784 ms | 344.4 KiB | 2.88 MiB | `02627fca9c4ad234` |
| `simd_autovec` | `taut` | PASS | `███░░░░░░░` | 0.97x | 187.56 ms | 18.01 ms | 956 / 99 ms | 67.4 KiB | 3.47 MiB | `02627fca9c4ad234` |
| `thinmatmul_ai` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 136.77 ms | 35.12 ms | 309 / 165 ms | 2.22 MiB | 8.66 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo` | PASS | `██████████` | **2.64x** | 51.81 ms | 6.68 ms | 529 / 40 ms | 830.9 KiB | 6.19 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo-o3` | PASS | `█████████░` | **2.39x** | 57.27 ms | 3.35 ms | 241 / 80 ms | 895.4 KiB | 6.25 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `gantry` | PASS | `██████░░░░` | 1.49x | 91.90 ms | 5.09 ms | 1362 / 113 ms | 356.1 KiB | 5.70 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang` | PASS | `██████████` | **2.60x** | 52.55 ms | 37.86 ms | 338 / 237 ms | 33.0 KiB | 5.02 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang++` | PASS | `████████░░` | **2.11x** | 64.70 ms | 49.52 ms | 1886 / 2593 ms | 33.2 KiB | 5.02 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `rustc` | PASS | `██████░░░░` | **1.60x** | 85.50 ms | 39.20 ms | 1055 / 594 ms | 352.0 KiB | 5.22 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `zig` | PASS | `█████░░░░░` | 1.25x | 109.50 ms | 30.58 ms | 19384 / 12962 ms | 344.5 KiB | 5.14 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `blood` | PASS | `████░░░░░░` | 1.11x | 123.33 ms | 36.52 ms | 1463 / 524 ms | 181.3 KiB | 4.64 MiB | `cee18de387890440` |
| `thinmatmul_ai` | `taut` | PASS | `████░░░░░░` | 0.93x | 147.38 ms | 61.91 ms | 1562 / 141 ms | 67.6 KiB | 10.69 MiB | `cee18de387890440` |

<details>
<summary>Sub-benchmark breakdown: <code>hw_crypto_bits</code> (Hardware FMA, Bitmanip, CRC32C, SHA-256 & AES-GCM)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `fma_f64` | ns/op ↓ | 1.61 ns/op | 1.59 ns/op | 1.63 ns/op | 1.62 ns/op | **1.48 ns/op** | 1.60 ns/op | 1.65 ns/op | 1.59 ns/op | 8.32 ns/op |
| `bits_ops` | ns/op ↓ | 6.22 ns/op | 5.43 ns/op | 5.64 ns/op | 5.66 ns/op | 5.36 ns/op | **5.36 ns/op** | 5.62 ns/op | 5.71 ns/op | 5.96 ns/op |
| `crc32c` | ns/op ↓ | 0.11 ns/op | **0.11 ns/op** | 0.11 ns/op | 0.40 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 2.37 ns/op | 2.63 ns/op |
| `sha256` | ns/op ↓ | 0.39 ns/op | 0.39 ns/op | **0.38 ns/op** | 2.15 ns/op | - | - | 2.77 ns/op | 0.38 ns/op | 309.60 ns/op |
| `aes_gcm` | ns/op ↓ | 0.15 ns/op | 0.14 ns/op | **0.14 ns/op** | 12.19 ns/op | - | - | - | 0.25 ns/op | - |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>simd_autovec</code> (Pure-Scalar SIMD Auto-Vectorization)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `dot_f64` | ns/op ↓ | 0.26 ns/op | 0.26 ns/op | 0.27 ns/op | 0.22 ns/op | 0.33 ns/op | 0.31 ns/op | 0.35 ns/op | **0.20 ns/op** | 0.20 ns/op |
| `dot_f32` | ns/op ↓ | 0.27 ns/op | 0.24 ns/op | 0.25 ns/op | 0.24 ns/op | 0.26 ns/op | 0.24 ns/op | 0.25 ns/op | **0.20 ns/op** | 0.65 ns/op |
| `saxpy_f32` | ns/op ↓ | 0.28 ns/op | 0.05 ns/op | 0.05 ns/op | **0.05 ns/op** | 0.05 ns/op | 0.05 ns/op | 0.05 ns/op | 0.29 ns/op | 0.51 ns/op |
| `sum_i32` | ns/op ↓ | 0.28 ns/op | 0.04 ns/op | **0.04 ns/op** | 0.05 ns/op | 0.04 ns/op | 0.04 ns/op | 0.04 ns/op | 0.29 ns/op | 0.19 ns/op |
| `ascii_upper` | ns/op ↓ | 0.47 ns/op | 0.15 ns/op | 0.15 ns/op | 0.53 ns/op | **0.08 ns/op** | 0.08 ns/op | 0.16 ns/op | 0.36 ns/op | 0.50 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>thinmatmul_ai</code> (AI/SIMD ThinMatmul FP32 GEMM, Squared ReLU & Softmax)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `gemm_f32` | ns/op ↓ | 0.19 ns/op | 0.05 ns/op | 0.05 ns/op | **0.04 ns/op** | 0.06 ns/op | 0.05 ns/op | 0.06 ns/op | 0.14 ns/op | 0.06 ns/op | 0.27 ns/op |
| `relu2_gate` | ns/op ↓ | 0.54 ns/op | 0.08 ns/op | **0.08 ns/op** | 0.61 ns/op | 0.08 ns/op | 0.08 ns/op | 0.14 ns/op | 0.28 ns/op | 0.08 ns/op | 0.54 ns/op |
| `softmax_rows` | ns/op ↓ | 7.00 ns/op | 4.54 ns/op | 4.84 ns/op | 4.92 ns/op | 3.69 ns/op | 2.96 ns/op | 2.73 ns/op | **2.23 ns/op** | 2.44 ns/op | 6.57 ns/op |

</details>

## Dimension: Toolchain & Footprint

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Stripped Size (↓) | Peak RSS (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `minimal_cli` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 12.55 ms | 2.89 ms | 1106 / 725 ms | 2.22 MiB | 4.61 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo` | PASS | `████░░░░░░` | 1.31x | 9.57 ms | 2.87 ms | 869 / 120 ms | 830.9 KiB | 2.98 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo-o3` | PASS | `█████░░░░░` | **1.56x** | 8.06 ms | 3.08 ms | 240 / 127 ms | 895.4 KiB | 2.98 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `gantry` | PASS | `████████░░` | **2.49x** | 5.03 ms | 3.85 ms | 3016 / 301 ms | 356.3 KiB | 2.30 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang` | PASS | `█████████░` | **2.77x** | 4.54 ms | 5.51 ms | 555 / 391 ms | 32.8 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang++` | PASS | `███████░░░` | **2.18x** | 5.77 ms | 2.22 ms | 2315 / 2331 ms | 32.9 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `rustc` | PASS | `██████████` | **3.01x** | 4.18 ms | 1.67 ms | 1289 / 490 ms | 351.9 KiB | 1.94 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `zig` | PASS | `██████░░░░` | **1.85x** | 6.79 ms | 1.59 ms | 9498 / 13607 ms | 344.5 KiB | 1.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `blood` | PASS | `███████░░░` | **2.25x** | 5.58 ms | 2.45 ms | 608 / 460 ms | 165.1 KiB | 1.89 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `taut` | PASS | `████████░░` | **2.36x** | 5.31 ms | 0.62 ms | 798 / 183 ms | 50.7 KiB | 1.83 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `ichor` | PASS | `█████████░` | **2.75x** | 4.56 ms | 2.32 ms | 29 / 19 ms | 48.8 KiB | 1.73 MiB | `6583cf10576e82d4` |
| `minimal_cli` | `grace` | PASS | `█████░░░░░` | 1.40x | 8.96 ms | 1.82 ms | 24 / 28 ms | 49.0 KiB | 1.86 MiB | `6583cf10576e82d4` |

<details>
<summary>Sub-benchmark breakdown: <code>minimal_cli</code> (Minimal CLI Binary Size, Build Speed & Cold-Start)</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `gantry` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` | `ichor` | `grace` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `cold_start` | ns/op ↓ | 7.22 ns/op | 4.22 ns/op | 6.35 ns/op | 4.20 ns/op | 4.20 ns/op | **4.12 ns/op** | 4.12 ns/op | 4.26 ns/op | 6.19 ns/op | 4.12 ns/op | 4.40 ns/op | 6.20 ns/op |

</details>

## Dimension: WebAssembly (Wasm32)

| Benchmark | Compiler | Status | Relative Speed (↑) | Speedup vs Go (x ↑) | Median Time (ms ↓) | IQR (ms ↓) | Build Cold / Warm (ms ↓) | Wasm Raw (↓) | Wasm Gzip (-9) (↓) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `wasm_kernel` | `go` | PASS | `█████████░` | `1.00x (ref)` | 62.90 ms | 122.31 ms | 1136 / 462 ms | 2.40 MiB | 724.0 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo` | PASS | `███████░░░` | 0.78x | 81.08 ms | 38.39 ms | 520 / 71 ms | 576.8 KiB | 205.3 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo-o3` | PASS | `███████░░░` | 0.73x | 85.88 ms | 91.53 ms | 128 / 126 ms | 600.2 KiB | 209.9 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `rustc` | **BUILD_FAIL** | - | - | - | - | 40 ms | - | - | rustc build failed: exit status 1 (error[... |
| `wasm_kernel` | `zig` | PASS | `██████████` | 1.10x | 57.40 ms | 243.10 ms | 2020 / 2096 ms | 1022.3 KiB | 312.6 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `taut` | **RUN_FAIL** | - | - | - | - | 5727 ms | - | - | exec wasm_kernel__taut.wasm: exit status ... |

<details>
<summary>Sub-benchmark breakdown: <code>wasm_kernel</code> (Wasm32 Compute Kernel (Sieve, Record Filter & FNV-1a))</summary>

| Subcase | Unit / Goal | `go` | `llgo` | `llgo-o3` | `zig` |
|---|---|---:|---:|---:|---:|
| `wasm_kernel` | ns/op ↓ | 10.96 ns/op | 15.75 ns/op | 9.11 ns/op | **8.93 ns/op** |

</details>

## Hardware ISA Audit Matrix (`arm64`, `llvm-objdump`)

| Rule | Benchmark | Feature | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `gantry` | `grace` | `ichor` | `taut` |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `autovec-dot-f64` | `simd_autovec` | SIMD FP64 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.2d x2, fmul.2d x4) | **PASS** (fmla.2d x2, fmul.2d x4) | **PASS** (fmul.2d x16) | **PASS** (fmla.2d x2, fmul.2d x20) | **PASS** (fadd.2d x2, fmul.2d x18) | **PASS** (fadd.2d x3, fmul.2d x2) | - | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | - | MISSING |
| `autovec-dot-f32` | `simd_autovec` | SIMD FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fadd.4s x1, fmla.4s x1, fmul.4s x5) | **PASS** (fadd.4s x1, fmla.4s x1, fmul.4s x5) | **PASS** (fmul.4s x16) | **PASS** (fmul.4s x25) | **PASS** (fadd.4s x2, fmul.4s x21) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | - | MISSING |
| `autovec-saxpy-f32` | `simd_autovec` | SIMD SAXPY FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x5) | **PASS** (fadd.4s x5, fmul.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | **PASS** (fadd.4s x5, fmul.4s x5) | - | - | FALLBACK (scalar/software fallback (0/2 hw ops)) |
| `autovec-sum-i32` | `simd_autovec` | SIMD Int32 Sum Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | **PASS** (add.4s x8, addv.4s x1) | - | - | MISSING |
| `autovec-ascii-upper` | `simd_autovec` | SIMD Byte Scan / ASCII Uppercase Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x2, cmhi.16b x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-fma` | `hw_crypto_bits` | Hardware Fused Multiply-Add (FMA) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | - | **PASS** (fmadd x1) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-bits-popcnt` | `hw_crypto_bits` | Hardware Bitmanip (POPCNT/CNT, CLZ/LZCNT, RBIT/TZCNT) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | - | **PASS** (clz x2, cnt.8b x1, rbit x1) |
| `hw-crc32c` | `hw_crypto_bits` | Hardware CRC32C (Castagnoli) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cx x1) | **PASS** (crc32cb x8, crc32cx x1) | **PASS** (crc32cb x14, crc32cx x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-sha256` | `hw_crypto_bits` | Hardware SHA-256 | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | MISSING | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | FALLBACK (scalar/software fallback (0/1 hw ops)) |
| `hw-aes-gcm` | `hw_crypto_bits` | Hardware AES / GCM | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | MISSING | MISSING | MISSING | **PASS** (aese x153, aesmc x130, pmull x50, pmull2 x12) | - | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | - | MISSING |

