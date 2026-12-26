use std::env;
use std::hint::black_box;
use std::time::Instant;

const FNV_OFFSET: u64 = 14695981039346656037;
const FNV_PRIME: u64 = 1099511628211;

#[inline(never)]
#[no_mangle]
pub fn gemm_f32(c: &mut [f32], a: &[f32], b: &[f32], m: usize, k: usize, n: usize) {
    for i in 0..m {
        let c_row = &mut c[i * n..(i + 1) * n];
        for v in c_row.iter_mut() {
            *v = 0.0_f32;
        }
        let a_row = &a[i * k..(i + 1) * k];
        for kk in 0..k {
            let aik = a_row[kk];
            let b_row = &b[kk * n..(kk + 1) * n];
            for (cj, &bj) in c_row.iter_mut().zip(b_row.iter()) {
                *cj += aik * bj;
            }
        }
    }
}

#[inline(never)]
#[no_mangle]
pub fn relu2_gate_f32(dst: &mut [f32], src: &[f32]) {
    let n = dst.len().min(src.len());
    for (d, &x) in dst[..n].iter_mut().zip(src[..n].iter()) {
        *d = if x > 0.0_f32 { x * x } else { 0.0_f32 };
    }
}

#[inline(never)]
#[no_mangle]
pub fn softmax_rows_f32(dst: &mut [f32], src: &[f32], rows: usize, cols: usize) {
    for r in 0..rows {
        let s_row = &src[r * cols..(r + 1) * cols];
        let d_row = &mut dst[r * cols..(r + 1) * cols];
        let mut max_v = s_row[0];
        for &v in &s_row[1..] {
            if v > max_v {
                max_v = v;
            }
        }
        let mut sum = 0.0_f32;
        for (d, &s) in d_row.iter_mut().zip(s_row.iter()) {
            let e = (s - max_v).exp();
            *d = e;
            sum += e;
        }
        let inv = 1.0_f32 / sum;
        for d in d_row.iter_mut() {
            *d *= inv;
        }
    }
}

fn row_expectation_q100(row: &[f32]) -> i64 {
    let mut dot = 0.0_f64;
    for (c, &v) in row.iter().enumerate() {
        dot += (v as f64) * ((c + 1) as f64);
    }
    (dot * 100.0_f64).round() as i64
}

fn main() {
    let (mut m, mut k, mut n, mut gemm_iters) = (256usize, 512usize, 64usize, 16usize);
    let (mut gate_n, mut gate_iters) = (65536usize, 1000usize);
    let (mut sm_rows, mut sm_cols, mut sm_iters) = (1024usize, 256usize, 20usize);

    let mut quick = env::var("BENCH_QUICK").as_deref() == Ok("1");
    if env::args().nth(1).as_deref() == Some("quick") {
        quick = true;
    }
    if quick {
        m = 128;
        k = 256;
        n = 32;
        gemm_iters = 8;
        gate_n = 16384;
        gate_iters = 250;
        sm_rows = 256;
        sm_cols = 128;
        sm_iters = 10;
    }

    let mut a = vec![0.0_f32; (m + 8) * k];
    let mut b = vec![0.0_f32; k * n];
    let mut c = vec![0.0_f32; m * n];
    for r in 0..(m + 8) {
        for kk in 0..k {
            a[r * k + kk] = ((((r * 7 + kk * 13) & 15) as i32) - 8) as f32 * 0.125_f32;
        }
    }
    for kk in 0..k {
        for j in 0..n {
            b[kk * n + j] = ((((kk * 11 + j * 5) & 15) as i32) - 8) as f32 * 0.125_f32;
        }
    }

    let t0 = Instant::now();
    let mut iter_hash = FNV_OFFSET;
    for it in 0..gemm_iters {
        let off = it & 7;
        gemm_f32(&mut c, &a[off * k..(off + m) * k], &b, m, k, n);
        let q = (c[(it * 97) % (m * n)] * 64.0_f32) as i64;
        iter_hash = (iter_hash ^ (q as u64)).wrapping_mul(FNV_PRIME);
    }
    let d_gemm = t0.elapsed().as_nanos();
    let mut c_gemm = FNV_OFFSET;
    for &v in black_box(&c) {
        let q = (v * 64.0_f32) as i64;
        c_gemm = (c_gemm ^ (q as u64)).wrapping_mul(FNV_PRIME);
    }
    c_gemm ^= iter_hash;
    let gemm_ops = 2u64 * (m as u64) * (k as u64) * (n as u64) * (gemm_iters as u64);
    println!(
        "RESULT gemm_f32 checksum={:016x} ops={} elapsed_ns={}",
        c_gemm, gemm_ops, d_gemm
    );

    let mut gx = vec![0.0_f32; gate_n + 16];
    let mut gy = vec![0.0_f32; gate_n];
    for i in 0..(gate_n + 16) {
        gx[i] = ((((i * 19 + 5) & 31) as i32) - 16) as f32 * 0.25_f32;
    }
    let t0 = Instant::now();
    let mut iter_hash = FNV_OFFSET;
    for it in 0..gate_iters {
        let off = it & 7;
        relu2_gate_f32(&mut gy, &gx[off..off + gate_n]);
        let q = (gy[(it * 131) % gate_n] * 16.0_f32) as i64;
        iter_hash = (iter_hash ^ (q as u64)).wrapping_mul(FNV_PRIME);
    }
    let d_relu = t0.elapsed().as_nanos();
    let mut c_relu = FNV_OFFSET;
    for &v in black_box(&gy) {
        let q = (v * 16.0_f32) as i64;
        c_relu = (c_relu ^ (q as u64)).wrapping_mul(FNV_PRIME);
    }
    c_relu ^= iter_hash;
    println!(
        "RESULT relu2_gate checksum={:016x} ops={} elapsed_ns={}",
        c_relu,
        (gate_iters as u64) * (gate_n as u64),
        d_relu
    );

    let mut sx = vec![0.0_f32; (sm_rows + 8) * sm_cols];
    let mut sy = vec![0.0_f32; sm_rows * sm_cols];
    for r in 0..(sm_rows + 8) {
        for col in 0..sm_cols {
            sx[r * sm_cols + col] =
                ((((r * 17 + col * 13 + 3) & 31) as i32) - 16) as f32 * 0.25_f32;
        }
    }
    let t0 = Instant::now();
    let mut iter_hash = FNV_OFFSET;
    for it in 0..sm_iters {
        let off = it & 7;
        softmax_rows_f32(
            &mut sy,
            &sx[off * sm_cols..(off + sm_rows) * sm_cols],
            sm_rows,
            sm_cols,
        );
        let r = (it * 7) % sm_rows;
        let q = row_expectation_q100(&sy[r * sm_cols..(r + 1) * sm_cols]);
        iter_hash = (iter_hash ^ (q as u64)).wrapping_mul(FNV_PRIME);
    }
    let d_soft = t0.elapsed().as_nanos();
    let mut c_soft = FNV_OFFSET;
    for r in 0..sm_rows {
        let q = row_expectation_q100(&black_box(&sy)[r * sm_cols..(r + 1) * sm_cols]);
        c_soft = (c_soft ^ (q as u64)).wrapping_mul(FNV_PRIME);
    }
    c_soft ^= iter_hash;
    println!(
        "RESULT softmax_rows checksum={:016x} ops={} elapsed_ns={}",
        c_soft,
        (sm_iters as u64) * (sm_rows as u64) * (sm_cols as u64),
        d_soft
    );

    let combined = c_gemm ^ c_relu ^ c_soft;
    println!("CHECKSUM {:016x}", combined);
}
