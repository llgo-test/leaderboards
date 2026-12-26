use std::env;
use std::hint::black_box;
use std::time::Instant;

#[inline(never)]
#[no_mangle]
pub fn dot_autovec_f64(a: &[f64], b: &[f64]) -> f64 {
    let n = a.len().min(b.len());
    let a = &a[..n];
    let b = &b[..n];
    let (mut s0, mut s1, mut s2, mut s3) = (0.0_f64, 0.0_f64, 0.0_f64, 0.0_f64);
    let mut ca = a.chunks_exact(4);
    let mut cb = b.chunks_exact(4);
    for (xa, xb) in ca.by_ref().zip(cb.by_ref()) {
        s0 += xa[0] * xb[0];
        s1 += xa[1] * xb[1];
        s2 += xa[2] * xb[2];
        s3 += xa[3] * xb[3];
    }
    for (&xa, &xb) in ca.remainder().iter().zip(cb.remainder().iter()) {
        s0 += xa * xb;
    }
    (s0 + s1) + (s2 + s3)
}

#[inline(never)]
#[no_mangle]
pub fn dot_autovec_f32(a: &[f32], b: &[f32]) -> f32 {
    let n = a.len().min(b.len());
    let a = &a[..n];
    let b = &b[..n];
    let (mut s0, mut s1, mut s2, mut s3) = (0.0_f32, 0.0_f32, 0.0_f32, 0.0_f32);
    let mut ca = a.chunks_exact(4);
    let mut cb = b.chunks_exact(4);
    for (xa, xb) in ca.by_ref().zip(cb.by_ref()) {
        s0 += xa[0] * xb[0];
        s1 += xa[1] * xb[1];
        s2 += xa[2] * xb[2];
        s3 += xa[3] * xb[3];
    }
    for (&xa, &xb) in ca.remainder().iter().zip(cb.remainder().iter()) {
        s0 += xa * xb;
    }
    (s0 + s1) + (s2 + s3)
}

#[inline(never)]
#[no_mangle]
pub fn saxpy_autovec_f32(alpha: f32, x: &[f32], y: &mut [f32]) {
    let n = x.len().min(y.len());
    for (yi, &xi) in y[..n].iter_mut().zip(x[..n].iter()) {
        *yi = alpha * xi + *yi;
    }
}

#[inline(never)]
#[no_mangle]
pub fn sum_autovec_i32(a: &[i32]) -> i32 {
    let mut sum: i32 = 0;
    for &v in a {
        sum = sum.wrapping_add(v);
    }
    sum
}

#[inline(never)]
#[no_mangle]
pub fn ascii_upper_autovec(dst: &mut [u8], src: &[u8]) -> usize {
    let n = dst.len().min(src.len());
    let mut changed: usize = 0;
    for (d, &c) in dst[..n].iter_mut().zip(src[..n].iter()) {
        if c >= b'a' && c <= b'z' {
            *d = c - 32;
            changed += 1;
        } else {
            *d = c;
        }
    }
    changed
}

