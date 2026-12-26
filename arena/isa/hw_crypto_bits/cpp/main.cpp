#include <bit>
#include <chrono>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <vector>

#if defined(__aarch64__) && defined(__ARM_FEATURE_CRC32)
#include <arm_acle.h>
#elif defined(__x86_64__) && defined(__SSE4_2__)
#include <nmmintrin.h>
#endif

namespace {

uint64_t f64_bits(double v) {
    uint64_t u = 0;
    std::memcpy(&u, &v, sizeof(u));
    return u;
}

} // namespace

extern "C" {

__attribute__((noinline))
double hw_fma_loop(const double* a, const double* b, const double* c, int n, int iters) {
    double acc = 0.0;
    for (int k = 0; k < iters; k++) {
        double s = 0.0;
        for (int i = 0; i < n; i++) {
            s = std::fma(a[i], b[i], s + c[i]);
        }
        acc = s;
    }
    return acc;
}

__attribute__((noinline))
uint64_t hw_bits_loop(const uint64_t* vals, int n, int iters) {
    uint64_t acc = 0;
    for (int k = 0; k < iters; k++) {
        for (int i = 0; i < n; i++) {
            uint64_t v = vals[i] ^ acc;
            uint64_t p = static_cast<uint64_t>(std::popcount(v));
            uint64_t lz = static_cast<uint64_t>(std::countl_zero(v | 1ULL));
            uint64_t tz = static_cast<uint64_t>(std::countr_zero(v | (1ULL << 63)));
            uint64_t r = std::rotl(v, 13);
            acc = (acc ^ r) + (p << 3) + lz + tz;
        }
    }
    return acc;
}

__attribute__((noinline))
uint32_t hw_crc32c(const uint8_t* buf, size_t n, int iters) {
    uint32_t crc = 0;
    for (int k = 0; k < iters; k++) {
        uint32_t c = ~crc;
        size_t i = 0;
#if defined(__aarch64__) && defined(__ARM_FEATURE_CRC32)
        for (; i + 8 <= n; i += 8) {
            uint64_t w;
            std::memcpy(&w, buf + i, 8);
            c = __crc32cd(c, w);
        }
        for (; i < n; i++) {
            c = __crc32cb(c, buf[i]);
        }
#elif defined(__x86_64__) && defined(__SSE4_2__)
        for (; i + 8 <= n; i += 8) {
            uint64_t w;
            std::memcpy(&w, buf + i, 8);
            c = static_cast<uint32_t>(_mm_crc32_u64(c, w));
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

} // extern "C"

int main() {
    int fma_iters = 4000;
    int bits_iters = 1000;
    int crypto_iters = 400;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        fma_iters = 600;
        bits_iters = 200;
        crypto_iters = 80;
    }

    const int vec_n = 2048;
    std::vector<double> fa(vec_n), fb(vec_n), fc(vec_n);
    for (int i = 0; i < vec_n; i++) {
        fa[i] = 1.0 + static_cast<double>(i & 7) * 0.125;
        fb[i] = 0.5 + static_cast<double>((i * 3) & 7) * 0.25;
        fc[i] = static_cast<double>(i & 15) * 0.0625;
    }

    const int bits_n = 4096;
    std::vector<uint64_t> bvals(bits_n);
    for (int i = 0; i < bits_n; i++) {
        bvals[i] = static_cast<uint64_t>(i + 1) * 6364136223846793005ULL + 1442695040888963407ULL;
    }

    const size_t buf_n = 65536;
    std::vector<uint8_t> payload(buf_n);
    for (size_t i = 0; i < buf_n; i++) {
        payload[i] = static_cast<uint8_t>((i * 31 + 17) & 0xff);
    }

    auto t0 = std::chrono::steady_clock::now();
    double f_res = hw_fma_loop(fa.data(), fb.data(), fc.data(), vec_n, fma_iters);
    auto d_fma = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_fma = f64_bits(f_res);
    std::printf("RESULT fma_f64 checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_fma),
                static_cast<long long>(fma_iters) * vec_n, static_cast<long long>(d_fma));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_bits = hw_bits_loop(bvals.data(), bits_n, bits_iters);
    auto d_bits = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT bits_ops checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_bits),
                static_cast<long long>(bits_iters) * bits_n, static_cast<long long>(d_bits));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_crc = static_cast<uint64_t>(hw_crc32c(payload.data(), buf_n, crypto_iters));
    auto d_crc = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT crc32c checksum=%016llx ops=%lld elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_crc),
                static_cast<long long>(crypto_iters) * static_cast<long long>(buf_n),
                static_cast<long long>(d_crc));

    uint64_t combined = c_fma ^ c_bits ^ c_crc;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
