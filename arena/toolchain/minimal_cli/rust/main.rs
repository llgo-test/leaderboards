use std::env;
use std::time::Instant;

fn compute_fnv(n: u64) -> u64 {
    let mut h: u64 = 0xcbf29ce484222325;
    const PRIME: u64 = 0x100000001b3;
    for i in 0..n {
        let x = i
            .wrapping_mul(0x9e3779b97f4a7c15)
            .wrapping_add(0xbf58476d1ce4e5b9);
        h = (h ^ (x & 0xff)).wrapping_mul(PRIME);
        h = (h ^ ((x >> 8) & 0xff)).wrapping_mul(PRIME);
        h = (h ^ ((x >> 16) & 0xff)).wrapping_mul(PRIME);
        h = (h ^ ((x >> 24) & 0xff)).wrapping_mul(PRIME);
    }
    h
}

fn main() {
    let mut n: u64 = 10_000;
    if env::var("BENCH_QUICK").ok().as_deref() == Some("1") {
        n = 1_000;
    }
    if let Some(arg) = env::args().nth(1) {
        if let Ok(v) = arg.parse::<u64>() {
            if v > 0 {
                n = v;
            }
        }
    }

    let t0 = Instant::now();
    let chk = compute_fnv(n);
    let elapsed_ns = t0.elapsed().as_nanos();

    println!(
        "RESULT cold_start checksum={:016x} ops={} elapsed_ns={}",
        chk, n, elapsed_ns
    );
    println!("CHECKSUM {:016x}", chk);
}
