#include "bench_cffi.h"

static volatile uint64_t g_noop_count = 0;

__attribute__((noinline))
void bench_cffi_reset_noop(void) {
    g_noop_count = 0;
}

__attribute__((noinline))
void bench_cffi_noop(void) {
    g_noop_count++;
}

__attribute__((noinline))
uint64_t bench_cffi_noop_count(void) {
    return g_noop_count;
}

__attribute__((noinline))
uint64_t bench_cffi_scalars(int64_t a, int64_t b, int64_t c, int64_t d, double x, double y) {
    uint64_t h = (uint64_t)a * 6364136223846793005ULL;
    h ^= (uint64_t)b * 1442695040888963407ULL;
    h += (uint64_t)c ^ ((uint64_t)d << 7);
    h += (uint64_t)(x + y);
    return h;
}

__attribute__((noinline))
uint64_t bench_cffi_struct_slice(const BenchHeader *hdr, const uint64_t *data, size_t n) {
    uint64_t acc = hdr->seed ^ hdr->flags;
    uint64_t m = hdr->mult;
    uint64_t bias = hdr->bias;
    for (size_t i = 0; i < n; i++) {
        acc = acc * m + data[i] + bias;
    }
    return acc;
}

__attribute__((noinline))
uint64_t bench_cffi_leaf_step(uint64_t acc, uint64_t v) {
    return acc * 6364136223846793005ULL + v + 17ULL;
}

__attribute__((noinline))
uint64_t bench_cffi_callback_reentry(int64_t n, uint64_t seed, BenchCallback cb, void *ctx) {
    uint64_t acc = seed;
    for (int64_t i = 0; i < n; i++) {
        acc = cb(acc, (uint64_t)i, ctx);
    }
    return acc;
}
