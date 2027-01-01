// arena/compute/binarytrees/grace/main.grace
use std.str
use std.sys
use std.time

enum Tree {
    Leaf,
    Node(Tree, Tree),
}

fn make_tree(depth: i64) -> Tree {
    if depth <= 0 {
        return Tree.Leaf
    }
    Tree.Node(make_tree(depth - 1), make_tree(depth - 1))
}

fn check_tree(t: Tree) -> i64 {
    match t {
        .Leaf => 1,
        .Node(l, r) => 1 + check_tree(l) + check_tree(r),
    }
}

pub fn main() -> i64 {
    var max_depth: i64 = 16
    if str.eq(sys.env("BENCH_QUICK"), "1") {
        max_depth = 13
    }
    if sys.argc() > 1 {
        let parsed = str.parse_i64_or(sys.arg(1), 0)
        if parsed >= 6 { max_depth = parsed }
    }
    let min_depth: i64 = 4
    let stretch_depth = max_depth + 1

    let t0 = time.now_ns()
    var total: i64 = check_tree(make_tree(stretch_depth))
    let long_lived = make_tree(max_depth)

    var depth: i64 = min_depth
    while depth <= max_depth {
        let iters: i64 = 1 << (max_depth - depth + min_depth)
        var chk: i64 = 0
        for _ in 0..iters {
            chk += check_tree(make_tree(depth))
        }
        total += chk
        depth += 2
    }
    total += check_tree(long_lived)
    let elapsed = time.now_ns() - t0

    println("RESULT binarytrees checksum=" + str.from_i64(total) + " ops=" + str.from_i64(total) + " elapsed_ns=" + str.from_i64(elapsed))
    println("CHECKSUM " + str.from_i64(total))
    0
}
