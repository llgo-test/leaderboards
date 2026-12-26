#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

static inline double eval_a(int i, int j) {
    return 1.0 / (double)(((i + j) * (i + j + 1)) / 2 + i + 1);
}

__attribute__((noinline))
static void times(double *dst, const double *src, int n) {
    for (int i = 0; i < n; i++) {
        double sum = 0.0;
        for (int j = 0; j < n; j++) {
            sum += eval_a(i, j) * src[j];
        }
        dst[i] = sum;
    }
}

__attribute__((noinline))
static void times_trans(double *dst, const double *src, int n) {
    for (int i = 0; i < n; i++) {
        double sum = 0.0;
        for (int j = 0; j < n; j++) {
            sum += eval_a(j, i) * src[j];
        }
        dst[i] = sum;
    }
}

static void a_ta(double *dst, double *tmp, const double *src, int n) {
    times(tmp, src, n);
    times_trans(dst, tmp, n);
}

int main(int argc, char **argv) {
    int n = 1500;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        n = 400;
    }
    if (argc > 1) {
        int v = atoi(argv[1]);
        if (v > 0) n = v;
    }

    double *u = (double *)malloc((size_t)n * sizeof(double));
    double *v = (double *)malloc((size_t)n * sizeof(double));
    double *tmp = (double *)malloc((size_t)n * sizeof(double));
    for (int i = 0; i < n; i++) {
        u[i] = 1.0;
    }

    int64_t t0 = now_ns();
    for (int i = 0; i < 10; i++) {
        a_ta(v, tmp, u, n);
        a_ta(u, tmp, v, n);
    }
    double vBv = 0.0, vv = 0.0;
    for (int i = 0; i < n; i++) {
        vBv += u[i] * v[i];
        vv += v[i] * v[i];
    }
    double res = sqrt(vBv / vv);
    int64_t elapsed = now_ns() - t0;

    free(u);
    free(v);
    free(tmp);

    printf("RESULT spectralnorm checksum=%.9f ops=%lld elapsed_ns=%lld\n",
           res, (long long)n * (long long)n * 40LL, (long long)elapsed);
    printf("CHECKSUM %.9f\n", res);
    return 0;
}