fn main() {
    const VEC_N: usize = 16384;
    const I32_N: usize = 65536;
    const BYTE_N: usize = 65536;
    const PAD: usize = 16;
    let mut iters: usize = 4000;
    if env::var("BENCH_QUICK").as_deref() == Ok("1") {
        iters = 600;
    }

    let mut af64 = vec![0.0_f64; VEC_N + PAD];
    let mut bf64 = vec![0.0_f64; VEC_N + PAD];
    let mut af32 = vec![0.0_f32; VEC_N + PAD];
    let mut bf32 = vec![0.0_f32; VEC_N + PAD];
    let mut xf32 = vec![0.0_f32; VEC_N];
    let mut yf32 = vec![0.0_f32; VEC_N];
    for i in 0..(VEC_N + PAD) {
        af64[i] = 0.5 + (i & 7) as f64 * 0.25;
        bf64[i] = 1.0 + ((i * 3) & 7) as f64 * 0.125;
        af32[i] = 0.5 + (i & 3) as f32 * 0.25;
        bf32[i] = 0.5 + ((i * 3) & 3) as f32 * 0.25;
    }
    for i in 0..VEC_N {
        xf32[i] = 0.25 + (i & 3) as f32 * 0.25;
        yf32[i] = (i & 7) as f32;
    }
    let mut ints = vec![0_i32; I32_N + PAD];
    for i in 0..(I32_N + PAD) {
        ints[i] = ((i * 13) & 127) as i32 - 64;
    }
    let mut src_b = vec![0_u8; BYTE_N + PAD];
    let mut dst_b = vec![0_u8; BYTE_N];
    for i in 0..(BYTE_N + PAD) {
        src_b[i] = b'A' + (i % 58) as u8;
    }

    let t0 = Instant::now();
    let mut sum64 = 0.0_f64;
    for k in 0..iters {
        let off = k & 7;
        sum64 += dot_autovec_f64(&af64[off..off + VEC_N], &bf64[off..off + VEC_N]);
    }
    let d_dot64 = t0.elapsed().as_nanos();
    let c_dot64 = black_box(sum64).to_bits();
    println!(
        "RESULT dot_f64 checksum={:016x} ops={} elapsed_ns={}",
        c_dot64,
        iters * VEC_N,
        d_dot64
    );

    let t0 = Instant::now();
    let mut sum32: u64 = 0;
    for k in 0..iters {
        let off = k & 7;
        sum32 = sum32.wrapping_add(
            dot_autovec_f32(&af32[off..off + VEC_N], &bf32[off..off + VEC_N]).to_bits() as u64,
        );
    }
    let d_dot32 = t0.elapsed().as_nanos();
    let c_dot32 = black_box(sum32);
    println!(
        "RESULT dot_f32 checksum={:016x} ops={} elapsed_ns={}",
        c_dot32,
        iters * VEC_N,
        d_dot32
    );

    let t0 = Instant::now();
    for _ in 0..(iters / 4) {
        saxpy_autovec_f32(0.5_f32, &xf32, &mut yf32);
    }
    let d_saxpy = t0.elapsed().as_nanos();
    let c_saxpy =
        (black_box(yf32[0]).to_bits() as u64) ^ ((black_box(yf32[VEC_N - 1]).to_bits() as u64) << 32);
    println!(
        "RESULT saxpy_f32 checksum={:016x} ops={} elapsed_ns={}",
        c_saxpy,
        (iters / 4) * VEC_N,
        d_saxpy
    );

    let t0 = Instant::now();
    let mut sum_i: i32 = 0;
    for k in 0..iters {
        let off = k & 7;
        sum_i = sum_i.wrapping_add(sum_autovec_i32(&ints[off..off + I32_N]));
    }
    let d_sumi = t0.elapsed().as_nanos();
    let c_sumi = (black_box(sum_i) as u32) as u64;
    println!(
        "RESULT sum_i32 checksum={:016x} ops={} elapsed_ns={}",
        c_sumi,
        iters * I32_N,
        d_sumi
    );

    let t0 = Instant::now();
    let mut total_changed: u64 = 0;
    for k in 0..(iters / 2) {
        let off = k & 7;
        total_changed += ascii_upper_autovec(&mut dst_b, &src_b[off..off + BYTE_N]) as u64;
    }
    let d_ascii = t0.elapsed().as_nanos();
    let c_ascii =
        black_box(total_changed) ^ (dst_b[0] as u64) ^ ((dst_b[BYTE_N - 1] as u64) << 8);
    println!(
        "RESULT ascii_upper checksum={:016x} ops={} elapsed_ns={}",
        c_ascii,
        (iters / 2) * BYTE_N,
        d_ascii
    );

    let combined = c_dot64 ^ c_dot32 ^ c_saxpy ^ c_sumi ^ c_ascii;
    println!("CHECKSUM {:016x}", combined);
}
