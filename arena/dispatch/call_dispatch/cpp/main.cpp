#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <functional>
#include <memory>
#include <vector>

namespace {

constexpr uint64_t kStepMul = 6364136223846793005ULL;

__attribute__((noinline))
uint64_t step_direct(uint64_t acc, uint64_t x) {
    return acc * kStepMul + x + 1ULL;
}

using StepFn = uint64_t (*)(uint64_t, uint64_t);
static volatile StepFn g_indirect_fn = step_direct;

template <typename F>
__attribute__((noinline))
uint64_t run_nonescape_lambda(int n, const F& fn) {
    uint64_t acc = 1;
    for (int i = 0; i < n; i++) {
        acc = fn(acc, static_cast<uint64_t>(i));
    }
    return acc;
}

static std::vector<std::function<uint64_t(uint64_t, uint64_t)>> g_escaped_closures;

__attribute__((noinline))
std::function<uint64_t(uint64_t, uint64_t)> make_escaped_closure(uint64_t b1, uint64_t b2) {
    return [b1, b2](uint64_t acc, uint64_t x) -> uint64_t {
        return acc * kStepMul + x + b1 + b2;
    };
}

struct Stepper {
    virtual ~Stepper() = default;
    virtual uint64_t step(uint64_t acc, uint64_t x) const = 0;
};

struct MonoImpl final : Stepper {
    uint64_t k;
    explicit MonoImpl(uint64_t k_in) : k(k_in) {}
    __attribute__((noinline))
    uint64_t step(uint64_t acc, uint64_t x) const override {
        return acc * kStepMul + x + k;
    }
};

#define DEFINE_MEGA_CLASS(IDX) \
struct Mega##IDX final : Stepper { \
    uint64_t k; \
    explicit Mega##IDX(uint64_t k_in) : k(k_in) {} \
    __attribute__((noinline)) \
    uint64_t step(uint64_t acc, uint64_t x) const override { \
        return acc * kStepMul + x + k; \
    } \
};

DEFINE_MEGA_CLASS(0)
DEFINE_MEGA_CLASS(1)
DEFINE_MEGA_CLASS(2)
DEFINE_MEGA_CLASS(3)
DEFINE_MEGA_CLASS(4)
DEFINE_MEGA_CLASS(5)
DEFINE_MEGA_CLASS(6)
DEFINE_MEGA_CLASS(7)

__attribute__((noinline))
uint64_t run_mono_iface(int n, const Stepper* s) {
    uint64_t acc = 1;
    for (int i = 0; i < n; i++) {
        acc = s->step(acc, static_cast<uint64_t>(i));
    }
    return acc;
}

__attribute__((noinline))
uint64_t run_mega_iface(int n, const std::vector<const Stepper*>& table) {
    uint64_t acc = 1;
    size_t mask = table.size() - 1;
    for (int i = 0; i < n; i++) {
        acc = table[static_cast<size_t>(i) & mask]->step(acc, static_cast<uint64_t>(i));
    }
    return acc;
}

} // namespace

int main() {
    int n = 20000000;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        n = 2000000;
    }

    auto t0 = std::chrono::steady_clock::now();
    uint64_t c_direct = 1;
    for (int i = 0; i < n; i++) {
        c_direct = step_direct(c_direct, static_cast<uint64_t>(i));
    }
    auto d_direct = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT direct checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_direct), n, static_cast<long long>(d_direct));

    t0 = std::chrono::steady_clock::now();
    uint64_t c_func_ptr = 1;
    StepFn fn = g_indirect_fn;
    for (int i = 0; i < n; i++) {
        c_func_ptr = fn(c_func_ptr, static_cast<uint64_t>(i));
    }
    auto d_func_ptr = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT func_ptr checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_func_ptr), n, static_cast<long long>(d_func_ptr));

    volatile uint64_t vb1 = 3, vb2 = 4;
    uint64_t b1 = vb1, b2 = vb2;
    auto nonesc_lambda = [b1, b2](uint64_t acc, uint64_t x) __attribute__((noinline)) -> uint64_t {
        return acc * kStepMul + x + b1 + b2;
    };
    t0 = std::chrono::steady_clock::now();
    uint64_t c_nonesc = run_nonescape_lambda(n, nonesc_lambda);
    auto d_nonesc = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT closure_nonescape checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_nonesc), n, static_cast<long long>(d_nonesc));

    g_escaped_closures.clear();
    g_escaped_closures.push_back(make_escaped_closure(5, 6));
    const auto& efn = g_escaped_closures[0];
    t0 = std::chrono::steady_clock::now();
    uint64_t c_esc = 1;
    for (int i = 0; i < n; i++) {
        c_esc = efn(c_esc, static_cast<uint64_t>(i));
    }
    auto d_esc = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT closure_escape checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_esc), n, static_cast<long long>(d_esc));

    MonoImpl mono_impl(3);
    const Stepper* volatile mono_ptr = &mono_impl;
    t0 = std::chrono::steady_clock::now();
    uint64_t c_mono = run_mono_iface(n, mono_ptr);
    auto d_mono = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT iface_mono checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_mono), n, static_cast<long long>(d_mono));

    std::vector<std::unique_ptr<Stepper>> impls;
    impls.push_back(std::make_unique<Mega0>(1));
    impls.push_back(std::make_unique<Mega1>(2));
    impls.push_back(std::make_unique<Mega2>(3));
    impls.push_back(std::make_unique<Mega3>(4));
    impls.push_back(std::make_unique<Mega4>(5));
    impls.push_back(std::make_unique<Mega5>(6));
    impls.push_back(std::make_unique<Mega6>(7));
    impls.push_back(std::make_unique<Mega7>(8));

    std::vector<const Stepper*> table(4096);
    uint64_t rng = 0x123456789abcdef0ULL;
    for (size_t i = 0; i < table.size(); i++) {
        rng = rng * kStepMul + 1442695040888963407ULL;
        table[i] = impls[(rng >> 61) & 7ULL].get();
    }
    t0 = std::chrono::steady_clock::now();
    uint64_t c_mega = run_mega_iface(n, table);
    auto d_mega = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    std::printf("RESULT iface_mega checksum=%016llx ops=%d elapsed_ns=%lld\n",
                static_cast<unsigned long long>(c_mega), n, static_cast<long long>(d_mega));

    uint64_t combined = c_direct ^ c_func_ptr ^ c_nonesc ^ c_esc ^ c_mono ^ c_mega;
    std::printf("CHECKSUM %016llx\n", static_cast<unsigned long long>(combined));
    return 0;
}
