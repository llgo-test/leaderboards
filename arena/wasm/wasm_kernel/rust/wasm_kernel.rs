use std::env;
use std::time::Instant;

const DEFAULT_N: usize = 200_000;
const QUICK_N: usize = 40_000;
const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;

#[inline]
fn fnv_u32_le(mut h: u64, v: u32) -> u64 {
    h = (h ^ ((v & 0xff) as u64)).wrapping_mul(FNV_PRIME);
    h = (h ^ (((v >> 8) & 0xff) as u64)).wrapping_mul(FNV_PRIME);
    h = (h ^ (((v >> 16) & 0xff) as u64)).wrapping_mul(FNV_PRIME);
    h = (h ^ (((v >> 24) & 0xff) as u64)).wrapping_mul(FNV_PRIME);
    h
}

#[inline]
fn fnv_u64_le(h: u64, v: u64) -> u64 {
    let h = fnv_u32_le(h, v as u32);
    fnv_u32_le(h, (v >> 32) as u32)
}

#[inline]
fn mix64(mut z: u64) -> u64 {
    z = (z ^ (z >> 30)).wrapping_mul(0xbf58476d1ce4e5b9);
    z = (z ^ (z >> 27)).wrapping_mul(0x94d049bb133111eb);
    z ^ (z >> 31)
}

struct Record {
    _id: u64,
    tenant: u64,
    score: u64,
    flags: u64,
    payload: u64,
}

fn run_kernel(n: usize) -> (u64, u64, u64) {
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

    let mut prime_count: u64 = 0;
    let mut prime_hash: u64 = FNV_OFFSET;
    for i in 2..=n {
        if is_comp[i] == 0 {
            prime_count += 1;
            prime_hash = fnv_u32_le(prime_hash, i as u32);
        }
    }

    let mut state: u64 = 0x243f6a8885a308d3;
    let mut buckets = [0u64; 64];
    let mut matched: u64 = 0;
    let mut rec_hash: u64 = FNV_OFFSET;

    for i in 0..n {
        state = state.wrapping_add(0x9e3779b97f4a7c15);
        let r = mix64(state);
        let rec = Record {
            _id: i as u64,
            tenant: r & 63,
            score: (r >> 8) & 1023,
            flags: (r >> 20) & 15,
            payload: r ^ (i as u64).wrapping_mul(0x9e3779b97f4a7c15),
        };
        if (rec.flags & 3) != 0 && rec.score >= 256 && (rec.tenant % 5) != 0 {
            matched += 1;
            let ti = rec.tenant as usize;
            buckets[ti] = buckets[ti].wrapping_add(
                rec.score
                    .wrapping_mul(17)
                    .wrapping_add(rec.payload & 0xffff),
            );
            rec_hash = fnv_u32_le(rec_hash, rec.payload as u32);
        }
    }

    let mut final_h = prime_hash
        ^ rec_hash
        ^ prime_count.wrapping_mul(0x9e3779b97f4a7c15)
        ^ matched.wrapping_mul(0xbf58476d1ce4e5b9);
    for b in 0..64 {
        final_h = fnv_u64_le(final_h, buckets[b]);
    }
    (final_h, prime_count, matched)
}

fn main() {
    let mut n = DEFAULT_N;
    if env::var("BENCH_QUICK").ok().as_deref() == Some("1") {
        n = QUICK_N;
    }
    if let Some(arg) = env::args().nth(1) {
        if let Ok(v) = arg.parse::<usize>() {
            if v >= 2 {
                n = v;
            }
        }
    }

    let t0 = Instant::now();
    let (chk, primes, matched) = run_kernel(n);
    let elapsed_ns = t0.elapsed().as_nanos();

    println!(
        "RESULT wasm_kernel checksum={:016x} ops={} elapsed_ns={} primes={} matched={}",
        chk, n, elapsed_ns, primes, matched
    );
    println!("CHECKSUM {:016x}", chk);
}
