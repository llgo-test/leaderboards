#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static const uint64_t FNV_OFFSET = 14695981039346656037ULL;
static const uint64_t FNV_PRIME = 1099511628211ULL;

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

__attribute__((noinline))
static void gemm_f32(float *restrict c, const float *restrict a, const float *restrict b,
                     int m, int k, int n) {
    for (int i = 0; i < m; i++) {
        float *c_row = c + (size_t)i * (size_t)n;
        for (int j = 0; j < n; j++) {
            c_row[j] = 0.0f;
        }
        const float *a_row = a + (size_t)i * (size_t)k;
        for (int kk = 0; kk < k; kk++) {
            float aik = a_row[kk];
            const float *b_row = b + (size_t)kk * (size_t)n;
            for (int j = 0; j < n; j++) {
                c_row[j] += aik * b_row[j];
            }
        }
    }
}

__attribute__((noinline))
static void relu2_gate_f32(float *restrict dst, const float *restrict src, int n) {
    for (int i = 0; i < n; i++) {
        float x = src[i];
        dst[i] = (x > 0.0f) ? (x * x) : 0.0f;
    }
}

__attribute__((noinline))
static void softmax_rows_f32(float *restrict dst, const float *restrict src, int rows, int cols) {
    for (int r = 0; r < rows; r++) {
        const float *s_row = src + (size_t)r * (size_t)cols;
        float *d_row = dst + (size_t)r * (size_t)cols;
        float max_v = s_row[0];
        for (int c = 1; c < cols; c++) {
            if (s_row[c] > max_v) {
                max_v = s_row[c];
            }
        }
        float sum = 0.0f;
        for (int c = 0; c < cols; c++) {
            float e = expf(s_row[c] - max_v);
            d_row[c] = e;
            sum += e;
        }
        float inv = 1.0f / sum;
        for (int c = 0; c < cols; c++) {
            d_row[c] *= inv;
        }
    }
}

static int64_t row_expectation_q100(const float *row, int cols) {
    double dot = 0.0;
    for (int c = 0; c < cols; c++) {
        dot += (double)row[c] * (double)(c + 1);
    }
    return (int64_t)llround(dot * 100.0);
}

int main(int argc, char **argv) {
    int m = 256, k = 512, n = 64, gemm_iters = 16;
    int gate_n = 65536, gate_iters = 1000;
    int sm_rows = 1024, sm_cols = 256, sm_iters = 20;

    int quick = 0;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        quick = 1;
    }
    if (argc > 1 && strcmp(argv[1], "quick") == 0) {
        quick = 1;
    }
    if (quick) {
        m = 128; k = 256; n = 32; gemm_iters = 8;
        gate_n = 16384; gate_iters = 250;
        sm_rows = 256; sm_cols = 128; sm_iters = 10;
    }

    float *a = (float *)malloc((size_t)(m + 8) * (size_t)k * sizeof(float));
    float *b = (float *)malloc((size_t)k * (size_t)n * sizeof(float));
    float *c = (float *)malloc((size_t)m * (size_t)n * sizeof(float));
    for (int r = 0; r < m + 8; r++) {
        for (int kk = 0; kk < k; kk++) {
            a[r * k + kk] = (float)(((r * 7 + kk * 13) & 15) - 8) * 0.125f;
        }
    }
    for (int kk = 0; kk < k; kk++) {
        for (int j = 0; j < n; j++) {
            b[kk * n + j] = (float)(((kk * 11 + j * 5) & 15) - 8) * 0.125f;
        }
    }

    int64_t t0 = now_ns();
    uint64_t iter_hash = FNV_OFFSET;
    for (int it = 0; it < gemm_iters; it++) {
        int off = it & 7;
        gemm_f32(c, a + (size_t)off * (size_t)k, b, m, k, n);
        int64_t qv = (int64_t)(c[(it * 97) % (m * n)] * 64.0f);
        iter_hash = (iter_hash ^ (uint64_t)qv) * FNV_PRIME;
    }
    int64_t d_gemm = now_ns() - t0;
    uint64_t c_gemm = FNV_OFFSET;
    for (int i = 0; i < m * n; i++) {
        int64_t qv = (int64_t)(c[i] * 64.0f);
        c_gemm = (c_gemm ^ (uint64_t)qv) * FNV_PRIME;
    }
    c_gemm ^= iter_hash;
    long long gemm_ops = 2LL * m * k * n * gemm_iters;
    printf("RESULT gemm_f32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_gemm, gemm_ops, (long long)d_gemm);

    float *gx = (float *)malloc((size_t)(gate_n + 16) * sizeof(float));
    float *gy = (float *)malloc((size_t)gate_n * sizeof(float));
    for (int i = 0; i < gate_n + 16; i++) {
        gx[i] = (float)(((i * 19 + 5) & 31) - 16) * 0.25f;
    }
    t0 = now_ns();
    iter_hash = FNV_OFFSET;
    for (int it = 0; it < gate_iters; it++) {
        int off = it & 7;
        relu2_gate_f32(gy, gx + off, gate_n);
        int64_t qv = (int64_t)(gy[(it * 131) % gate_n] * 16.0f);
        iter_hash = (iter_hash ^ (uint64_t)qv) * FNV_PRIME;
    }
    int64_t d_relu = now_ns() - t0;
    uint64_t c_relu = FNV_OFFSET;
    for (int i = 0; i < gate_n; i++) {
        int64_t qv = (int64_t)(gy[i] * 16.0f);
        c_relu = (c_relu ^ (uint64_t)qv) * FNV_PRIME;
    }
    c_relu ^= iter_hash;
    printf("RESULT relu2_gate checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_relu, (long long)gate_iters * gate_n, (long long)d_relu);

    float *sx = (float *)malloc((size_t)(sm_rows + 8) * (size_t)sm_cols * sizeof(float));
    float *sy = (float *)malloc((size_t)sm_rows * (size_t)sm_cols * sizeof(float));
    for (int r = 0; r < sm_rows + 8; r++) {
        for (int col = 0; col < sm_cols; col++) {
            sx[r * sm_cols + col] = (float)(((r * 17 + col * 13 + 3) & 31) - 16) * 0.25f;
        }
    }
    t0 = now_ns();
    iter_hash = FNV_OFFSET;
    for (int it = 0; it < sm_iters; it++) {
        int off = it & 7;
        softmax_rows_f32(sy, sx + (size_t)off * (size_t)sm_cols, sm_rows, sm_cols);
        int r = (it * 7) % sm_rows;
        int64_t qv = row_expectation_q100(sy + (size_t)r * (size_t)sm_cols, sm_cols);
        iter_hash = (iter_hash ^ (uint64_t)qv) * FNV_PRIME;
    }
    int64_t d_soft = now_ns() - t0;
    uint64_t c_soft = FNV_OFFSET;
    for (int r = 0; r < sm_rows; r++) {
        int64_t qv = row_expectation_q100(sy + (size_t)r * (size_t)sm_cols, sm_cols);
        c_soft = (c_soft ^ (uint64_t)qv) * FNV_PRIME;
    }
    c_soft ^= iter_hash;
    printf("RESULT softmax_rows checksum=%016llx ops=%lld elapsed_ns=%lld\n",
           (unsigned long long)c_soft, (long long)sm_iters * sm_rows * sm_cols, (long long)d_soft);

    uint64_t combined = c_gemm ^ c_relu ^ c_soft;
    printf("CHECKSUM %016llx\n", (unsigned long long)combined);

    free(a); free(b); free(c);
    free(gx); free(gy); free(sx); free(sy);
    return 0;
}
