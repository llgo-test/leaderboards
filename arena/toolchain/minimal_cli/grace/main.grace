// arena/toolchain/minimal_cli/grace/main.grace
use std.str
use std.sys
use std.time

fn lshr64(x: i64, k: i64) -> i64 {
    if k <= 0 { return x }
    ((x >> 1) & 9223372036854775807) >> (k - 1)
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

fn compute_fnv(n: i64) -> i64 {
    var h: i64 = -3750763034362895579
    let prime: i64 = 1099511628211
    let mul: i64 = -7046029254386353131
    let add: i64 = -4658895280553007687
    var i: i64 = 0
    while i < n {
        let x = i * mul + add
        h = (h ^ (x & 255)) * prime
        h = (h ^ (lshr64(x, 8) & 255)) * prime
        h = (h ^ (lshr64(x, 16) & 255)) * prime
        h = (h ^ (lshr64(x, 24) & 255)) * prime
        i += 1
    }
    h
}

pub fn main() -> i64 {
    var n: i64 = 10000
    if sys.argc() > 1 {
        let parsed = str.parse_i64_or(sys.arg(1), 0)
        if parsed > 0 { n = parsed }
    }
    let t0 = time.now_ns()
    let chk = compute_fnv(n)
    let elapsed = time.now_ns() - t0
    let hs = fmt_hex16(chk)
    println("RESULT cold_start checksum=" + hs + " ops=" + str.from_i64(n) + " elapsed_ns=" + str.from_i64(elapsed))
    println("CHECKSUM " + hs)
    0
}
