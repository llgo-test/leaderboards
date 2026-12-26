#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static const uint64_t STEP_MUL = 6364136223846793005ULL;

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

__attribute__((noinline))
static uint64_t step_direct(uint64_t acc, uint64_t x) {
    return acc * STEP_MUL + x + 1ULL;
}

typedef uint64_t (*step_fn)(uint64_t, uint64_t);
static volatile step_fn g_indirect_fn = step_direct;

typedef struct {
    uint64_t (*fn)(void *env, uint64_t acc, uint64_t x);
    void *env;
} Closure;

typedef struct {
    uint64_t b1;
    uint64_t b2;
} BiasEnv;

__attribute__((noinline))
static uint64_t closure_body(void *env, uint64_t acc, uint64_t x) {
    const BiasEnv *e = (const BiasEnv *)env;
    return acc * STEP_MUL + x + e->b1 + e->b2;
}

__attribute__((noinline))
static uint64_t run_closure(int n, Closure c) {
    uint64_t acc = 1;
    for (int i = 0; i < n; i++) {
        acc = c.fn(c.env, acc, (uint64_t)i);
    }
    return acc;
}

typedef struct {
    uint64_t (*step)(void *self, uint64_t acc, uint64_t x);
} VTable;

typedef struct {
    const VTable *vt;
    void *data;
} Iface;

typedef struct { uint64_t k; } Impl;

#define DEFINE_MEGA_FN(IDX) \
__attribute__((noinline)) \
static uint64_t mega_step_##IDX(void *self, uint64_t acc, uint64_t x) { \
    const Impl *m = (const Impl *)self; \
    return acc * STEP_MUL + x + m->k; \
} \
static const VTable vt_##IDX = { mega_step_##IDX };

DEFINE_MEGA_FN(0)
DEFINE_MEGA_FN(1)
DEFINE_MEGA_FN(2)
DEFINE_MEGA_FN(3)
DEFINE_MEGA_FN(4)
DEFINE_MEGA_FN(5)
DEFINE_MEGA_FN(6)
DEFINE_MEGA_FN(7)

__attribute__((noinline))
static uint64_t run_mono_iface(int n, Iface s) {
    uint64_t acc = 1;
    for (int i = 0; i < n; i++) {
        acc = s.vt->step(s.data, acc, (uint64_t)i);
    }
    return acc;
}

__attribute__((noinline))
static uint64_t run_mega_iface(int n, const Iface *table, int mask) {
    uint64_t acc = 1;
    for (int i = 0; i < n; i++) {
        Iface s = table[i & mask];
        acc = s.vt->step(s.data, acc, (uint64_t)i);
    }
    return acc;
}

int main(void) {
    int n = 20000000;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        n = 2000000;
    }

    int64_t t0 = now_ns();
    uint64_t c_direct = 1;
    for (int i = 0; i < n; i++) {
        c_direct = step_direct(c_direct, (uint64_t)i);
    }
    int64_t d_direct = now_ns() - t0;
    printf("RESULT direct checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_direct, n, (long long)d_direct);

    t0 = now_ns();
    uint64_t c_func_ptr = 1;
    step_fn fn = g_indirect_fn;
    for (int i = 0; i < n; i++) {
        c_func_ptr = fn(c_func_ptr, (uint64_t)i);
    }
    int64_t d_func_ptr = now_ns() - t0;
    printf("RESULT func_ptr checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_func_ptr, n, (long long)d_func_ptr);

    BiasEnv stack_env = {3, 4};
    Closure nonesc = {closure_body, &stack_env};
    t0 = now_ns();
    uint64_t c_nonesc = run_closure(n, nonesc);
    int64_t d_nonesc = now_ns() - t0;
    printf("RESULT closure_nonescape checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_nonesc, n, (long long)d_nonesc);

    BiasEnv *heap_env = (BiasEnv *)malloc(sizeof(BiasEnv));
    heap_env->b1 = 5;
    heap_env->b2 = 6;
    Closure esc = {closure_body, heap_env};
    t0 = now_ns();
    uint64_t c_esc = run_closure(n, esc);
    int64_t d_esc = now_ns() - t0;
    free(heap_env);
    printf("RESULT closure_escape checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_esc, n, (long long)d_esc);

    Impl mono_data = {3};
    Iface mono = {&vt_0, &mono_data};
    t0 = now_ns();
    uint64_t c_mono = run_mono_iface(n, mono);
    int64_t d_mono = now_ns() - t0;
    printf("RESULT iface_mono checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_mono, n, (long long)d_mono);

    Impl impl_data[8] = {{1}, {2}, {3}, {4}, {5}, {6}, {7}, {8}};
    const VTable *vts[8] = {&vt_0, &vt_1, &vt_2, &vt_3, &vt_4, &vt_5, &vt_6, &vt_7};
    Iface table[4096];
    uint64_t rng = 0x123456789abcdef0ULL;
    for (int i = 0; i < 4096; i++) {
        rng = rng * STEP_MUL + 1442695040888963407ULL;
        int idx = (int)((rng >> 61) & 7ULL);
        table[i].vt = vts[idx];
        table[i].data = &impl_data[idx];
    }
    t0 = now_ns();
    uint64_t c_mega = run_mega_iface(n, table, 4095);
    int64_t d_mega = now_ns() - t0;
    printf("RESULT iface_mega checksum=%016llx ops=%d elapsed_ns=%lld\n",
           (unsigned long long)c_mega, n, (long long)d_mega);

    uint64_t combined = c_direct ^ c_func_ptr ^ c_nonesc ^ c_esc ^ c_mono ^ c_mega;
    printf("CHECKSUM %016llx\n", (unsigned long long)combined);
    return 0;
}
