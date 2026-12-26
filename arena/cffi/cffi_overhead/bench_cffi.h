#ifndef BENCH_CFFI_H
#define BENCH_CFFI_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
    uint64_t seed;
    uint64_t mult;
    uint64_t bias;
    uint64_t flags;
} BenchHeader;

typedef uint64_t (*BenchCallback)(uint64_t acc, uint64_t idx, void *ctx);

void bench_cffi_reset_noop(void);
void bench_cffi_noop(void);
uint64_t bench_cffi_noop_count(void);
uint64_t bench_cffi_scalars(int64_t a, int64_t b, int64_t c, int64_t d, double x, double y);
uint64_t bench_cffi_struct_slice(const BenchHeader *hdr, const uint64_t *data, size_t n);
uint64_t bench_cffi_leaf_step(uint64_t acc, uint64_t v);
uint64_t bench_cffi_callback_reentry(int64_t n, uint64_t seed, BenchCallback cb, void *ctx);

#ifdef __cplusplus
}
#endif

#endif
