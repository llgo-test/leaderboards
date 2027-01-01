// arena/compute/sieve_sort_map/grace/main.grace
use std.collections.{HashMap}
use std.sort
use std.str
use std.sys
use std.time

fn lshr64(x: i64, k: i64) -> i64 {
    if k <= 0 { return x }
    ((x >> 1) & 9223372036854775807) >> (k - 1)
}

fn u64_mod(x: i64, m: i64) -> i64 {
    if x >= 0 {
        x % m
    } else {
        let max_i64: i64 = 9223372036854775807
        (((x & max_i64) % m) + (max_i64 % m) + 1) % m
    }
}

fn fmt_hex16(v: i64) -> str {
    let hex = "0123456789abcdef"
    var out: str = ""
    var sh: i64 = 60
    while sh >= 0 {
        let nib = (if sh == 0 { v } else { lshr64(v, sh) }) & 15
        out = out + str.slice(hex, nib, nib + 1)
        sh -= 4
    }
    out
}

fn mix_key(i: i64) -> i64 {
    let x = (i + 1) * (-7046029254386353131)
    x ^ lshr64(x, 32)
}

fn run_sieve(n: i64) -> i64 {
    let fnv_offset: i64 = -3750763034362895579
    let fnv_prime: i64 = 1099511628211
    var is_comp = Bytes.zeroed(n + 1)
    is_comp[0] = 1
    is_comp[1] = 1
    var p: i64 = 2
    while p * p <= n {
        if is_comp[p] == 0 {
            var m: i64 = p * p
            while m <= n {
                is_comp[m] = 1
                m += p
            }
        }
        p += 1
    }
    var count: i64 = 0
    var h: i64 = fnv_offset
    var i: i64 = 2
    while i <= n {
        if is_comp[i] == 0 {
            count += 1
            h = (h ^ i) * fnv_prime
        }
        i += 1
    }
    h ^ (count << 32)
}

fn run_hashmap_lookup(num_keys: i64, num_lookups: i64) -> i64 {
    let fnv_offset: i64 = -3750763034362895579
    let fnv_prime: i64 = 1099511628211
    let lcg_mul: i64 = 6364136223846793005
    let lcg_inc: i64 = 1442695040888963407
    let val_xor: i64 = 5871781006564002453
    let sentinel: i64 = -8198552921648689608

    var m = HashMap.with_capacity(num_keys)
    for i in 0..num_keys {
        let k = mix_key(i)
        m.insert(k, k ^ val_xor)
    }
    var rng: i64 = 1311768467463790320
    var acc: i64 = fnv_offset
    var hits: i64 = 0
    let span: i64 = num_keys * 2
    for _ in 0..num_lookups {
        rng = rng * lcg_mul + lcg_inc
        let q_idx = u64_mod(rng, span)
        let qk = mix_key(q_idx)
        let val = m.get_or(qk, sentinel)
        if val != sentinel {
            acc = (acc ^ val) * fnv_prime + 1
            hits += 1
        } else {
            acc = (acc ^ qk) * fnv_prime
        }
    }
    acc ^ (hits << 32)
}

pub fn main() -> i64 {
    let fnv_offset: i64 = -3750763034362895579
    let fnv_prime: i64 = 1099511628211
    let lcg_mul: i64 = 6364136223846793005
    let lcg_inc: i64 = 1442695040888963407

    var sieve_n: i64 = 4_000_000
    var sort_n: i64 = 500_000
    var map_keys: i64 = 100_000
    var map_lookups: i64 = 1_000_000
    var quick: i64 = 0
    if str.eq(sys.env("BENCH_QUICK"), "1") { quick = 1 }
    if sys.argc() > 1 && str.eq(sys.arg(1), "quick") { quick = 1 }
    if quick == 1 {
        sieve_n = 500_000
        sort_n = 100_000
        map_keys = 20_000
        map_lookups = 200_000
    }

    let t0 = time.now_ns()
    let c_sieve = run_sieve(sieve_n)
    println("RESULT sieve checksum=" + fmt_hex16(c_sieve) + " ops=" + str.from_i64(sieve_n) + " elapsed_ns=" + str.from_i64(time.now_ns() - t0))

    var arr = Vec[i64].with_capacity(sort_n)
    var rng: i64 = -7046029254386353131
    for _ in 0..sort_n {
        rng = rng * lcg_mul + lcg_inc
        arr.push(rng ^ lshr64(rng, 33))
    }
    let t1 = time.now_ns()
    sort.asc(mut arr)
    let d_sort = time.now_ns() - t1
    var c_sort: i64 = fnv_offset
    for i in 0..sort_n {
        c_sort = (c_sort ^ arr[i]) * fnv_prime
    }
    println("RESULT sort_i64 checksum=" + fmt_hex16(c_sort) + " ops=" + str.from_i64(sort_n) + " elapsed_ns=" + str.from_i64(d_sort))

    let t2 = time.now_ns()
    let c_map = run_hashmap_lookup(map_keys, map_lookups)
    println("RESULT hashmap_lookup checksum=" + fmt_hex16(c_map) + " ops=" + str.from_i64(map_keys + map_lookups) + " elapsed_ns=" + str.from_i64(time.now_ns() - t2))

    let combined = c_sieve ^ c_sort ^ c_map
    println("CHECKSUM " + fmt_hex16(combined))
    0
}
