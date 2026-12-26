#include "bench_cffi.h"

#include <array>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>

namespace {

extern "C" __attribute__((noinline))
uint64_t cpp_reentry_cb(uint64_t acc, uint64_t idx, void* ctx) {
    (void)ctx;
    return bench_cffi_leaf_step(acc ^ (idx + 17ULL), idx + 3ULL);
}

} // namespace

int main() {
    int n_noop = 4000000;
    int n_scalars = 4000000;
    int n_slice = 200000;
    int n_cb = 400000;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        n_noop = 400000;
        n_scalars = 400000;
        n_slice = 25000;
        n_cb = 40000;
    }

    bench_cffi_reset_noop();
    auto t0 = std::chrono::steady_clock::now();
    for (int i = 0; i < n_noop; i++) {
        bench_cffi_noop();
    }
    auto d_noop = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_noop = bench_cffi_noop_count();
    std::printf("RESULT cffi_noop checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_noop), n_noop, static_cast<long long>(d_noop));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_scalars = 0;
    for (int i = 0; i < n_scalars; i++) {
        int64_t v = static_cast<int64_t>(i);
        c_scalars ^= bench_cffi_scalars(v, v + 1, v * 3, v + 7,
                                        static_cast<double>(i & 1023),
                                        static_cast<double>((i * 3) & 1023));
    }
    auto d_scalars = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT cffi_scalars checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_scalars), n_scalars,
                static_cast<long long>(d_scalars));

    std::array<uint64_t, 64> buf{};
    for (size_t i = 0; i < buf.size(); i++) {
        buf[i] = static_cast<uint64_t>(i) * 131ULL + 17ULL;
    }
    BenchHeader hdr = {
        0x9e3779b97f4a7c15ULL,
        6364136223846793005ULL,
        1442695040888963407ULL,
        0x55aaULL
    };
    t0 = std::chrono::steady_clock::now();
    uint64_t c_slice = 0;
    for (int i = 0; i < n_slice; i++) {
        hdr.seed = static_cast<uint64_t>(i) + 1ULL;
        c_slice ^= bench_cffi_struct_slice(&hdr, buf.data(), buf.size());
    }
    auto d_slice = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT cffi_struct_slice checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_slice), n_slice,
                static_cast<long long>(d_slice));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_cb = bench_cffi_callback_reentry(static_cast<int64_t>(n_cb),
                                                0x123456789abcdef0ULL, cpp_reentry_cb, nullptr);
    auto d_cb = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT cffi_callback_reentry checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_cb), n_cb, static_cast<long long>(d_cb));

    uint64_t combined = c_noop ^ c_scalars ^ c_slice ^ c_cb;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
