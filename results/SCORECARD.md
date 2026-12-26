# LLGo Multi-Compiler Benchmark Scorecard

| Field | Value |
|---|---|
| **Timestamp (UTC)** | `2026-12-26T07:50:46Z` |
| **Platform** | `darwin/arm64` |
| **Host CPU** | Apple M4 Max |
| **Methodology** | Interleaved alternating runs=`5`, warmup=`1`, quick=`false` |
| **Zero-Hack Checksum Parity** | **PASS (15/15 benchmarks bit-identical, 0 mismatches)** |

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
    y-axis "Speedup (x)" 0 --> 2.00
    bar [1.00, 1.58, 1.55, 1.23, 1.76, 1.37, 1.40, 1.13, 1.65, 0.87]
```

```mermaid
xychart-beta
    title "Median Stripped Binary Size in KiB (lower is better)"
    x-axis ["go", "llgo", "llgo-o3", "marmot", "clang", "clang++", "rustc", "zig", "blood", "taut"]
    y-axis "Size (KiB)" 0 --> 3000
    bar [2276.5, 1008.6, 1064.8, 731.1, 33.0, 33.2, 352.0, 344.5, 214.2, 67.7]
```

## Competitor Toolchain Matrix

| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go | Median Build | Median Binary | Wasm |
|---|---|---|---|---:|---:|---:|---:|---|
| **Go (gc)** (`go`) | `go` | Go | `go version go1.27.4 darwin/arm64` | 15/15 | **1.00x** | 247 ms | 2.22 MiB | yes |
| **LLGo (-O2)** (`llgo`) | `go` | Go | `llgo version dev (darwin/arm64, clang=Homebrew clang ...` | 14/15 | **1.58x** | 661 ms | 1008.6 KiB | yes |
| **LLGo (-O3)** (`llgo-o3`) | `go` | Go | `llgo version dev (darwin/arm64, clang=Homebrew clang ...` | 14/15 | **1.55x** | 663 ms | 1.04 MiB | yes |
| **Marmot (MLIR)** (`marmot`) | `go` | Go | `marmot v0.2.0 (f1b09e418f6b, 2026-12-19)` | 15/15 | **1.23x** | 1304 ms | 731.1 KiB | yes |
| **TinyGo** (`tinygo`) | `go` | Go | `tinygo version 0.39.0 darwin/arm64 (using go version ...` | 0/15 | - | - | - | yes |
| **GCCGo** (`gccgo`) | `go` | Go | **UNAVAILABLE** (Install GCC with Go frontend (e.g. apt instal...) | - | - | - | - | no |
| **Clang (C)** (`clang`) | `systems` | C | `Homebrew clang version 23.1.7` | 10/10 | **1.76x** | 166 ms | 33.0 KiB | no |
| **Clang++ (C++20)** (`clang++`) | `systems` | C++ | `Homebrew clang version 23.1.7` | 13/13 | **1.37x** | 452 ms | 33.2 KiB | no |
| **Rust (rustc)** (`rustc`) | `systems` | Rust | `rustc 1.100.0 (0ef1bc386 2026-11-09)` | 13/14 | **1.40x** | 232 ms | 352.0 KiB | yes |
| **Zig** (`zig`) | `systems` | Zig | `0.16.0` | 13/13 | **1.13x** | 4878 ms | 344.5 KiB | yes |
| **Blood** (`blood`) | `systems` | Blood | `blood 0.0.23 (#d1b78d0b, store vintage #ce5d0f30)` | 5/5 | **1.65x** | 410 ms | 214.2 KiB | yes |
| **Taut** (`taut`) | `verified` | Taut | `taut 0.6.1` | 5/6 | **0.87x** | 547 ms | 67.7 KiB | yes |
| **Kova (KIR)** (`kova`) | `verified` | KIR | `kova 1.3.4` | - | - | - | - | yes |
| **Mojo** (`mojo`) | `systems` | Mojo | **UNAVAILABLE** (Install Modular Mojo SDK (https://docs.modula...) | - | - | - | - | no |
| **Rattle** (`rattle`) | `systems` | Rattle | **UNAVAILABLE** (Install rattle toolchain into ~/.local/bin/ra...) | - | - | - | - | no |
| **PRPL** (`prpl`) | `verified` | PRPL | **UNAVAILABLE** (Install prpl toolchain into ~/.local/bin/prpl) | - | - | - | - | no |

## Dimension: Compute

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Stripped | Peak RSS | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `binarytrees` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 402.43 | 20.84 | 272 / 286 | 2.22 MiB | 31776 KiB | `14985902` |
| `binarytrees` | `llgo` | PASS | `█████████░` | **2.11x** | 190.74 | 3.66 | 2067 / 89 | 1000.6 KiB | 24592 KiB | `14985902` |
| `binarytrees` | `llgo-o3` | PASS | `██████████` | **2.16x** | 186.27 | 2.27 | 2129 / 92 | 1.02 MiB | 24640 KiB | `14985902` |
| `binarytrees` | `marmot` | PASS | `█████░░░░░` | 1.21x | 331.51 | 6.74 | 1304 / 54 | 731.0 KiB | 11536 KiB | `14985902` |
| `binarytrees` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 31 | - | - | tinygo build failed: exit status 1 (requi... |
| `binarytrees` | `clang` | PASS | `██████████` | **2.23x** | 180.69 | 11.31 | 154 / 149 | 32.9 KiB | 5936 KiB | `14985902` |
| `binarytrees` | `clang++` | PASS | `███████░░░` | **1.50x** | 267.44 | 21.59 | 384 / 381 | 33.1 KiB | 5936 KiB | `14985902` |
| `binarytrees` | `rustc` | PASS | `████████░░` | **1.83x** | 219.39 | 17.51 | 150 / 143 | 352.0 KiB | 6144 KiB | `14985902` |
| `binarytrees` | `zig` | PASS | `█████████░` | **2.08x** | 193.22 | 0.73 | 4782 / 4966 | 344.4 KiB | 6112 KiB | `14985902` |
| `json_gzip` | `go` | PASS | `██████░░░░` | `1.00x (ref)` | 29.44 | 10.26 | 321 / 287 | 3.67 MiB | 10656 KiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo` | PASS | `█████████░` | 1.38x | 21.33 | 4.10 | 3602 / 96 | 3.03 MiB | 9312 KiB | `49eab9ef112d6c85` |
| `json_gzip` | `llgo-o3` | PASS | `██████████` | **1.54x** | 19.11 | 0.58 | 3556 / 95 | 3.14 MiB | 9360 KiB | `49eab9ef112d6c85` |
| `json_gzip` | `marmot` | PASS | `██████████` | 1.48x | 19.86 | 4.59 | 4694 / 52 | 1.47 MiB | 7216 KiB | `49eab9ef112d6c85` |
| `json_gzip` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 48 | - | - | tinygo build failed: exit status 1 (requi... |
| `nbody` | `go` | PASS | `██████████` | `1.00x (ref)` | 194.58 | 6.75 | 247 / 242 | 2.22 MiB | 4640 KiB | `-0.169075164_...` |
| `nbody` | `llgo` | PASS | `██████████` | 1.01x | 193.19 | 9.93 | 622 / 94 | 1000.6 KiB | 2864 KiB | `-0.169075164_...` |
| `nbody` | `llgo-o3` | PASS | `███████░░░` | 0.67x | 292.19 | 1.90 | 642 / 86 | 1.02 MiB | 2880 KiB | `-0.169075164_...` |
| `nbody` | `marmot` | PASS | `█████░░░░░` | 0.53x | 369.15 | 13.39 | 221 / 77 | 731.1 KiB | 3184 KiB | `-0.169075164_...` |
| `nbody` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 34 | - | - | tinygo build failed: exit status 1 (requi... |
| `nbody` | `clang` | PASS | `██████░░░░` | 0.58x | 336.17 | 0.70 | 168 / 165 | 32.9 KiB | 1776 KiB | `-0.169075164_...` |
| `nbody` | `clang++` | PASS | `██████░░░░` | 0.59x | 332.07 | 6.25 | 396 / 393 | 32.9 KiB | 1776 KiB | `-0.169075164_...` |
| `nbody` | `rustc` | PASS | `██████████` | 1.00x | 194.30 | 1.91 | 203 / 221 | 368.5 KiB | 1968 KiB | `-0.169075164_...` |
| `nbody` | `zig` | PASS | `██████████` | 1.00x | 194.27 | 7.54 | 4954 / 5020 | 360.6 KiB | 1984 KiB | `-0.169075164_...` |
| `nbody` | `blood` | PASS | `██████████` | 0.98x | 199.28 | 4.93 | 706 / 577 | 214.2 KiB | 1968 KiB | `-0.169075164_...` |
| `nbody` | `taut` | PASS | `███░░░░░░░` | 0.32x | 598.85 | 21.35 | 547 / 105 | 67.7 KiB | 1888 KiB | `-0.169075164_...` |
| `sieve_sort_map` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 65.61 | 1.78 | 187 / 178 | 2.22 MiB | 14368 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo` | PASS | `█████░░░░░` | 1.05x | 62.25 | 0.61 | 701 / 66 | 1000.1 KiB | 7488 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `llgo-o3` | PASS | `█████░░░░░` | 1.05x | 62.36 | 0.50 | 685 / 71 | 1.04 MiB | 7536 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `marmot` | PASS | `████████░░` | **1.78x** | 36.92 | 0.21 | 1421 / 68 | 731.1 KiB | 15040 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 27 | - | - | tinygo build failed: exit status 1 (requi... |
| `sieve_sort_map` | `clang` | PASS | `████░░░░░░` | 1.03x | 63.97 | 0.14 | 159 / 169 | 33.0 KiB | 11888 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `clang++` | PASS | `██████░░░░` | 1.47x | 44.49 | 0.29 | 526 / 473 | 33.7 KiB | 9696 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `rustc` | PASS | `████████░░` | **1.84x** | 35.69 | 0.29 | 238 / 211 | 352.3 KiB | 8160 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `zig` | PASS | `████░░░░░░` | 0.99x | 66.08 | 0.75 | 4487 / 4306 | 360.6 KiB | 8144 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `blood` | PASS | `██████████` | **2.32x** | 28.27 | 0.24 | 410 / 402 | 246.6 KiB | 9232 KiB | `730670ab7f3fdbb8` |
| `sieve_sort_map` | `taut` | PASS | `██████░░░░` | 1.44x | 45.63 | 1.73 | 2216 / 65 | 84.5 KiB | 13984 KiB | `730670ab7f3fdbb8` |
| `spectralnorm` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 83.43 | 0.14 | 148 / 144 | 2.22 MiB | 4752 KiB | `1.274224151` |
| `spectralnorm` | `llgo` | PASS | `████████░░` | 1.06x | 78.52 | 0.25 | 154 / 49 | 1000.6 KiB | 2896 KiB | `1.274224151` |
| `spectralnorm` | `llgo-o3` | PASS | `████████░░` | 1.06x | 78.94 | 0.28 | 143 / 52 | 1.02 MiB | 2928 KiB | `1.274224151` |
| `spectralnorm` | `marmot` | PASS | `████████░░` | 1.06x | 78.99 | 0.22 | 691 / 46 | 731.1 KiB | 3216 KiB | `1.274224151` |
| `spectralnorm` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 24 | - | - | tinygo build failed: exit status 1 (requi... |
| `spectralnorm` | `clang` | PASS | `█████████░` | 1.21x | 68.76 | 0.32 | 131 / 131 | 33.0 KiB | 1824 KiB | `1.274224151` |
| `spectralnorm` | `clang++` | PASS | `█████████░` | 1.21x | 68.99 | 0.11 | 345 / 338 | 33.2 KiB | 1840 KiB | `1.274224151` |
| `spectralnorm` | `rustc` | PASS | `██████████` | 1.39x | 59.85 | 0.47 | 125 / 124 | 368.6 KiB | 2032 KiB | `1.274224151` |
| `spectralnorm` | `zig` | PASS | `██████████` | 1.40x | 59.42 | 0.34 | 4177 / 4137 | 360.6 KiB | 2016 KiB | `1.274224151` |
| `spectralnorm` | `blood` | PASS | `██████████` | 1.40x | 59.74 | 0.34 | 368 / 369 | 214.3 KiB | 2016 KiB | `1.274224151` |
| `spectralnorm` | `taut` | PASS | `████████░░` | 1.18x | 70.97 | 1.42 | 348 / 70 | 67.7 KiB | 2112 KiB | `1.274224151` |

<details>
<summary>Sub-benchmark breakdown: <code>binarytrees</code> (Binary Trees Allocation & GC Stress)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `binarytrees` | 26.59 ns/op | 12.44 ns/op | 12.06 ns/op | 21.88 ns/op | 11.77 ns/op | 17.46 ns/op | 14.29 ns/op | 12.63 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>json_gzip</code> (Stdlib encoding/json + compress/gzip Round-Trip)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` |
|---|---:|---:|---:|---:|
| `json_gzip` | 1558.66 us/op | 954.38 us/op | 923.00 us/op | 886.88 us/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>nbody</code> (N-Body Orbital Simulation (FP64))</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `nbody` | 38.04 ns/op | 37.94 ns/op | 57.17 ns/op | 72.73 ns/op | 66.31 ns/op | 65.86 ns/op | 38.25 ns/op | 37.91 ns/op | 39.11 ns/op | 118.28 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sieve_sort_map</code> (Sieve, In-Place Sort & Native HashMap Lookup)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `sieve` | 1.87 ns/op | 2.22 ns/op | 2.24 ns/op | 2.08 ns/op | 2.08 ns/op | 2.06 ns/op | 2.09 ns/op | 2.21 ns/op | 2.23 ns/op | 2.83 ns/op |
| `sort_i64` | 55.11 ns/op | 50.66 ns/op | 49.96 ns/op | 6.76 ns/op | 70.67 ns/op | 16.05 ns/op | 9.73 ns/op | 61.75 ns/op | 5.98 ns/op | 14.64 ns/op |
| `hashmap_lookup` | 22.51 ns/op | 21.43 ns/op | 21.54 ns/op | 18.46 ns/op | 14.63 ns/op | 22.04 ns/op | 16.67 ns/op | 19.71 ns/op | 11.10 ns/op | 19.91 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>spectralnorm</code> (Spectral Norm Eigenvalue Iteration)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `spectralnorm` | 0.89 ns/op | 0.84 ns/op | 0.85 ns/op | 0.84 ns/op | 0.73 ns/op | 0.74 ns/op | 0.63 ns/op | 0.63 ns/op | 0.63 ns/op | 0.76 ns/op |

</details>

## Dimension: Call Dispatch

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Stripped | Peak RSS | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `call_dispatch` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 360.18 | 41.25 | 211 / 201 | 2.30 MiB | 9008 KiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo` | PASS | `███████░░░` | 1.00x | 359.92 | 9.20 | 2051 / 74 | 1.03 MiB | 7728 KiB | `28ed7b437019a453` |
| `call_dispatch` | `llgo-o3` | PASS | `███████░░░` | 1.00x | 359.76 | 13.89 | 2051 / 70 | 1.09 MiB | 7664 KiB | `28ed7b437019a453` |
| `call_dispatch` | `marmot` | PASS | `█████████░` | 1.18x | 305.63 | 33.37 | 2724 / 64 | 828.2 KiB | 7344 KiB | `28ed7b437019a453` |
| `call_dispatch` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 35 | - | - | tinygo build failed: exit status 1 (requi... |
| `call_dispatch` | `clang` | PASS | `█████████░` | 1.26x | 286.71 | 22.97 | 181 / 158 | 49.2 KiB | 1856 KiB | `28ed7b437019a453` |
| `call_dispatch` | `clang++` | PASS | `██████████` | 1.30x | 276.06 | 20.78 | 552 / 600 | 50.9 KiB | 1856 KiB | `28ed7b437019a453` |
| `call_dispatch` | `rustc` | PASS | `██████████` | 1.32x | 273.62 | 41.69 | 207 / 211 | 351.3 KiB | 2032 KiB | `28ed7b437019a453` |
| `call_dispatch` | `zig` | PASS | `██████████` | 1.36x | 264.87 | 34.95 | 5892 / 5505 | 344.5 KiB | 2032 KiB | `28ed7b437019a453` |

<details>
<summary>Sub-benchmark breakdown: <code>call_dispatch</code> (Callable Dispatch Overhead)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `direct` | 1.63 ns/op | 1.37 ns/op | 1.40 ns/op | 1.41 ns/op | 1.43 ns/op | 1.39 ns/op | 1.41 ns/op | 1.59 ns/op |
| `func_ptr` | 1.53 ns/op | 1.30 ns/op | 1.40 ns/op | 1.49 ns/op | 1.51 ns/op | 1.36 ns/op | 1.35 ns/op | 1.53 ns/op |
| `closure_nonescape` | 1.78 ns/op | 1.67 ns/op | 1.69 ns/op | 1.66 ns/op | 1.40 ns/op | 1.11 ns/op | 1.59 ns/op | 1.32 ns/op |
| `closure_escape` | 1.85 ns/op | 1.68 ns/op | 1.69 ns/op | 1.66 ns/op | 1.38 ns/op | 1.09 ns/op | 1.34 ns/op | 1.34 ns/op |
| `iface_mono` | 1.50 ns/op | 1.34 ns/op | 1.33 ns/op | 1.37 ns/op | 1.38 ns/op | 1.53 ns/op | 1.44 ns/op | 1.39 ns/op |
| `iface_mega` | 7.02 ns/op | 6.21 ns/op | 6.08 ns/op | 6.52 ns/op | 6.55 ns/op | 7.20 ns/op | 6.22 ns/op | 6.09 ns/op |
| `reflect_call` | 172.18 ns/op | 422.70 ns/op | 403.69 ns/op | 62.43 ns/op | - | - | - | - |

</details>

## Dimension: C FFI Interop

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Stripped | Peak RSS | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `cffi_overhead` | `go` | PASS | `█░░░░░░░░░` | `1.00x (ref)` | 188.88 | 11.74 | 692 / 513 | 2.31 MiB | 4800 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo` | PASS | `███████░░░` | **5.25x** | 35.96 | 3.15 | 2325 / 60 | 1016.5 KiB | 2832 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `llgo-o3` | PASS | `███████░░░` | **5.65x** | 33.46 | 1.04 | 2060 / 78 | 1.04 MiB | 2912 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `marmot` | PASS | `███░░░░░░░` | **2.52x** | 74.98 | 6.06 | 447 / 87 | 731.2 KiB | 3136 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 25 | - | - | tinygo build failed: exit status 1 (requi... |
| `cffi_overhead` | `clang` | PASS | `██████████` | **7.84x** | 24.10 | 1.01 | 201 / 194 | 33.0 KiB | 1808 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `clang++` | PASS | `█████████░` | **7.05x** | 26.78 | 1.85 | 483 / 415 | 33.0 KiB | 1808 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `rustc` | PASS | `██████████` | **8.01x** | 23.58 | 5.34 | 232 / 151 | 351.6 KiB | 1968 KiB | `105ffa5615529c30` |
| `cffi_overhead` | `zig` | PASS | `█████████░` | **7.31x** | 25.85 | 3.95 | 4878 / 5185 | 344.5 KiB | 1968 KiB | `105ffa5615529c30` |

<details>
<summary>Sub-benchmark breakdown: <code>cffi_overhead</code> (C Interop & Callback Reentrancy Cost)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `cffi_noop` | 15.82 ns/op | 1.69 ns/op | 1.60 ns/op | 6.33 ns/op | 0.87 ns/op | 0.91 ns/op | 0.87 ns/op | 1.44 ns/op |
| `cffi_scalars` | 19.75 ns/op | 1.48 ns/op | 1.48 ns/op | 6.45 ns/op | 1.15 ns/op | 1.15 ns/op | 1.15 ns/op | 1.15 ns/op |
| `cffi_struct_slice` | 74.15 ns/op | 57.40 ns/op | 56.99 ns/op | 62.97 ns/op | 56.89 ns/op | 61.96 ns/op | 57.46 ns/op | 56.80 ns/op |
| `cffi_callback_reentry` | 52.70 ns/op | 12.36 ns/op | 12.81 ns/op | 16.74 ns/op | 1.74 ns/op | 1.73 ns/op | 1.73 ns/op | 1.88 ns/op |

</details>

## Dimension: Concurrency & Net

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Stripped | Peak RSS | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `chan_pingpong` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 176.40 | 16.76 | 144 / 143 | 2.22 MiB | 8192 KiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo` | PASS | `██████████` | **2.73x** | 64.71 | 0.99 | 427 / 51 | 1.01 MiB | 4832 KiB | `0000009520e10c10` |
| `chan_pingpong` | `llgo-o3` | PASS | `██████████` | **2.75x** | 64.21 | 0.21 | 391 / 51 | 1.07 MiB | 4912 KiB | `0000009520e10c10` |
| `chan_pingpong` | `marmot` | PASS | `█████░░░░░` | 1.32x | 133.70 | 2.43 | 1757 / 46 | 779.4 KiB | 5584 KiB | `0000009520e10c10` |
| `chan_pingpong` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 24 | - | - | tinygo build failed: exit status 1 (requi... |
| `chan_pingpong` | `clang++` | PASS | `█░░░░░░░░░` | 0.06x | 2976.35 | 96.61 | 436 / 433 | 35.3 KiB | 3008 KiB | `0000009520e10c10` |
| `chan_pingpong` | `rustc` | PASS | `█░░░░░░░░░` | 0.07x | 2391.27 | 120.24 | 251 / 236 | 419.0 KiB | 3536 KiB | `0000009520e10c10` |
| `chan_pingpong` | `zig` | PASS | `█░░░░░░░░░` | 0.07x | 2684.24 | 1076.52 | 4097 / 4126 | 344.5 KiB | 3536 KiB | `0000009520e10c10` |
| `http_server` | `go` | PASS | `██░░░░░░░░` | `1.00x (ref)` | 537.83 | 6.95 | 450 / 286 | 9.09 MiB | 21168 KiB | `7175e9adfcd7c...` |
| `http_server` | `llgo` | PASS | `████░░░░░░` | **2.20x** | 244.10 | 42.67 | 8517 / 98 | 10.14 MiB | 24784 KiB | `7175e9adfcd7c...` |
| `http_server` | `llgo-o3` | PASS | `████░░░░░░` | **2.14x** | 251.38 | 61.32 | 8801 / 105 | 10.41 MiB | 25552 KiB | `7175e9adfcd7c...` |
| `http_server` | `marmot` | PASS | `███░░░░░░░` | 1.35x | 396.99 | 42.42 | 8603 / 55 | 4.88 MiB | 16016 KiB | `7175e9adfcd7c...` |
| `http_server` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 25 | - | - | tinygo build failed: exit status 1 (requi... |
| `http_server` | `clang++` | PASS | `██████████` | **5.38x** | 99.92 | 3.26 | 573 / 580 | 52.8 KiB | 2976 KiB | `7175e9adfcd7c...` |
| `http_server` | `rustc` | PASS | `█████████░` | **4.86x** | 110.78 | 32.48 | 359 / 346 | 453.4 KiB | 3584 KiB | `7175e9adfcd7c...` |
| `sharded_kv` | `go` | PASS | `████████░░` | `1.00x (ref)` | 84.42 | 6.61 | 202 / 207 | 2.25 MiB | 8096 KiB | `370332447e05be85` |
| `sharded_kv` | `llgo` | PASS | `██████░░░░` | 0.73x | 115.81 | 9.52 | 227 / 84 | 1.01 MiB | 6672 KiB | `370332447e05be85` |
| `sharded_kv` | `llgo-o3` | PASS | `██████░░░░` | 0.70x | 121.46 | 4.70 | 233 / 84 | 1.07 MiB | 6704 KiB | `370332447e05be85` |
| `sharded_kv` | `marmot` | PASS | `████████░░` | 0.99x | 85.44 | 7.30 | 2309 / 53 | 763.3 KiB | 6128 KiB | `370332447e05be85` |
| `sharded_kv` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 29 | - | - | tinygo build failed: exit status 1 (requi... |
| `sharded_kv` | `clang++` | PASS | `█████░░░░░` | 0.68x | 124.82 | 17.33 | 547 / 536 | 35.0 KiB | 3920 KiB | `370332447e05be85` |
| `sharded_kv` | `rustc` | PASS | `██████░░░░` | 0.71x | 118.55 | 15.19 | 265 / 268 | 386.7 KiB | 5296 KiB | `370332447e05be85` |
| `sharded_kv` | `zig` | PASS | `██████████` | 1.23x | 68.64 | 16.50 | 4905 / 4632 | 344.5 KiB | 5184 KiB | `370332447e05be85` |

<details>
<summary>Sub-benchmark breakdown: <code>chan_pingpong</code> (Channels, Goroutine Fan-Out & Lock Contention)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|
| `chan_unbuf_p1` | 148.80 ns/op | 51.44 ns/op | 48.41 ns/op | 122.57 ns/op | 4.84 us/op | 3.64 us/op | 4.14 us/op |
| `chan_unbuf_pn` | 175.34 ns/op | 66.36 ns/op | 62.49 ns/op | 142.38 ns/op | 4.87 us/op | 3.67 us/op | 4.18 us/op |
| `chan_buf64_pn` | 177.19 ns/op | 60.29 ns/op | 58.81 ns/op | 175.97 ns/op | 4.43 us/op | 3.77 us/op | 4.07 us/op |
| `goroutine_fanout` | 161.63 ns/op | 1.12 us/op | 1.10 us/op | 233.46 ns/op | 6.69 us/op | 9.91 us/op | 11.46 us/op |
| `mutex_atomic_contention` | 110.48 ns/op | 7.45 ns/op | 7.43 ns/op | 57.94 ns/op | 19.74 ns/op | 20.93 ns/op | 11.58 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>http_server</code> (Loopback net/http Plaintext & JSON Server)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang++` | `rustc` |
|---|---:|---:|---:|---:|---:|---:|
| `http_plaintext` | 25364 qps (p99=1721us) | 69465 qps (p99=1323us) | 76052 qps (p99=1338us) | 26945 qps (p99=2635us) | 130889 qps (p99=256us) | 108057 qps (p99=282us) |
| `http_json` | 22033 qps (p99=2025us) | 72025 qps (p99=1458us) | 81627 qps (p99=910us) | 35772 qps (p99=2546us) | 135737 qps (p99=199us) | 88522 qps (p99=640us) |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>sharded_kv</code> (64-Shard Concurrent Key-Value Store)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|
| `sharded_kv` | 24.92 ns/op | 34.95 ns/op | 34.96 ns/op | 25.34 ns/op | 37.28 ns/op | 35.89 ns/op | 19.61 ns/op |

</details>

## Dimension: ISA / SIMD / AI

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Stripped | Peak RSS | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `hw_crypto_bits` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 63.04 | 7.41 | 265 / 280 | 2.53 MiB | 5264 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo` | PASS | `███████░░░` | 0.97x | 65.04 | 8.04 | 2591 / 99 | 1.27 MiB | 3440 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `llgo-o3` | PASS | `███████░░░` | 1.05x | 60.20 | 4.46 | 2650 / 88 | 1.31 MiB | 3520 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `marmot` | PASS | `██░░░░░░░░` | 0.31x | 201.12 | 5.97 | 3895 / 57 | 892.5 KiB | 3584 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 33 | - | - | tinygo build failed: exit status 1 (requi... |
| `hw_crypto_bits` | `clang` | PASS | `██████████` | 1.36x | 46.23 | 8.95 | 164 / 155 | 32.9 KiB | 1952 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `clang++` | PASS | `██████████` | 1.43x | 44.15 | 0.72 | 452 / 522 | 33.1 KiB | 1952 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `rustc` | PASS | `████░░░░░░` | 0.53x | 117.98 | 4.81 | 278 / 310 | 351.4 KiB | 2192 KiB | `1dfde8833151c5ad` |
| `hw_crypto_bits` | `zig` | PASS | `████░░░░░░` | 0.52x | 120.86 | 3.69 | 6508 / 6108 | 360.6 KiB | 2272 KiB | `1dfde8833151c5ad` |
| `simd_autovec` | `go` | PASS | `████░░░░░░` | `1.00x (ref)` | 201.23 | 8.25 | 192 / 235 | 2.22 MiB | 5648 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo` | PASS | `█████████░` | **2.56x** | 78.46 | 8.21 | 267 / 65 | 1000.1 KiB | 3872 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `llgo-o3` | PASS | `██████████` | **2.62x** | 76.76 | 6.48 | 246 / 80 | 1.02 MiB | 3904 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `marmot` | PASS | `█████████░` | **2.56x** | 78.72 | 3.98 | 908 / 60 | 731.0 KiB | 4112 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 34 | - | - | tinygo build failed: exit status 1 (requi... |
| `simd_autovec` | `clang` | PASS | `██████████` | **2.75x** | 73.12 | 4.54 | 173 / 165 | 32.9 KiB | 2816 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `clang++` | PASS | `██████████` | **2.68x** | 75.12 | 5.11 | 475 / 449 | 33.2 KiB | 2816 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `rustc` | PASS | `█████████░` | **2.50x** | 80.39 | 2.33 | 222 / 213 | 351.4 KiB | 2992 KiB | `02627fca9c4ad234` |
| `simd_autovec` | `zig` | PASS | `████░░░░░░` | 1.20x | 168.33 | 6.00 | 5743 / 5411 | 344.4 KiB | 2960 KiB | `02627fca9c4ad234` |
| `thinmatmul_ai` | `go` | PASS | `███░░░░░░░` | `1.00x (ref)` | 104.09 | 4.15 | 248 / 188 | 2.22 MiB | 8128 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo` | PASS | `███████░░░` | **2.58x** | 40.37 | 2.02 | 311 / 83 | 1000.1 KiB | 6192 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `llgo-o3` | PASS | `███████░░░` | **2.45x** | 42.41 | 9.80 | 265 / 60 | 1.02 MiB | 6240 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `marmot` | PASS | `█████░░░░░` | **1.68x** | 62.08 | 3.44 | 974 / 75 | 731.0 KiB | 6480 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 38 | - | - | tinygo build failed: exit status 1 (requi... |
| `thinmatmul_ai` | `clang` | PASS | `██████████` | **3.52x** | 29.58 | 0.73 | 195 / 183 | 33.0 KiB | 5136 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `clang++` | PASS | `██████████` | **3.66x** | 28.43 | 2.39 | 450 / 457 | 33.2 KiB | 5136 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `rustc` | PASS | `██████████` | **3.68x** | 28.31 | 0.45 | 296 / 288 | 352.0 KiB | 5328 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `zig` | PASS | `████░░░░░░` | 1.44x | 72.22 | 0.51 | 5726 / 5733 | 344.5 KiB | 5296 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `blood` | PASS | `█████████░` | **3.35x** | 31.11 | 0.58 | 601 / 456 | 198.0 KiB | 4784 KiB | `cee18de387890440` |
| `thinmatmul_ai` | `taut` | PASS | `██░░░░░░░░` | 0.62x | 168.32 | 7.12 | 607 / 86 | 67.5 KiB | 10976 KiB | `cee18de387890440` |

<details>
<summary>Sub-benchmark breakdown: <code>hw_crypto_bits</code> (Hardware FMA, Bitmanip, CRC32C, SHA-256 & AES-GCM)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `fma_f64` | 1.64 ns/op | 1.73 ns/op | 1.52 ns/op | 1.48 ns/op | 1.69 ns/op | 1.70 ns/op | 1.73 ns/op | 1.63 ns/op |
| `bits_ops` | 6.12 ns/op | 5.77 ns/op | 5.37 ns/op | 5.44 ns/op | 5.47 ns/op | 5.48 ns/op | 5.66 ns/op | 5.88 ns/op |
| `crc32c` | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 0.11 ns/op | 2.24 ns/op |
| `sha256` | 0.39 ns/op | 0.49 ns/op | 0.45 ns/op | 0.44 ns/op | - | - | 2.79 ns/op | 0.38 ns/op |
| `aes_gcm` | 0.16 ns/op | 0.15 ns/op | 0.13 ns/op | 5.42 ns/op | - | - | - | 0.25 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>simd_autovec</code> (Pure-Scalar SIMD Auto-Vectorization)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `dot_f64` | 0.30 ns/op | 0.30 ns/op | 0.27 ns/op | 0.27 ns/op | 0.36 ns/op | 0.38 ns/op | 0.35 ns/op | 0.21 ns/op |
| `dot_f32` | 0.32 ns/op | 0.28 ns/op | 0.26 ns/op | 0.28 ns/op | 0.27 ns/op | 0.30 ns/op | 0.28 ns/op | 0.20 ns/op |
| `saxpy_f32` | 0.29 ns/op | 0.06 ns/op | 0.05 ns/op | 0.09 ns/op | 0.05 ns/op | 0.05 ns/op | 0.06 ns/op | 0.30 ns/op |
| `sum_i32` | 0.29 ns/op | 0.05 ns/op | 0.04 ns/op | 0.06 ns/op | 0.05 ns/op | 0.05 ns/op | 0.05 ns/op | 0.31 ns/op |
| `ascii_upper` | 0.53 ns/op | 0.18 ns/op | 0.16 ns/op | 0.15 ns/op | 0.08 ns/op | 0.09 ns/op | 0.16 ns/op | 0.36 ns/op |

</details>

<details>
<summary>Sub-benchmark breakdown: <code>thinmatmul_ai</code> (AI/SIMD ThinMatmul FP32 GEMM, Squared ReLU & Softmax)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `gemm_f32` | 0.15 ns/op | 0.04 ns/op | 0.04 ns/op | 0.05 ns/op | 0.05 ns/op | 0.04 ns/op | 0.04 ns/op | 0.15 ns/op | 0.05 ns/op | 0.30 ns/op |
| `relu2_gate` | 0.47 ns/op | 0.06 ns/op | 0.07 ns/op | 0.44 ns/op | 0.07 ns/op | 0.08 ns/op | 0.08 ns/op | 0.27 ns/op | 0.07 ns/op | 0.79 ns/op |
| `softmax_rows` | 5.43 ns/op | 4.23 ns/op | 4.38 ns/op | 3.17 ns/op | 1.79 ns/op | 1.81 ns/op | 1.80 ns/op | 2.17 ns/op | 1.91 ns/op | 5.29 ns/op |

</details>

## Dimension: Toolchain & Footprint

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Stripped | Peak RSS | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `minimal_cli` | `go` | PASS | `███████░░░` | `1.00x (ref)` | 3.52 | 0.27 | 248 / 231 | 2.22 MiB | 4672 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo` | PASS | `████████░░` | 1.21x | 2.91 | 0.49 | 519 / 94 | 1000.6 KiB | 2848 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `llgo-o3` | PASS | `████████░░` | 1.19x | 2.95 | 0.39 | 547 / 92 | 1.02 MiB | 3008 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `marmot` | PASS | `███████░░░` | 1.05x | 3.37 | 0.15 | 184 / 56 | 731.0 KiB | 3120 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 31 | - | - | tinygo build failed: exit status 1 (requi... |
| `minimal_cli` | `clang` | PASS | `██████████` | 1.40x | 2.51 | 0.02 | 136 / 134 | 32.8 KiB | 1792 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `clang++` | PASS | `█████████░` | 1.32x | 2.66 | 0.37 | 337 / 344 | 32.9 KiB | 1776 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `rustc` | PASS | `█████████░` | 1.30x | 2.70 | 0.34 | 116 / 118 | 351.9 KiB | 1952 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `zig` | PASS | `████████░░` | 1.15x | 3.05 | 0.06 | 4579 / 4633 | 344.5 KiB | 1936 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `blood` | PASS | `████████░░` | 1.15x | 3.05 | 0.06 | 354 / 364 | 198.0 KiB | 1968 KiB | `6583cf10576e82d4` |
| `minimal_cli` | `taut` | PASS | `██████████` | 1.47x | 2.39 | 0.31 | 270 / 74 | 50.8 KiB | 1872 KiB | `6583cf10576e82d4` |

<details>
<summary>Sub-benchmark breakdown: <code>minimal_cli</code> (Minimal CLI Binary Size, Build Speed & Cold-Start)</summary>

| Subcase | `go` | `llgo` | `llgo-o3` | `marmot` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `taut` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `cold_start` | 4.62 ns/op | 4.10 ns/op | 4.10 ns/op | 4.12 ns/op | 4.50 ns/op | 4.88 ns/op | 4.12 ns/op | 4.37 ns/op | 4.39 ns/op | 4.12 ns/op |

</details>

## Dimension: WebAssembly (Wasm32)

| Benchmark | Compiler | Status | Relative Speed | Speedup vs Go | Median (ms) | IQR (ms) | Build (ms) | Wasm Raw | Wasm Gzip (-9) | Checksum |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---|
| `wasm_kernel` | `go` | PASS | `█████░░░░░` | `1.00x (ref)` | 18.07 | 2.58 | 199 / 136 | 2.40 MiB | 724.0 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `llgo` | **BUILD_FAIL** | - | - | - | - | 171 | - | - | llgo build failed: exit status 1 (llgo bu... |
| `wasm_kernel` | `llgo-o3` | **BUILD_FAIL** | - | - | - | - | 56 | - | - | llgo-o3 build failed: exit status 1 (llgo... |
| `wasm_kernel` | `marmot` | PASS | `████████░░` | **1.75x** | 10.34 | 0.19 | 1082 / 1182 | 677.7 KiB | 253.9 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `tinygo` | **BUILD_FAIL** | - | - | - | - | 39 | - | - | tinygo build failed: exit status 1 (requi... |
| `wasm_kernel` | `rustc` | **BUILD_FAIL** | - | - | - | - | 49 | - | - | rustc build failed: exit status 1 (error[... |
| `wasm_kernel` | `zig` | PASS | `██████████` | **2.13x** | 8.50 | 0.26 | 895 / 788 | 1022.3 KiB | 312.6 KiB | `f98b260ace97b39f` |
| `wasm_kernel` | `taut` | **RUN_FAIL** | - | - | - | - | 2745 | - | - | exec wasm_kernel__taut.wasm: exit status ... |

<details>
<summary>Sub-benchmark breakdown: <code>wasm_kernel</code> (Wasm32 Compute Kernel (Sieve, Record Filter & FNV-1a))</summary>

| Subcase | `go` | `marmot` | `zig` |
|---|---:|---:|---:|
| `wasm_kernel` | 9.81 ns/op | 9.66 ns/op | 8.03 ns/op |

</details>

## Hardware ISA Audit Matrix (`arm64`, `llvm-objdump`)

| Rule | Benchmark | Feature | `go` | `llgo` | `llgo-o3` | `clang` | `clang++` | `rustc` | `zig` | `blood` | `marmot` | `taut` |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `autovec-dot-f64` | `simd_autovec` | SIMD FP64 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.2d x2, fmul.2d x4) | **PASS** (fmla.2d x2, fmul.2d x4) | **PASS** (fmul.2d x16) | **PASS** (fmla.2d x2, fmul.2d x20) | **PASS** (fadd.2d x2, fmul.2d x18) | **PASS** (fadd.2d x3, fmul.2d x2) | - | MISSING | - |
| `autovec-dot-f32` | `simd_autovec` | SIMD FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmul.4s x4) | **PASS** (fmul.4s x4) | **PASS** (fmul.4s x16) | **PASS** (fadd.4s x1, fmla.4s x1, fmul.4s x25) | **PASS** (fadd.4s x2, fmul.4s x21) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | MISSING | - |
| `autovec-saxpy-f32` | `simd_autovec` | SIMD SAXPY FP32 Auto-Vectorization | FALLBACK (scalar/software fallback (0/2 hw ops)) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x5) | **PASS** (fmla.4s x4) | **PASS** (fmla.4s x5) | **PASS** (fadd.4s x5, fmul.4s x5) | FALLBACK (scalar/software fallback (0/2 hw ops)) | - | MISSING | - |
| `autovec-sum-i32` | `simd_autovec` | SIMD Int32 Sum Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x7, addv.4s x1) | **PASS** (add.4s x8, addv.4s x2) | **PASS** (add.4s x8, addv.4s x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | - |
| `autovec-ascii-upper` | `simd_autovec` | SIMD Byte Scan / ASCII Uppercase Auto-Vectorization | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x2, cmhi.16b x1) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x4, cmhi.16b x2) | **PASS** (add.16b x2, cmhi.16b x1) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | - |
| `hw-fma` | `hw_crypto_bits` | Hardware Fused Multiply-Add (FMA) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | **PASS** (fmadd x1) | - | MISSING | - |
| `hw-bits-popcnt` | `hw_crypto_bits` | Hardware Bitmanip (POPCNT/CNT, CLZ/LZCNT, RBIT/TZCNT) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | **PASS** (clz x2, cnt.8b x1, rbit x1) | - | MISSING | - |
| `hw-crc32c` | `hw_crypto_bits` | Hardware CRC32C (Castagnoli) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cb x1, crc32ch x1, crc32cw x1, crc32cx x3) | **PASS** (crc32cx x1) | **PASS** (crc32cb x8, crc32cx x1) | **PASS** (crc32cb x14, crc32cx x2) | FALLBACK (scalar/software fallback (0/1 hw ops)) | - | MISSING | - |
| `hw-sha256` | `hw_crypto_bits` | Hardware SHA-256 | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | MISSING | MISSING | FALLBACK (scalar/software fallback (0/1 hw ops)) | **PASS** (sha256h x16, sha256h2 x16, sha256su0 x12, sha256su1 x12) | - | MISSING | - |
| `hw-aes-gcm` | `hw_crypto_bits` | Hardware AES / GCM | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | **PASS** (aese x154, aesmc x143, pmull x44, pmull2 x18) | MISSING | MISSING | MISSING | **PASS** (aese x153, aesmc x130, pmull x50, pmull2 x12) | - | MISSING | - |

