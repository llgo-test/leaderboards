#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static const uint64_t FNV_OFFSET = 14695981039346656037ULL;
static const uint64_t FNV_PRIME = 1099511628211ULL;
static const uint64_t LCG_MUL = 6364136223846793005ULL;
static const uint64_t LCG_INC = 1442695040888963407ULL;

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

static inline uint64_t mix_key(uint64_t i) {
    uint64_t x = (i + 1ULL) * 0x9e3779b97f4a7c15ULL;
    return x ^ (x >> 32);
}

static inline uint64_t hash_u64(uint64_t k) {
    k ^= k >> 33;
    k *= 0xff51afd7ed558ccdULL;
    k ^= k >> 33;
    k *= 0xc4ceb9fe1a85ec53ULL;
    k ^= k >> 33;
    return k;
}

__attribute__((noinline))
static uint64_t run_sieve(int n) {
    uint8_t *is_comp = (uint8_t *)calloc((size_t)(n + 1), 1);
    is_comp[0] = 1;
    is_comp[1] = 1;
    for (int p = 2; (int64_t)p * p <= n; p++) {
        if (is_comp[p] == 0) {
            for (int m = p * p; m <= n; m += p) {
                is_comp[m] = 1;
            }
        }
    }
    uint64_t count = 0;
    uint64_t h = FNV_OFFSET;
    for (int i = 2; i <= n; i++) {
        if (is_comp[i] == 0) {
            count++;
            h = (h ^ (uint64_t)i) * FNV_PRIME;
        }
    }
    free(is_comp);
    return h ^ (count << 32);
}

static int cmp_i64(const void *a, const void *b) {
    int64_t va = *(const int64_t *)a;
    int64_t vb = *(const int64_t *)b;
    return (va > vb) - (va < vb);
}

__attribute__((noinline))
static void run_sort_i64(int64_t *arr, size_t n) {
    qsort(arr, n, sizeof(int64_t), cmp_i64);
}

typedef struct {
    uint64_t key;
    uint64_t val;
    uint8_t used;
} MapEntry;

__attribute__((noinline))
static uint64_t run_hashmap_lookup(int num_keys, int num_lookups) {
    size_t cap = 16;
    while (cap < (size_t)num_keys * 2) {
        cap <<= 1;
    }
    size_t mask = cap - 1;
    MapEntry *table = (MapEntry *)calloc(cap, sizeof(MapEntry));

    for (int i = 0; i < num_keys; i++) {
        uint64_t k = mix_key((uint64_t)i);
        uint64_t v = k ^ 0x517cc1b727220a95ULL;
        size_t idx = (size_t)hash_u64(k) & mask;
        while (table[idx].used) {
            if (table[idx].key == k) {
                table[idx].val = v;
                break;
            }
            idx = (idx + 1) & mask;
        }
        if (!table[idx].used) {
            table[idx].key = k;
            table[idx].val = v;
            table[idx].used = 1;
        }
    }

    uint64_t rng = 0x123456789abcdef0ULL;
    uint64_t acc = FNV_OFFSET;
    uint64_t hits = 0;
    uint64_t span = (uint64_t)num_keys * 2ULL;
    for (int i = 0; i < num_lookups; i++) {
        rng = rng * LCG_MUL + LCG_INC;
        uint64_t q_idx = rng % span;
        uint64_t qk = mix_key(q_idx);
        size_t idx = (size_t)hash_u64(qk) & mask;
        int found = 0;
        uint64_t val = 0;
        while (table[idx].used) {
            if (table[idx].key == qk) {
                val = table[idx].val;
                found = 1;
                break;
            }
            idx = (idx + 1) & mask;
        }
        if (found) {
            acc = (acc ^ val) * FNV_PRIME + 1ULL;
            hits++;
        } else {
            acc = (acc ^ qk) * FNV_PRIME;
        }
    }
    free(table);
    return acc ^ (hits << 32);
}

int main(int argc, char **argv) {
    int sieve_n = 4000000;
    int sort_n = 500000;
    int map_keys = 100000;
    int map_lookups = 1000000;
    int quick = 0;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        quick = 1;
    }
    if (argc > 1 && strcmp(argv[1], "quick") == 0) {
        quick = 1;
    }
    if (quick) {
        sieve_n = 500000;
        sort_n = 100000;
        map_keys = 20000;
        map_lookups = 200000;
    }

    int64_t t0 = now_ns();
    uint64_t c_sieve = run_sieve(sieve_n);
    int64_t d_sieve = now_ns() - t0;
    printf("RESULT sieve checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_sieve, sieve_n, (long long)d_sieve);

    int64_t *arr = (int64_t *)malloc((size_t)sort_n * sizeof(int64_t));
    uint64_t rng = 0x9e3779b97f4a7c15ULL;
    for (int i = 0; i < sort_n; i++) {
        rng = rng * LCG_MUL + LCG_INC;
        arr[i] = (int64_t)(rng ^ (rng >> 33));
    }
    t0 = now_ns();
    run_sort_i64(arr, (size_t)sort_n);
    int64_t d_sort = now_ns() - t0;
    uint64_t c_sort = FNV_OFFSET;
    for (int i = 0; i < sort_n; i++) {
        c_sort = (c_sort ^ (uint64_t)arr[i]) * FNV_PRIME;
    }
    free(arr);
    printf("RESULT sort_i64 checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_sort, sort_n, (long long)d_sort);

    t0 = now_ns();
    uint64_t c_map = run_hashmap_lookup(map_keys, map_lookups);
    int64_t d_map = now_ns() - t0;
    printf("RESULT hashmap_lookup checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_map, map_keys + map_lookups, (long long)d_map);

    uint64_t combined = c_sieve ^ c_sort ^ c_map;
    printf("CHECKSUM %016llx\n", (unsigned long long)combined);
    return 0;
}
