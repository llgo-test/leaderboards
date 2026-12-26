use std::env;
use std::hint::black_box;
use std::time::Instant;

struct Node {
    left: Option<Box<Node>>,
    right: Option<Box<Node>>,
}

fn make_tree(depth: i32) -> Box<Node> {
    if depth <= 0 {
        Box::new(Node {
            left: None,
            right: None,
        })
    } else {
        Box::new(Node {
            left: Some(make_tree(depth - 1)),
            right: Some(make_tree(depth - 1)),
        })
    }
}

fn check_tree(n: &Node) -> i64 {
    match (&n.left, &n.right) {
        (Some(l), Some(r)) => 1 + check_tree(l) + check_tree(r),
        _ => 1,
    }
}

fn main() {
    let mut max_depth: i32 = 16;
    if env::var("BENCH_QUICK").as_deref() == Ok("1") {
        max_depth = 13;
    }
    if let Some(arg) = env::args().nth(1) {
        if let Ok(v) = arg.parse::<i32>() {
            if v >= 6 {
                max_depth = v;
            }
        }
    }
    const MIN_DEPTH: i32 = 4;
    let stretch_depth = max_depth + 1;

    let t0 = Instant::now();
    let mut total: i64 = 0;

    {
        let stretch = make_tree(stretch_depth);
        total += check_tree(&stretch);
    }

    let long_lived = make_tree(max_depth);

    let mut depth = MIN_DEPTH;
    while depth <= max_depth {
        let iterations = 1_usize << ((max_depth - depth + MIN_DEPTH) as u32);
        let mut check: i64 = 0;
        for _ in 0..iterations {
            let t = make_tree(depth);
            check += check_tree(&t);
        }
        total += check;
        depth += 2;
    }

    total += check_tree(&long_lived);
    let total = black_box(total);
    let elapsed = t0.elapsed().as_nanos();

    println!(
        "RESULT binarytrees checksum={} ops={} elapsed_ns={}",
        total, total, elapsed
    );
    println!("CHECKSUM {}", total);
}
