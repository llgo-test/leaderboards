#include <chrono>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <vector>

namespace {

inline double eval_a(int i, int j) {
    return 1.0 / static_cast<double>(((i + j) * (i + j + 1)) / 2 + i + 1);
}

__attribute__((noinline))
void times(double* __restrict dst, const double* __restrict src, int n) {
    for (int i = 0; i < n; i++) {
        double sum = 0.0;
        for (int j = 0; j < n; j++) {
            sum += eval_a(i, j) * src[j];
        }
        dst[i] = sum;
    }
}

__attribute__((noinline))
void times_trans(double* __restrict dst, const double* __restrict src, int n) {
    for (int i = 0; i < n; i++) {
        double sum = 0.0;
        for (int j = 0; j < n; j++) {
            sum += eval_a(j, i) * src[j];
        }
        dst[i] = sum;
    }
}

void a_ta(std::vector<double>& dst, std::vector<double>& tmp, const std::vector<double>& src, int n) {
    times(tmp.data(), src.data(), n);
    times_trans(dst.data(), tmp.data(), n);
}

} // namespace

int main(int argc, char** argv) {
    int n = 1500;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        n = 400;
    }
    if (argc > 1) {
        int v = std::atoi(argv[1]);
        if (v > 0) n = v;
    }

    std::vector<double> u(static_cast<size_t>(n), 1.0);
    std::vector<double> v(static_cast<size_t>(n), 0.0);
    std::vector<double> tmp(static_cast<size_t>(n), 0.0);

    auto t0 = std::chrono::steady_clock::now();
    for (int i = 0; i < 10; i++) {
        a_ta(v, tmp, u, n);
        a_ta(u, tmp, v, n);
    }
    double vBv = 0.0, vv = 0.0;
    for (int i = 0; i < n; i++) {
        vBv += u[i] * v[i];
        vv += v[i] * v[i];
    }
    double res = std::sqrt(vBv / vv);
    auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();

    long long ops = static_cast<long long>(n) * static_cast<long long>(n) * 40LL;
    std::printf("RESULT spectralnorm checksum=%.9f ops=%lld elapsed_ns=%lld\n",
                res, ops, static_cast<long long>(elapsed));
    std::printf("CHECKSUM %.9f\n", res);
    return 0;
}
