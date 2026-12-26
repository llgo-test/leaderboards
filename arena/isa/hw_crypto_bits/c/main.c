#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

#if defined(__aarch64__) && defined(__ARM_FEATURE_CRC32)
#include <arm_acle.h>
#elif defined(__x86_64__) && defined(__SSE4_2__)
#include <nmmintrin.h>
#endif

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

static uint64_t f64_bits(double v) {
    uint64_t u = 0;
    memcpy(&u, &v, sizeof(u));
    return u;
}

static inline uint64_t rotl64(uint64_t x, unsigned k) {
    return (x << k) | (x >> (64U - k));
}

__attribute__((noinline))
static double hw_fma_loop(const double *a, const double *b, const double *c, int n, int iters) {
    double acc = 0.0;
    for (int k = 0; k < iters; k++) {
        double s = 0.0;
        for (int i = 0; i < n; i++) {
            s = fma(a[i], b[i], s + c[i]);
        }
        acc = s;
    }
    return acc;
}

__attribute__((noinline))
static uint64_t hw_bits_loop(const uint64_t *vals, int n, int iters) {
    uint64_t acc = 0;
    for (int k = 0; k < iters; k++) {
        for (int i = 0; i < n; i++) {
            uint64_t v = vals[i] ^ acc;
            uint64_t p = (uint64_t)__builtin_popcountll(v);
            uint64_t lz = (uint64_t)__builtin_clzll(v | 1ULL);
            uint64_t tz = (uint64_t)__builtin_ctzll(v | (1ULL << 63));
            uint64_t r = rotl64(v, 13);
            acc = (acc ^ r) + (p << 3) + lz + tz;
        }
    }
    return acc;
}

__attribute__((noinline))
static uint32_t hw_crc32c(const uint8_t *buf, size_t n, int iters) {
    uint32_t crc = 0;
    for (int k = 0; k < iters; k++) {
        uint32_t c = ~crc;
        size_t i = 0;
#if defined(__aarch64__) && defined(__ARM_FEATURE_CRC32)
        for (; i + 8 <= n; i += 8) {
            uint64_t w;
            memcpy(&w, buf + i, 8);
            c = __crc32cd(c, w);
        }
        for (; i < n; i++) {
            c = __crc32cb(c, buf[i]);
        }
#elif defined(__x86_64__) && defined(__SSE4_2__)
        for (; i + 8 <= n; i += 8) {
            uint64_t w;
            memcpy(&w, buf + i, 8);
            c = (uint32_t)_mm_crc32_u64(c, w);
        }
        for (; i < n; i++) {
            c = _mm_crc32_u8(c, buf[i]);
        }
#else
        for (; i < n; i++) {
            c ^= buf[i];
            for (int b = 0; b < 8; b++) {
                c = (c >> 1) ^ (0x82F63B78U & (0U - (c & 1U)));
            }
        }
#endif
        crc = ~c;
    }
    return crc;
}

int main(void) {
    int fma_iters = 4000;
    int bits_iters = 1000;
    int crypto_iters = 400;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        fma_iters = 600;
        bits_iters = 200;
        crypto_iters = 80;
    }

    const int vec_n = 2048;
    double *fa = (double *)malloc((size_t)vec_n * sizeof(double));
    double *fb = (double *)malloc((size_t)vec_n * sizeof(double));
    double *fc = (double *)malloc((size_t)vec_n * sizeof(double));
    for (int i = 0; i < vec_n; i++) {
        fa[i] = 1.0 + (double)(i & 7) * 0.125;
        fb[i] = 0.5 + (double)((i * 3) & 7) * 0.25;
        fc[i] = (double)(i & 15) * 0.0625;
    }

    const int bits_n = 4096;
    uint64_t *bvals = (uint64_t *)malloc((size_t)bits_n * sizeof(uint64_t));
    for (int i = 0; i < bits_n; i++) {
        bvals[i] = (uint64_t)(i + 1) * 6364136223846793005ULL + 1442695040888963407ULL;
    }

    const size_t buf_n = 65536;
    uint8_t *payload = (uint8_t *)malloc(buf_n);
    for (size_t i = 0; i < buf_n; i++) {
        payload[i] = (uint8_t)((i * 31 + 17) & 0xff);
    }

    int64_t t0 = now_ns();
    double f_res = hw_fma_loop(fa, fb, fc, vec_n, fma_iters);
    int64_t d_fma = now_ns() - t0;
    uint64_t c_fma = f64_bits(f_res);
    printf("RESULT fma_f64 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_fma, (long long)fma_iters * vec_n, (long long)d_fma);

    t0 = now_ns();
    uint64_t c_bits = hw_bits_loop(bvals, bits_n, bits_iters);
    int64_t d_bits = now_ns() - t0;
    printf("RESULT bits_ops checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_bits, (long long)bits_iters * bits_n, (long long)d_bits);

    t0 = now_ns();
    uint64_t c_crc = (uint64_t)hw_crc32c(payload, buf_n, crypto_iters);
    int64_t d_crc = now_ns() - t0;
    printf("RESULT crc32c checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_crc, (long long)crypto_iters * (long long)buf_n, (long long)d_crc);

    uint64_t combined = c_fma ^ c_bits ^ c_crc;
    printf("CHECKSUM %016llx\n", (unsigned long long)combined);

    free(fa); free(fb); free(fc); free(bvals); free(payload);
    return 0;
}
