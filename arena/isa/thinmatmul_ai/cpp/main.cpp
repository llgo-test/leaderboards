#include <chrono>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <vector>

namespace {

constexpr uint64_t kFnvOffset = 14695981039346656037ULL;
constexpr uint64_t kFnvPrime = 1099511628211ULL;

int64_t row_expectation_q100(const float* row, int cols) {
    double dot = 0.0;
    for (int c = 0; c < cols; c++) {
        dot += static_cast<double>(row[c]) * static_cast<double>(c + 1);
    }
    return static_cast<int64_t>(std::llround(dot * 100.0));
}

} // namespace

extern "C" {

__attribute__((noinline))
void gemm_f32(float* __restrict c, const float* __restrict a, const float* __restrict b,
              int m, int k, int n) {
    for (int i = 0; i < m; i++) {
        float* c_row = c + static_cast<size_t>(i) * static_cast<size_t>(n);
        for (int j = 0; j < n; j++) {
            c_row[j] = 0.0f;
        }
        const float* a_row = a + static_cast<size_t>(i) * static_cast<size_t>(k);
        for (int kk = 0; kk < k; kk++) {
            float aik = a_row[kk];
            const float* b_row = b + static_cast<size_t>(kk) * static_cast<size_t>(n);
            for (int j = 0; j < n; j++) {
                c_row[j] += aik * b_row[j];
            }
        }
    }
}

__attribute__((noinline))
void relu2_gate_f32(float* __restrict dst, const float* __restrict src, int n) {
    for (int i = 0; i < n; i++) {
        float x = src[i];
        dst[i] = (x > 0.0f) ? (x * x) : 0.0f;
    }
}

__attribute__((noinline))
void softmax_rows_f32(float* __restrict dst, const float* __restrict src, int rows, int cols) {
    for (int r = 0; r < rows; r++) {
        const float* s_row = src + static_cast<size_t>(r) * static_cast<size_t>(cols);
        float* d_row = dst + static_cast<size_t>(r) * static_cast<size_t>(cols);
        float max_v = s_row[0];
        for (int c = 1; c < cols; c++) {
            if (s_row[c] > max_v) {
                max_v = s_row[c];
            }
        }
        float sum = 0.0f;
        for (int c = 0; c < cols; c++) {
            float e = std::exp(s_row[c] - max_v);
            d_row[c] = e;
            sum += e;
        }
        float inv = 1.0f / sum;
        for (int c = 0; c < cols; c++) {
            d_row[c] *= inv;
        }
    }
}

} // extern "C"

