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

static uint64_t f64_bits(double v) {
    uint64_t u = 0;
    memcpy(&u, &v, sizeof(u));
    return u;
}

static uint32_t f32_bits(float v) {
    uint32_t u = 0;
    memcpy(&u, &v, sizeof(u));
    return u;
}

__attribute__((noinline))
static double dot_autovec_f64(const double *restrict a, const double *restrict b, int n) {
    double s0 = 0.0, s1 = 0.0, s2 = 0.0, s3 = 0.0;
    int i = 0;
    for (; i + 3 < n; i += 4) {
        s0 += a[i] * b[i];
        s1 += a[i + 1] * b[i + 1];
        s2 += a[i + 2] * b[i + 2];
        s3 += a[i + 3] * b[i + 3];
    }
    for (; i < n; i++) {
        s0 += a[i] * b[i];
    }
    return (s0 + s1) + (s2 + s3);
}

__attribute__((noinline))
static float dot_autovec_f32(const float *restrict a, const float *restrict b, int n) {
    float s0 = 0.0f, s1 = 0.0f, s2 = 0.0f, s3 = 0.0f;
    int i = 0;
    for (; i + 3 < n; i += 4) {
        s0 += a[i] * b[i];
        s1 += a[i + 1] * b[i + 1];
        s2 += a[i + 2] * b[i + 2];
        s3 += a[i + 3] * b[i + 3];
    }
    for (; i < n; i++) {
        s0 += a[i] * b[i];
    }
    return (s0 + s1) + (s2 + s3);
}

__attribute__((noinline))
static void saxpy_autovec_f32(float alpha, const float *restrict x, float *restrict y, int n) {
    for (int i = 0; i < n; i++) {
        y[i] = alpha * x[i] + y[i];
    }
}

__attribute__((noinline))
static int32_t sum_autovec_i32(const int32_t *restrict a, int n) {
    int32_t sum = 0;
    for (int i = 0; i < n; i++) {
        sum += a[i];
    }
    return sum;
}

__attribute__((noinline))
static int ascii_upper_autovec(uint8_t *restrict dst, const uint8_t *restrict src, int n) {
    int changed = 0;
    for (int i = 0; i < n; i++) {
        uint8_t c = src[i];
        if (c >= 'a' && c <= 'z') {
            dst[i] = (uint8_t)(c - 32);
            changed++;
        } else {
            dst[i] = c;
        }
    }
    return changed;
}

int main(void) {
    const int vec_n = 16384;
    const int i32_n = 65536;
    const int byte_n = 65536;
    const int pad = 16;
    int iters = 4000;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        iters = 600;
    }

    double *af64 = (double *)malloc((size_t)(vec_n + pad) * sizeof(double));
    double *bf64 = (double *)malloc((size_t)(vec_n + pad) * sizeof(double));
    float *af32 = (float *)malloc((size_t)(vec_n + pad) * sizeof(float));
    float *bf32 = (float *)malloc((size_t)(vec_n + pad) * sizeof(float));
    float *xf32 = (float *)malloc((size_t)vec_n * sizeof(float));
    float *yf32 = (float *)malloc((size_t)vec_n * sizeof(float));
    int32_t *ints = (int32_t *)malloc((size_t)(i32_n + pad) * sizeof(int32_t));
    uint8_t *src_b = (uint8_t *)malloc((size_t)(byte_n + pad));
    uint8_t *dst_b = (uint8_t *)malloc((size_t)byte_n);

    for (int i = 0; i < vec_n + pad; i++) {
        af64[i] = 0.5 + (double)(i & 7) * 0.25;
        bf64[i] = 1.0 + (double)((i * 3) & 7) * 0.125;
        af32[i] = 0.5f + (float)(i & 3) * 0.25f;
        bf32[i] = 0.5f + (float)((i * 3) & 3) * 0.25f;
    }
    for (int i = 0; i < vec_n; i++) {
        xf32[i] = 0.25f + (float)(i & 3) * 0.25f;
        yf32[i] = (float)(i & 7);
    }
    for (int i = 0; i < i32_n + pad; i++) {
        ints[i] = (int32_t)((i * 13) & 127) - 64;
    }
    for (int i = 0; i < byte_n + pad; i++) {
        src_b[i] = (uint8_t)('A' + (i % 58));
    }

    int64_t t0 = now_ns();
    double sum64 = 0.0;
    for (int k = 0; k < iters; k++) {
        int off = k & 7;
        sum64 += dot_autovec_f64(af64 + off, bf64 + off, vec_n);
    }
    int64_t d_dot64 = now_ns() - t0;
    uint64_t c_dot64 = f64_bits(sum64);
    printf("RESULT dot_f64 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_dot64, (long long)iters * vec_n, (long long)d_dot64);

    t0 = now_ns();
    uint64_t sum32 = 0;
    for (int k = 0; k < iters; k++) {
        int off = k & 7;
        sum32 += (uint64_t)f32_bits(dot_autovec_f32(af32 + off, bf32 + off, vec_n));
    }
    int64_t d_dot32 = now_ns() - t0;
    uint64_t c_dot32 = sum32;
    printf("RESULT dot_f32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_dot32, (long long)iters * vec_n, (long long)d_dot32);

    t0 = now_ns();
    for (int k = 0; k < iters / 4; k++) {
        saxpy_autovec_f32(0.5f, xf32, yf32, vec_n);
    }
    int64_t d_saxpy = now_ns() - t0;
    uint64_t c_saxpy = (uint64_t)f32_bits(yf32[0]) ^ ((uint64_t)f32_bits(yf32[vec_n - 1]) << 32);
    printf("RESULT saxpy_f32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_saxpy, (long long)(iters / 4) * vec_n, (long long)d_saxpy);

    t0 = now_ns();
    int32_t sum_i = 0;
    for (int k = 0; k < iters; k++) {
        int off = k & 7;
        sum_i += sum_autovec_i32(ints + off, i32_n);
    }
    int64_t d_sumi = now_ns() - t0;
    uint64_t c_sumi = (uint64_t)(uint32_t)sum_i;
    printf("RESULT sum_i32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_sumi, (long long)iters * i32_n, (long long)d_sumi);

    t0 = now_ns();
    uint64_t total_changed = 0;
    for (int k = 0; k < iters / 2; k++) {
        int off = k & 7;
        total_changed += (uint64_t)ascii_upper_autovec(dst_b, src_b + off, byte_n);
    }
    int64_t d_ascii = now_ns() - t0;
    uint64_t c_ascii = total_changed ^ (uint64_t)dst_b[0] ^ ((uint64_t)dst_b[byte_n - 1] << 8);
    printf("RESULT ascii_upper checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_ascii, (long long)(iters / 2) * byte_n, (long long)d_ascii);

    uint64_t combined = c_dot64 ^ c_dot32 ^ c_saxpy ^ c_sumi ^ c_ascii;
    printf("CHECKSUM %016llx\n", (unsigned long long)combined);

    free(af64); free(bf64); free(af32); free(bf32);
    free(xf32); free(yf32); free(ints); free(src_b); free(dst_b);
    return 0;
}
