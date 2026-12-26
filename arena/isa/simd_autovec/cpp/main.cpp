#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <vector>

namespace {

uint64_t f64_bits(double v) {
    uint64_t u = 0;
    std::memcpy(&u, &v, sizeof(u));
    return u;
}

uint32_t f32_bits(float v) {
    uint32_t u = 0;
    std::memcpy(&u, &v, sizeof(u));
    return u;
}

} // namespace

extern "C" {

__attribute__((noinline))
double dot_autovec_f64(const double* __restrict a, const double* __restrict b, int n) {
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
float dot_autovec_f32(const float* __restrict a, const float* __restrict b, int n) {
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
void saxpy_autovec_f32(float alpha, const float* __restrict x, float* __restrict y, int n) {
    for (int i = 0; i < n; i++) {
        y[i] = alpha * x[i] + y[i];
    }
}

__attribute__((noinline))
int32_t sum_autovec_i32(const int32_t* __restrict a, int n) {
    int32_t sum = 0;
    for (int i = 0; i < n; i++) {
        sum += a[i];
    }
    return sum;
}

__attribute__((noinline))
int ascii_upper_autovec(uint8_t* __restrict dst, const uint8_t* __restrict src, int n) {
    int changed = 0;
    for (int i = 0; i < n; i++) {
        uint8_t c = src[i];
        if (c >= 'a' && c <= 'z') {
            dst[i] = static_cast<uint8_t>(c - 32);
            changed++;
        } else {
            dst[i] = c;
        }
    }
    return changed;
}

} // extern "C"

int main() {
    const int vec_n = 16384;
    const int i32_n = 65536;
    const int byte_n = 65536;
    const int pad = 16;
    int iters = 4000;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        iters = 600;
    }

    std::vector<double> af64(static_cast<size_t>(vec_n + pad));
    std::vector<double> bf64(static_cast<size_t>(vec_n + pad));
    std::vector<float> af32(static_cast<size_t>(vec_n + pad));
    std::vector<float> bf32(static_cast<size_t>(vec_n + pad));
    std::vector<float> xf32(static_cast<size_t>(vec_n));
    std::vector<float> yf32(static_cast<size_t>(vec_n));
    std::vector<int32_t> ints(static_cast<size_t>(i32_n + pad));
    std::vector<uint8_t> src_b(static_cast<size_t>(byte_n + pad));
    std::vector<uint8_t> dst_b(static_cast<size_t>(byte_n));

    for (int i = 0; i < vec_n + pad; i++) {
        af64[i] = 0.5 + static_cast<double>(i & 7) * 0.25;
        bf64[i] = 1.0 + static_cast<double>((i * 3) & 7) * 0.125;
        af32[i] = 0.5f + static_cast<float>(i & 3) * 0.25f;
        bf32[i] = 0.5f + static_cast<float>((i * 3) & 3) * 0.25f;
    }
    for (int i = 0; i < vec_n; i++) {
        xf32[i] = 0.25f + static_cast<float>(i & 3) * 0.25f;
        yf32[i] = static_cast<float>(i & 7);
    }
    for (int i = 0; i < i32_n + pad; i++) {
        ints[i] = static_cast<int32_t>((i * 13) & 127) - 64;
    }
    for (int i = 0; i < byte_n + pad; i++) {
        src_b[i] = static_cast<uint8_t>('A' + (i % 58));
    }

    auto t0 = std::chrono::steady_clock::now();
    double sum64 = 0.0;
    for (int k = 0; k < iters; k++) {
        int off = k & 7;
        sum64 += dot_autovec_f64(af64.data() + off, bf64.data() + off, vec_n);
    }
    auto d_dot64 = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_dot64 = f64_bits(sum64);
    std::printf("RESULT dot_f64 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_dot64),
                static_cast<long long>(iters) * vec_n, static_cast<long long>(d_dot64));

    t0 = std::chrono::steady_clock::now();
    uint64_t sum32 = 0;
    for (int k = 0; k < iters; k++) {
        int off = k & 7;
        sum32 += static_cast<uint64_t>(f32_bits(dot_autovec_f32(af32.data() + off, bf32.data() + off, vec_n)));
    }
    auto d_dot32 = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_dot32 = sum32;
    std::printf("RESULT dot_f32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_dot32),
                static_cast<long long>(iters) * vec_n, static_cast<long long>(d_dot32));

    t0 = std::chrono::steady_clock::now();
    for (int k = 0; k < iters / 4; k++) {
        saxpy_autovec_f32(0.5f, xf32.data(), yf32.data(), vec_n);
    }
    auto d_saxpy = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_saxpy = static_cast<uint64_t>(f32_bits(yf32[0])) ^
                       (static_cast<uint64_t>(f32_bits(yf32[vec_n - 1])) << 32);
    std::printf("RESULT saxpy_f32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_saxpy),
                static_cast<long long>(iters / 4) * vec_n, static_cast<long long>(d_saxpy));

    t0 = std::chrono::steady_clock::now();
    int32_t sum_i = 0;
    for (int k = 0; k < iters; k++) {
        int off = k & 7;
        sum_i += sum_autovec_i32(ints.data() + off, i32_n);
    }
    auto d_sumi = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_sumi = static_cast<uint64_t>(static_cast<uint32_t>(sum_i));
    std::printf("RESULT sum_i32 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_sumi),
                static_cast<long long>(iters) * i32_n, static_cast<long long>(d_sumi));

    t0 = std::chrono::steady_clock::now();
    uint64_t total_changed = 0;
    for (int k = 0; k < iters / 2; k++) {
        int off = k & 7;
        total_changed += static_cast<uint64_t>(ascii_upper_autovec(dst_b.data(), src_b.data() + off, byte_n));
    }
    auto d_ascii = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_ascii = total_changed ^ static_cast<uint64_t>(dst_b[0]) ^
                       (static_cast<uint64_t>(dst_b[byte_n - 1]) << 8);
    std::printf("RESULT ascii_upper checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_ascii),
                static_cast<long long>(iters / 2) * byte_n, static_cast<long long>(d_ascii));

    uint64_t combined = c_dot64 ^ c_dot32 ^ c_saxpy ^ c_sumi ^ c_ascii;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
