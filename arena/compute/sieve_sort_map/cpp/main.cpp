#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <unordered_map>
#include <vector>

namespace {

constexpr uint64_t kFnvOffset = 14695981039346656037ULL;
constexpr uint64_t kFnvPrime = 1099511628211ULL;
constexpr uint64_t kLcgMul = 6364136223846793005ULL;
constexpr uint64_t kLcgInc = 1442695040888963407ULL;

inline uint64_t mix_key(uint64_t i) {
    uint64_t x = (i + 1ULL) * 0x9e3779b97f4a7c15ULL;
    return x ^ (x >> 32);
}

__attribute__((noinline))
uint64_t run_sieve(int n) {
    std::vector<uint8_t> is_comp(static_cast<size_t>(n + 1), 0);
    is_comp[0] = 1;
    is_comp[1] = 1;
    for (int p = 2; static_cast<int64_t>(p) * p <= n; p++) {
        if (is_comp[p] == 0) {
            for (int m = p * p; m <= n; m += p) {
                is_comp[m] = 1;
            }
        }
    }
    uint64_t count = 0;
    uint64_t h = kFnvOffset;
    for (int i = 2; i <= n; i++) {
        if (is_comp[i] == 0) {
            count++;
            h = (h ^ static_cast<uint64_t>(i)) * kFnvPrime;
        }
    }
    return h ^ (count << 32);
}

__attribute__((noinline))
void run_sort_i64(std::vector<int64_t>& arr) {
    std::sort(arr.begin(), arr.end());
}

__attribute__((noinline))
uint64_t run_hashmap_lookup(int num_keys, int num_lookups) {
    std::unordered_map<uint64_t, uint64_t> m;
    m.reserve(static_cast<size_t>(num_keys));
    for (int i = 0; i < num_keys; i++) {
        uint64_t k = mix_key(static_cast<uint64_t>(i));
        m.emplace(k, k ^ 0x517cc1b727220a95ULL);
    }

    uint64_t rng = 0x123456789abcdef0ULL;
    uint64_t acc = kFnvOffset;
    uint64_t hits = 0;
    uint64_t span = static_cast<uint64_t>(num_keys) * 2ULL;
    for (int i = 0; i < num_lookups; i++) {
        rng = rng * kLcgMul + kLcgInc;
        uint64_t q_idx = rng % span;
        uint64_t qk = mix_key(q_idx);
        auto it = m.find(qk);
        if (it != m.end()) {
            acc = (acc ^ it->second) * kFnvPrime + 1ULL;
            hits++;
        } else {
            acc = (acc ^ qk) * kFnvPrime;
        }
    }
    return acc ^ (hits << 32);
}

} // namespace

int main(int argc, char** argv) {
    int sieve_n = 4000000;
    int sort_n = 500000;
    int map_keys = 100000;
    int map_lookups = 1000000;
    bool quick = false;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        quick = true;
    }
    if (argc > 1 && std::strcmp(argv[1], "quick") == 0) {
        quick = true;
    }
    if (quick) {
        sieve_n = 500000;
        sort_n = 100000;
        map_keys = 20000;
        map_lookups = 200000;
    }

    auto t0 = std::chrono::steady_clock::now();
    uint64_t c_sieve = run_sieve(sieve_n);
    auto d_sieve = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT sieve checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_sieve), sieve_n,
                static_cast<long long>(d_sieve));

    std::vector<int64_t> arr(static_cast<size_t>(sort_n));
    uint64_t rng = 0x9e3779b97f4a7c15ULL;
    for (int i = 0; i < sort_n; i++) {
        rng = rng * kLcgMul + kLcgInc;
        arr[static_cast<size_t>(i)] = static_cast<int64_t>(rng ^ (rng >> 33));
    }
    t0 = std::chrono::steady_clock::now();
    run_sort_i64(arr);
    auto d_sort = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    uint64_t c_sort = kFnvOffset;
    for (int64_t v : arr) {
        c_sort = (c_sort ^ static_cast<uint64_t>(v)) * kFnvPrime;
    }
    std::printf("RESULT sort_i64 checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_sort), sort_n,
                static_cast<long long>(d_sort));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_map = run_hashmap_lookup(map_keys, map_lookups);
    auto d_map = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT hashmap_lookup checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_map), map_keys + map_lookups,
                static_cast<long long>(d_map));

    uint64_t combined = c_sieve ^ c_sort ^ c_map;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