int main(int argc, char** argv) {
    int m = 256, k = 512, n = 64, gemm_iters = 16;
    int gate_n = 65536, gate_iters = 1000;
    int sm_rows = 1024, sm_cols = 256, sm_iters = 20;

    bool quick = false;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        quick = true;
    }
    if (argc > 1 && std::strcmp(argv[1], "quick") == 0) {
        quick = true;
    }
    if (quick) {
        m = 128; k = 256; n = 32; gemm_iters = 8;
        gate_n = 16384; gate_iters = 250;
        sm_rows = 256; sm_cols = 128; sm_iters = 10;
    }

    std::vector<float> a(static_cast<size_t>(m + 8) * static_cast<size_t>(k));
    std::vector<float> b(static_cast<size_t>(k) * static_cast<size_t>(n));
    std::vector<float> c(static_cast<size_t>(m) * static_cast<size_t>(n));
    for (int r = 0; r < m + 8; r++) {
        for (int kk = 0; kk < k; kk++) {
            a[static_cast<size_t>(r) * k + kk] = static_cast<float>(((r * 7 + kk * 13) & 15) - 8) * 0.125f;
        }
    }
    for (int kk = 0; kk < k; kk++) {
        for (int j = 0; j < n; j++) {
            b[static_cast<size_t>(kk) * n + j] = static_cast<float>(((kk * 11 + j * 5) & 15) - 8) * 0.125f;
        }
    }

    auto t0 = std::chrono::steady_clock::now();
    uint64_t iter_hash = kFnvOffset;
    for (int it = 0; it < gemm_iters; it++) {
        int off = it & 7;
        gemm_f32(c.data(), a.data() + static_cast<size_t>(off) * k, b.data(), m, k, n);
        int64_t qv = static_cast<int64_t>(c[static_cast<size_t>((it * 97) % (m * n))] * 64.0f);
        iter_hash = (iter_hash ^ static_cast<uint64_t>(qv)) * kFnvPrime;
    }
    auto d_gemm = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_gemm = kFnvOffset;
    for (float v : c) {
        int64_t qv = static_cast<int64_t>(v * 64.0f);
        c_gemm = (c_gemm ^ static_cast<uint64_t>(qv)) * kFnvPrime;
    }
    c_gemm ^= iter_hash;
    long long gemm_ops = 2LL * m * k * n * gemm_iters;
    std::printf("RESULT gemm_f32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_gemm), gemm_ops, static_cast<long long>(d_gemm));

    std::vector<float> gx(static_cast<size_t>(gate_n + 16));
    std::vector<float> gy(static_cast<size_t>(gate_n));
    for (int i = 0; i < gate_n + 16; i++) {
        gx[static_cast<size_t>(i)] = static_cast<float>(((i * 19 + 5) & 31) - 16) * 0.25f;
    }
    t0 = std::chrono::steady_clock::now();
    iter_hash = kFnvOffset;
    for (int it = 0; it < gate_iters; it++) {
        int off = it & 7;
        relu2_gate_f32(gy.data(), gx.data() + off, gate_n);
        int64_t qv = static_cast<int64_t>(gy[static_cast<size_t>((it * 131) % gate_n)] * 16.0f);
        iter_hash = (iter_hash ^ static_cast<uint64_t>(qv)) * kFnvPrime;
    }
    auto d_relu = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_relu = kFnvOffset;
    for (float v : gy) {
        int64_t qv = static_cast<int64_t>(v * 16.0f);
        c_relu = (c_relu ^ static_cast<uint64_t>(qv)) * kFnvPrime;
    }
    c_relu ^= iter_hash;
    std::printf("RESULT relu2_gate checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_relu),
                static_cast<long long>(gate_iters) * gate_n, static_cast<long long>(d_relu));

    std::vector<float> sx(static_cast<size_t>(sm_rows + 8) * static_cast<size_t>(sm_cols));
    std::vector<float> sy(static_cast<size_t>(sm_rows) * static_cast<size_t>(sm_cols));
    for (int r = 0; r < sm_rows + 8; r++) {
        for (int col = 0; col < sm_cols; col++) {
            sx[static_cast<size_t>(r) * sm_cols + col] =
                static_cast<float>(((r * 17 + col * 13 + 3) & 31) - 16) * 0.25f;
        }
    }
    t0 = std::chrono::steady_clock::now();
    iter_hash = kFnvOffset;
    for (int it = 0; it < sm_iters; it++) {
        int off = it & 7;
        softmax_rows_f32(sy.data(), sx.data() + static_cast<size_t>(off) * sm_cols, sm_rows, sm_cols);
        int r = (it * 7) % sm_rows;
        int64_t qv = row_expectation_q100(sy.data() + static_cast<size_t>(r) * sm_cols, sm_cols);
        iter_hash = (iter_hash ^ static_cast<uint64_t>(qv)) * kFnvPrime;
    }
    auto d_soft = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_soft = kFnvOffset;
    for (int r = 0; r < sm_rows; r++) {
        int64_t qv = row_expectation_q100(sy.data() + static_cast<size_t>(r) * sm_cols, sm_cols);
        c_soft = (c_soft ^ static_cast<uint64_t>(qv)) * kFnvPrime;
    }
    c_soft ^= iter_hash;
    std::printf("RESULT softmax_rows checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_soft),
                static_cast<long long>(sm_iters) * sm_rows * sm_cols,
                static_cast<long long>(d_soft));

    uint64_t combined = c_gemm ^ c_relu ^ c_soft;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
