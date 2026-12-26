use std::collections::HashMap;
use std::env;
use std::hint::black_box;
use std::time::Instant;

const FNV_OFFSET: u64 = 14695981039346656037;
const FNV_PRIME: u64 = 1099511628211;
const LCG_MUL: u64 = 6364136223846793005;
const LCG_INC: u64 = 1442695040888963407;

#[inline(always)]
fn mix_key(i: u64) -> u64 {
    let x = i.wrapping_add(1).wrapping_mul(0x9e3779b97f4a7c15);
    x ^ (x >> 32)
}

#[inline(never)]
fn run_sieve(n: usize) -> u64 {
    let mut is_comp = vec![0u8; n + 1];
    is_comp[0] = 1;
    is_comp[1] = 1;
    let mut p = 2usize;
    while p * p <= n {
        if is_comp[p] == 0 {
            let mut m = p * p;
            while m <= n {
                is_comp[m] = 1;
                m += p;
            }
        }
        p += 1;
    }
    let mut count: u64 = 0;
    let mut h = FNV_OFFSET;
    for (i, &c) in is_comp.iter().enumerate().skip(2) {
        if c == 0 {
            count += 1;
            h = (h ^ (i as u64)).wrapping_mul(FNV_PRIME);
        }
    }
    h ^ (count << 32)
}

#[inline(never)]
fn run_sort_i64(arr: &mut [i64]) {
    arr.sort_unstable();
}

#[inline(never)]
fn run_hashmap_lookup(num_keys: usize, num_lookups: usize) -> u64 {
    let mut m: HashMap<u64, u64> = HashMap::with_capacity(num_keys);
    for i in 0..num_keys {
        let k = mix_key(i as u64);
        m.insert(k, k ^ 0x517cc1b727220a95);
    }

    let mut rng: u64 = 0x123456789abcdef0;
    let mut acc = FNV_OFFSET;
    let mut hits: u64 = 0;
    let span = (num_keys as u64) * 2;
    for _ in 0..num_lookups {
        rng = rng.wrapping_mul(LCG_MUL).wrapping_add(LCG_INC);
        let q_idx = rng % span;
        let qk = mix_key(q_idx);
        if let Some(&val) = m.get(&qk) {
            acc = (acc ^ val).wrapping_mul(FNV_PRIME).wrapping_add(1);
            hits += 1;
        } else {
            acc = (acc ^ qk).wrapping_mul(FNV_PRIME);
        }
    }
    acc ^ (hits << 32)
}

fn main() {
    let mut sieve_n: usize = 4_000_000;
    let mut sort_n: usize = 500_000;
    let mut map_keys: usize = 100_000;
    let mut map_lookups: usize = 1_000_000;
    let mut quick = env::var("BENCH_QUICK").as_deref() == Ok("1");
    if env::args().nth(1).as_deref() == Some("quick") {
        quick = true;
    }
    if quick {
        sieve_n = 500_000;
        sort_n = 100_000;
        map_keys = 20_000;
        map_lookups = 200_000;
    }

    let t0 = Instant::now();
    let c_sieve = black_box(run_sieve(sieve_n));
    let d_sieve = t0.elapsed().as_nanos();
    println!(
        "RESULT sieve checksum={:016x} ops={} elapsed_ns={}",
        c_sieve, sieve_n, d_sieve
    );

    let mut arr = vec![0i64; sort_n];
    let mut rng: u64 = 0x9e3779b97f4a7c15;
    for v in &mut arr {
        rng = rng.wrapping_mul(LCG_MUL).wrapping_add(LCG_INC);
        *v = (rng ^ (rng >> 33)) as i64;
    }
    let t0 = Instant::now();
    run_sort_i64(&mut arr);
    let d_sort = t0.elapsed().as_nanos();
    let mut c_sort = FNV_OFFSET;
    for &v in black_box(&arr) {
        c_sort = (c_sort ^ (v as u64)).wrapping_mul(FNV_PRIME);
    }
    println!(
        "RESULT sort_i64 checksum={:016x} ops={} elapsed_ns={}",
        c_sort, sort_n, d_sort
    );

    let t0 = Instant::now();
    let c_map = black_box(run_hashmap_lookup(map_keys, map_lookups));
    let d_map = t0.elapsed().as_nanos();
    println!(
        "RESULT hashmap_lookup checksum={:016x} ops={} elapsed_ns={}",
        c_map,
        map_keys + map_lookups,
        d_map
    );

    let combined = c_sieve ^ c_sort ^ c_map;
    println!("CHECKSUM {:016x}", combined);
}
