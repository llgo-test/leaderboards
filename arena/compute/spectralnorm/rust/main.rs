use std::env;
use std::hint::black_box;
use std::time::Instant;

#[inline(always)]
fn eval_a(i: usize, j: usize) -> f64 {
    1.0 / (((i + j) * (i + j + 1)) / 2 + i + 1) as f64
}

#[inline(never)]
fn times(dst: &mut [f64], src: &[f64]) {
    let n = src.len();
    for i in 0..n {
        let mut sum = 0.0_f64;
        for j in 0..n {
            sum += eval_a(i, j) * src[j];
        }
        dst[i] = sum;
    }
}

#[inline(never)]
fn times_trans(dst: &mut [f64], src: &[f64]) {
    let n = src.len();
    for i in 0..n {
        let mut sum = 0.0_f64;
        for j in 0..n {
            sum += eval_a(j, i) * src[j];
        }
        dst[i] = sum;
    }
}

fn a_ta(dst: &mut [f64], tmp: &mut [f64], src: &[f64]) {
    times(tmp, src);
    times_trans(dst, tmp);
}

fn main() {
    let mut n: usize = 1500;
    if env::var("BENCH_QUICK").as_deref() == Ok("1") {
        n = 400;
    }
    if let Some(arg) = env::args().nth(1) {
        if let Ok(v) = arg.parse::<usize>() {
            if v > 0 {
                n = v;
            }
        }
    }

    let mut u = vec![1.0_f64; n];
    let mut v = vec![0.0_f64; n];
    let mut tmp = vec![0.0_f64; n];

    let t0 = Instant::now();
    for _ in 0..10 {
        a_ta(&mut v, &mut tmp, &u);
        a_ta(&mut u, &mut tmp, &v);
    }
    let mut v_bv = 0.0_f64;
    let mut vv = 0.0_f64;
    for i in 0..n {
        v_bv += u[i] * v[i];
        vv += v[i] * v[i];
    }
    let res = black_box((v_bv / vv).sqrt());
    let elapsed = t0.elapsed().as_nanos();

    let ops = (n as u64) * (n as u64) * 40;
    println!(
        "RESULT spectralnorm checksum={:.9} ops={} elapsed_ns={}",
        res, ops, elapsed
    );
    println!("CHECKSUM {:.9}", res);
}
