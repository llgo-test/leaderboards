// arena/compute/spectralnorm/grace/main.grace
use std.math
use std.str
use std.sys
use std.time

fn fmt_fixed9(v: f64) -> str {
    var neg: i64 = 0
    var a = v
    if a < 0.0 {
        neg = 1
        a = -a
    }
    let scaled = math.round(a * 1.0e9) as i64
    let whole = scaled / 1_000_000_000
    let frac = scaled % 1_000_000_000
    var fstr = str.from_i64(frac)
    while str.len(fstr) < 9 {
        fstr = "0" + fstr
    }
    if neg == 1 {
        "-" + str.from_i64(whole) + "." + fstr
    } else {
        str.from_i64(whole) + "." + fstr
    }
}

fn eval_a(i: i64, j: i64) -> f64 {
    let ij = i + j
    1.0 / (((ij * (ij + 1)) / 2 + i + 1) as f64)
}

fn times(mut dst: Vec[f64], src: Vec[f64], n: i64) {
    for i in 0..n {
        var s: f64 = 0.0
        for j in 0..n {
            s += eval_a(i, j) * src[j]
        }
        dst[i] = s
    }
}

fn times_trans(mut dst: Vec[f64], src: Vec[f64], n: i64) {
    for i in 0..n {
        var s: f64 = 0.0
        for j in 0..n {
            s += eval_a(j, i) * src[j]
        }
        dst[i] = s
    }
}

pub fn main() -> i64 {
    var n: i64 = 1500
    if str.eq(sys.env("BENCH_QUICK"), "1") {
        n = 400
    }
    if sys.argc() > 1 {
        let parsed = str.parse_i64_or(sys.arg(1), 0)
        if parsed > 0 { n = parsed }
    }
    var u = Vec[f64].zeroed(n)
    var v = Vec[f64].zeroed(n)
    var tmp = Vec[f64].zeroed(n)
    for i in 0..n {
        u[i] = 1.0
    }

    let t0 = time.now_ns()
    for _ in 0..10 {
        times(mut tmp, u, n)
        times_trans(mut v, tmp, n)
        times(mut tmp, v, n)
        times_trans(mut u, tmp, n)
    }
    var vbv: f64 = 0.0
    var vv: f64 = 0.0
    for i in 0..n {
        vbv += u[i] * v[i]
        vv += v[i] * v[i]
    }
    let res = math.sqrt(vbv / vv)
    let elapsed = time.now_ns() - t0

    let chk = fmt_fixed9(res)
    println("RESULT spectralnorm checksum=" + chk + " ops=" + str.from_i64(n * n * 40) + " elapsed_ns=" + str.from_i64(elapsed))
    println("CHECKSUM " + chk)
    0
}
