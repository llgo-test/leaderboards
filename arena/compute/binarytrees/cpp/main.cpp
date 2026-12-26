#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <memory>

namespace {

struct Node {
    std::unique_ptr<Node> left;
    std::unique_ptr<Node> right;
};

std::unique_ptr<Node> make_tree(int depth) {
    auto n = std::make_unique<Node>();
    if (depth > 0) {
        n->left = make_tree(depth - 1);
        n->right = make_tree(depth - 1);
    }
    return n;
}

int64_t check_tree(const Node* n) {
    if (!n->left) {
        return 1;
    }
    return 1 + check_tree(n->left.get()) + check_tree(n->right.get());
}

} // namespace

int main(int argc, char** argv) {
    int max_depth = 16;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        max_depth = 13;
    }
    if (argc > 1) {
        int v = std::atoi(argv[1]);
        if (v >= 6) max_depth = v;
    }
    const int min_depth = 4;
    const int stretch_depth = max_depth + 1;

    auto t0 = std::chrono::steady_clock::now();
    int64_t total = 0;

    {
        auto stretch = make_tree(stretch_depth);
        total += check_tree(stretch.get());
    }

    auto long_lived = make_tree(max_depth);

    for (int depth = min_depth; depth <= max_depth; depth += 2) {
        int iterations = 1 << (max_depth - depth + min_depth);
        int64_t check = 0;
        for (int i = 0; i < iterations; i++) {
            auto t = make_tree(depth);
            check += check_tree(t.get());
        }
        total += check;
    }

    total += check_tree(long_lived.get());
    auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();

    std::printf("RESULT binarytrees checksum=%lld ops=%lld elapsed_ns=%lld\n",
                static_cast<long long>(total), static_cast<long long>(total),
                static_cast<long long>(elapsed));
    std::printf("CHECKSUM %lld\n", static_cast<long long>(total));
    return 0;
}
