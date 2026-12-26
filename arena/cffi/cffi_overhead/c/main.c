#include "bench_cffi.h"

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

__attribute__((noinline))
static uint64_t c_reentry_cb(uint64_t acc, uint64_t idx, void *ctx) {
    (void)ctx;
    return bench_cffi_leaf_step(acc ^ (idx + 17ULL), idx + 3ULL);
}

int main(void) {
    int n_noop = 4000000;
    int n_scalars = 4000000;
    int n_slice = 200000;
    int n_cb = 400000;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        n_noop = 400000;
        n_scalars = 400000;
        n_slice = 25000;
        n_cb = 40000;
    }

    bench_cffi_reset_noop();
    int64_t t0 = now_ns();
    for (int i = 0; i < n_noop; i++) {
        bench_cffi_noop();
    }
    int64_t d_noop = now_ns() - t0;
    uint64_t c_noop = bench_cffi_noop_count();
    printf("RESULT cffi_noop checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_noop, n_noop, (long long)d_noop);

    t0 = now_ns();
    uint64_t c_scalars = 0;
    for (int i = 0; i < n_scalars; i++) {
        int64_t v = (int64_t)i;
        c_scalars ^= bench_cffi_scalars(v, v + 1, v * 3, v + 7,
                                        (double)(i & 1023), (double)((i * 3) & 1023));
    }
    int64_t d_scalars = now_ns() - t0;
    printf("RESULT cffi_scalars checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_scalars, n_scalars, (long long)d_scalars);

    uint64_t buf[64];
    for (int i = 0; i < 64; i++) {
        buf[i] = (uint64_t)i * 131ULL + 17ULL;
    }
    BenchHeader hdr = {
        0x9e3779b97f4a7c15ULL,
        6364136223846793005ULL,
        1442695040888963407ULL,
        0x55aaULL
    };
    t0 = now_ns();
    uint64_t c_slice = 0;
    for (int i = 0; i < n_slice; i++) {
        hdr.seed = (uint64_t)i + 1ULL;
        c_slice ^= bench_cffi_struct_slice(&hdr, buf, 64);
    }
    int64_t d_slice = now_ns() - t0;
    printf("RESULT cffi_struct_slice checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_slice, n_slice, (long long)d_slice);

    t0 = now_ns();
    uint64_t c_cb = bench_cffi_callback_reentry((int64_t)n_cb, 0x123456789abcdef0ULL, c_reentry_cb, NULL);
    int64_t d_cb = now_ns() - t0;
    printf("RESULT cffi_callback_reentry checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_cb, n_cb, (long long)d_cb);

    uint64_t combined = c_noop ^ c_scalars ^ c_slice ^ c_cb;
    printf("CHECKSUM %016llx\n", (unsigned long long)combined);
    return 0;
}
