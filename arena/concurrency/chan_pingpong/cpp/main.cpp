#include <array>
#include <atomic>
#include <chrono>
#include <condition_variable>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <mutex>
#include <thread>
#include <vector>

namespace {

// Synchronous unbuffered rendezvous channel (capacity 0).
template <typename T>
class UnbufChannel {
public:
    void send(T v) {
        std::unique_lock<std::mutex> lk(mu_);
        cv_slot_.wait(lk, [&] { return !has_val_; });
        val_ = v;
        has_val_ = true;
        uint64_t my_ticket = ++ticket_;
        cv_recv_.notify_one();
        cv_done_.wait(lk, [&] { return done_ticket_ >= my_ticket; });
    }

    T recv() {
        std::unique_lock<std::mutex> lk(mu_);
        cv_recv_.wait(lk, [&] { return has_val_; });
        T out = val_;
        has_val_ = false;
        done_ticket_ = ticket_;
        cv_done_.notify_all();
        cv_slot_.notify_one();
        return out;
    }

private:
    std::mutex mu_;
    std::condition_variable cv_slot_;
    std::condition_variable cv_recv_;
    std::condition_variable cv_done_;
    bool has_val_ = false;
    T val_{};
    uint64_t ticket_ = 0;
    uint64_t done_ticket_ = 0;
};

// Bounded ring-buffer channel (capacity CAP).
template <typename T, std::size_t CAP>
class BoundedChannel {
public:
    void send(T v) {
        std::unique_lock<std::mutex> lk(mu_);
        cv_not_full_.wait(lk, [&] { return count_ < CAP; });
        buf_[tail_] = v;
        tail_ = (tail_ + 1) % CAP;
        ++count_;
        cv_not_empty_.notify_one();
    }

    T recv() {
        std::unique_lock<std::mutex> lk(mu_);
        cv_not_empty_.wait(lk, [&] { return count_ > 0; });
        T out = buf_[head_];
        head_ = (head_ + 1) % CAP;
        --count_;
        cv_not_full_.notify_one();
        return out;
    }

private:
    std::mutex mu_;
    std::condition_variable cv_not_full_;
    std::condition_variable cv_not_empty_;
    std::array<T, CAP> buf_{};
    std::size_t head_ = 0;
    std::size_t tail_ = 0;
    std::size_t count_ = 0;
};

uint64_t run_ping_pong_unbuf(int n) {
    UnbufChannel<uint64_t> ch1;
    UnbufChannel<uint64_t> ch2;
    BoundedChannel<uint64_t, 1> done;

    std::thread worker([&] {
        uint64_t acc = 0;
        for (int i = 0; i < n; ++i) {
            uint64_t v = ch1.recv();
            acc += v;
            ch2.send(v + 1);
        }
        done.send(acc);
    });

    uint64_t sum = 0;
    for (int i = 0; i < n; ++i) {
        ch1.send(static_cast<uint64_t>(i + 1));
        sum += ch2.recv();
    }
    uint64_t acc = done.recv();
    worker.join();
    return sum ^ acc;
}

uint64_t run_ping_pong_buf64(int n) {
    BoundedChannel<uint64_t, 64> ch1;
    BoundedChannel<uint64_t, 64> ch2;
    BoundedChannel<uint64_t, 1> done;

    std::thread worker([&] {
        uint64_t acc = 0;
        for (int i = 0; i < n; ++i) {
            uint64_t v = ch1.recv();
            acc += v;
            ch2.send(v + 1);
        }
        done.send(acc);
    });

    uint64_t sum = 0;
    for (int i = 0; i < n; ++i) {
        ch1.send(static_cast<uint64_t>(i + 1));
        sum += ch2.recv();
    }
    uint64_t acc = done.recv();
    worker.join();
    return sum ^ acc;
}

// Spawn and join n genuine OS threads in bounded concurrency waves to stay
// below per-process OS thread limits while still performing n real spawns/joins.
uint64_t run_fanout(int n) {
    constexpr int kWave = 64;
    std::atomic<uint64_t> total{0};
    std::vector<std::thread> batch;
    batch.reserve(kWave);

    for (int base = 0; base < n; base += kWave) {
        int count = (base + kWave <= n) ? kWave : (n - base);
        batch.clear();
        for (int j = 0; j < count; ++j) {
            uint64_t x = static_cast<uint64_t>(base + j + 1);
            batch.emplace_back([&total, x] {
                total.fetch_add(x * 3 + 1, std::memory_order_relaxed);
            });
        }
        for (auto& t : batch) {
            t.join();
        }
    }
    return total.load(std::memory_order_relaxed);
}

uint64_t run_contention(int workers, int iters) {
    std::mutex mu;
    uint64_t mu_count = 0;
    std::atomic<uint64_t> atom_count{0};
    std::vector<std::thread> threads;
    threads.reserve(static_cast<std::size_t>(workers));

    for (int w = 0; w < workers; ++w) {
        threads.emplace_back([&] {
            for (int i = 0; i < iters; ++i) {
                {
                    std::lock_guard<std::mutex> lk(mu);
                    ++mu_count;
                }
                atom_count.fetch_add(1, std::memory_order_relaxed);
            }
        });
    }
    for (auto& t : threads) {
        t.join();
    }
    return mu_count * 1000003ULL + atom_count.load(std::memory_order_relaxed);
}

int64_t elapsed_ns(std::chrono::steady_clock::time_point t0) {
    return std::chrono::duration_cast<std::chrono::nanoseconds>(
               std::chrono::steady_clock::now() - t0)
        .count();
}

} // namespace

int main() {
    int n_ping = 200000;
    int n_fanout = 20000;
    int n_cont_iters = 80000;
    if (const char* q = std::getenv("BENCH_QUICK"); q != nullptr && std::strcmp(q, "1") == 0) {
        n_ping = 30000;
        n_fanout = 4000;
        n_cont_iters = 15000;
    }

    auto t0 = std::chrono::steady_clock::now();
    uint64_t c_p1 = run_ping_pong_unbuf(n_ping);
    int64_t d_p1 = elapsed_ns(t0);
    std::printf("RESULT chan_unbuf_p1 checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_p1), n_ping,
                static_cast<long long>(d_p1));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_pn = run_ping_pong_unbuf(n_ping);
    int64_t d_pn = elapsed_ns(t0);
    std::printf("RESULT chan_unbuf_pn checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_pn), n_ping,
                static_cast<long long>(d_pn));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_buf = run_ping_pong_buf64(n_ping);
    int64_t d_buf = elapsed_ns(t0);
    std::printf("RESULT chan_buf64_pn checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_buf), n_ping,
                static_cast<long long>(d_buf));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_fan = run_fanout(n_fanout);
    int64_t d_fan = elapsed_ns(t0);
    std::printf("RESULT goroutine_fanout checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_fan), n_fanout,
                static_cast<long long>(d_fan));

    constexpr int kWorkers = 8;
    t0 = std::chrono::steady_clock::now();
    uint64_t c_cont = run_contention(kWorkers, n_cont_iters);
    int64_t d_cont = elapsed_ns(t0);
    std::printf("RESULT mutex_atomic_contention checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_cont), kWorkers * n_cont_iters,
                static_cast<long long>(d_cont));

    uint64_t combined = c_p1 ^ c_pn ^ c_buf ^ c_fan ^ c_cont;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
