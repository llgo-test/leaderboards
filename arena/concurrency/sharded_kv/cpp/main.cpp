#include <array>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <mutex>
#include <thread>
#include <unordered_map>
#include <vector>

namespace {

constexpr std::size_t kNumShards = 64;
constexpr uint64_t kInitKeys = 1024;
constexpr int kDefaultOps = 400000;
constexpr int kQuickOps = 40000;
constexpr int kDefaultWorkers = 8;

struct alignas(64) Shard {
    std::mutex mu;
    std::unordered_map<uint64_t, uint64_t> map;
};

inline uint64_t mix64(uint64_t z) {
    z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9ULL;
    z = (z ^ (z >> 27)) * 0x94d049bb133111ebULL;
    return z ^ (z >> 31);
}

inline uint64_t next_rand(uint64_t& state) {
    state += 0x9e3779b97f4a7c15ULL;
    return mix64(state);
}

inline std::size_t shard_index(uint64_t key) {
    return static_cast<std::size_t>(mix64(key) & (kNumShards - 1));
}

} // namespace

int main(int argc, char** argv) {
    int ops_per_worker = kDefaultOps;
    int workers = kDefaultWorkers;
    if (const char* q = std::getenv("BENCH_QUICK"); q != nullptr && std::strcmp(q, "1") == 0) {
        ops_per_worker = kQuickOps;
    }
    if (argc > 1) {
        int v = std::atoi(argv[1]);
        if (v > 0) {
            ops_per_worker = v;
        }
    }
    if (argc > 2) {
        int v = std::atoi(argv[2]);
        if (v > 0) {
            workers = (v > 16) ? 16 : v;
        }
    }

    std::array<Shard, kNumShards> shards;
    for (auto& sh : shards) {
        sh.map.reserve(1024);
    }

    for (int w = 0; w < workers; ++w) {
        uint64_t wu = static_cast<uint64_t>(w);
        for (uint64_t k = 0; k < kInitKeys; ++k) {
            uint64_t key = (k << 4) | wu;
            uint64_t val = mix64(key ^ 0x123456789abcdef0ULL);
            shards[shard_index(key)].map.emplace(key, val);
        }
    }

    std::vector<uint64_t> worker_acc(static_cast<std::size_t>(workers), 0);
    std::vector<std::thread> threads;
    threads.reserve(static_cast<std::size_t>(workers));

    auto start = std::chrono::steady_clock::now();
    for (int w = 0; w < workers; ++w) {
        threads.emplace_back([&, w] {
            uint64_t wu = static_cast<uint64_t>(w);
            uint64_t state = 0x517cc1b727220a95ULL ^ ((wu + 1) * 0x9e3779b97f4a7c15ULL);
            uint64_t acc = 0;
            for (int i = 0; i < ops_per_worker; ++i) {
                uint64_t r1 = next_rand(state);
                uint64_t r2 = next_rand(state);
                uint64_t local_key = ((r1 % 10) < 8) ? ((r1 >> 8) & 63ULL) : ((r1 >> 8) & 4095ULL);
                uint64_t key = (local_key << 4) | wu;
                Shard& sh = shards[shard_index(key)];
                uint64_t op = r2 % 10;
                if (op < 7) {
                    bool found = false;
                    uint64_t val = 0;
                    {
                        std::lock_guard<std::mutex> lk(sh.mu);
                        auto it = sh.map.find(key);
                        if (it != sh.map.end()) {
                            found = true;
                            val = it->second;
                        }
                    }
                    if (found) {
                        acc ^= mix64(val ^ key);
                    } else {
                        acc ^= mix64(key ^ 0xdeadbeefcafebabeULL);
                    }
                } else if (op < 9) {
                    uint64_t new_val = r2 ^ (static_cast<uint64_t>(i) * 0x9e3779b97f4a7c15ULL);
                    {
                        std::lock_guard<std::mutex> lk(sh.mu);
                        sh.map[key] = new_val;
                    }
                    acc += new_val;
                } else {
                    if ((i & 1) == 0) {
                        {
                            std::lock_guard<std::mutex> lk(sh.mu);
                            sh.map.erase(key);
                        }
                        acc ^= mix64(key ^ static_cast<uint64_t>(i));
                    } else {
                        uint64_t nxt = 0;
                        {
                            std::lock_guard<std::mutex> lk(sh.mu);
                            nxt = ++sh.map[key];
                        }
                        acc += nxt;
                    }
                }
            }
            worker_acc[static_cast<std::size_t>(w)] = acc;
        });
    }
    for (auto& t : threads) {
        t.join();
    }
    int64_t elapsed_ns = std::chrono::duration_cast<std::chrono::nanoseconds>(
                             std::chrono::steady_clock::now() - start)
                             .count();

    uint64_t worker_xor = 0;
    for (uint64_t a : worker_acc) {
        worker_xor ^= a;
    }
    uint64_t store_hash = 0;
    uint64_t live_keys = 0;
    for (const auto& sh : shards) {
        for (const auto& kv : sh.map) {
            store_hash ^= mix64(kv.first ^ mix64(kv.second));
            ++live_keys;
        }
    }
    uint64_t checksum = mix64(worker_xor ^ store_hash ^ (live_keys * 0x9e3779b97f4a7c15ULL));
    long long total_ops = static_cast<long long>(workers) * static_cast<long long>(ops_per_worker);

    std::printf("RESULT sharded_kv checksum=%016llx ops=%lld elapsed_ns=%lld shards=%zu workers=%d live_keys=%llu\n",
                static_cast<unsigned long long>(checksum),
                total_ops,
                static_cast<long long>(elapsed_ns),
                kNumShards,
                workers,
                static_cast<unsigned long long>(live_keys));
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(checksum));
    return 0;
}
