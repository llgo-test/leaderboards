#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

typedef struct Node {
    struct Node *left;
    struct Node *right;
} Node;

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

static Node *make_tree(int depth) {
    Node *n = (Node *)malloc(sizeof(Node));
    if (depth <= 0) {
        n->left = NULL;
        n->right = NULL;
        return n;
    }
    n->left = make_tree(depth - 1);
    n->right = make_tree(depth - 1);
    return n;
}

static int64_t check_tree(const Node *n) {
    if (n->left == NULL) {
        return 1;
    }
    return 1 + check_tree(n->left) + check_tree(n->right);
}

static void free_tree(Node *n) {
    if (n->left != NULL) {
        free_tree(n->left);
        free_tree(n->right);
    }
    free(n);
}

int main(int argc, char **argv) {
    int max_depth = 16;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        max_depth = 13;
    }
    if (argc > 1) {
        int v = atoi(argv[1]);
        if (v >= 6) max_depth = v;
    }
    const int min_depth = 4;
    int stretch_depth = max_depth + 1;

    int64_t t0 = now_ns();
    int64_t total = 0;

    Node *stretch = make_tree(stretch_depth);
    total += check_tree(stretch);
    free_tree(stretch);

    Node *long_lived = make_tree(max_depth);

    for (int depth = min_depth; depth <= max_depth; depth += 2) {
        int iterations = 1 << (max_depth - depth + min_depth);
        int64_t check = 0;
        for (int i = 0; i < iterations; i++) {
            Node *t = make_tree(depth);
            check += check_tree(t);
            free_tree(t);
        }
        total += check;
    }

    total += check_tree(long_lived);
    free_tree(long_lived);
    int64_t elapsed = now_ns() - t0;

    printf("RESULT binarytrees checksum=%lld ops=%lld elapsed_ns=%lld\n",
           (long long)total, (long long)total, (long long)elapsed);
    printf("CHECKSUM %lld\n", (long long)total);
    return 0;
}
