#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>

namespace {

uint64_t compute_fnv(uint64_t n) {
    uint64_t h = 0xcbf29ce484222325ULL;
    constexpr uint64_t kPrime = 0x100000001b3ULL;
    for (uint64_t i = 0; i < n; ++i) {
        uint64_t x = i * 0x9e3779b97f4a7c15ULL + 0xbf58476d1ce4e5b9ULL;
        h = (h ^ (x & 0xffULL)) * kPrime;
        h = (h ^ ((x >> 8) & 0xffULL)) * kPrime;
        h = (h ^ ((x >> 16) & 0xffULL)) * kPrime;
        h = (h ^ ((x >> 24) & 0xffULL)) * kPrime;
    }
    return h;
}

} // namespace

int main(int argc, char** argv) {
    uint64_t n = 10000;
    if (const char* q = std::getenv("BENCH_QUICK"); q != nullptr && std::strcmp(q, "1") == 0) {
        n = 1000;
    }
    if (argc > 1) {
        unsigned long long v = std::strtoull(argv[1], nullptr, 10);
        if (v > 0) {
            n = static_cast<uint64_t>(v);
        }
    }

    auto t0 = std::chrono::steady_clock::now();
    uint64_t chk = compute_fnv(n);
    int64_t elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
                          std::chrono::steady_clock::now() - t0)
                          .count();

    std::printf("RESULT cold_start checksum=%016llx ops=%llu elapsed_ns=%lld\n",
                static_cast<unsigned long long>(chk),
                static_cast<unsigned long long>(n),
                static_cast<long long>(elapsed));
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(chk));
    return 0;
}
