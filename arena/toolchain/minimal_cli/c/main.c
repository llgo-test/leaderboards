#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static uint64_t compute_fnv(uint64_t n) {
    uint64_t h = 0xcbf29ce484222325ULL;
    const uint64_t prime = 0x100000001b3ULL;
    for (uint64_t i = 0; i < n; ++i) {
        uint64_t x = i * 0x9e3779b97f4a7c15ULL + 0xbf58476d1ce4e5b9ULL;
        h = (h ^ (x & 0xffULL)) * prime;
        h = (h ^ ((x >> 8) & 0xffULL)) * prime;
        h = (h ^ ((x >> 16) & 0xffULL)) * prime;
        h = (h ^ ((x >> 24) & 0xffULL)) * prime;
    }
    return h;
}

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

int main(int argc, char **argv) {
    uint64_t n = 10000;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        n = 1000;
    }
    if (argc > 1) {
        unsigned long long v = strtoull(argv[1], NULL, 10);
        if (v > 0) {
            n = (uint64_t)v;
        }
    }

    int64_t t0 = now_ns();
    uint64_t chk = compute_fnv(n);
    int64_t elapsed = now_ns() - t0;

    printf("RESULT cold_start checksum=%016llx ops=%llu elapsed_ns=%lld\n",
           (unsigned long long)chk, (unsigned long long)n, (long long)elapsed);
    printf("CHECKSUM %016llx\n", (unsigned long long)chk);
    return 0;
}
