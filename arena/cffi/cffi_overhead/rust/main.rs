use std::env;
use std::ffi::c_void;
use std::hint::black_box;
use std::ptr;
use std::time::Instant;

#[repr(C)]
pub struct BenchHeader {
    seed: u64,
    mult: u64,
    bias: u64,
    flags: u64,
}

type BenchCallback = extern "C" fn(u64, u64, *mut c_void) -> u64;

static mut G_NOOP_COUNT: u64 = 0;

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_reset_noop() {
    unsafe {
        ptr::write_volatile(&raw mut G_NOOP_COUNT, 0);
    }
}

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_noop() {
    unsafe {
        let p = &raw mut G_NOOP_COUNT;
        let v = ptr::read_volatile(p);
        ptr::write_volatile(p, v.wrapping_add(1));
    }
}

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_noop_count() -> u64 {
    unsafe { ptr::read_volatile(&raw const G_NOOP_COUNT) }
}

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_scalars(a: i64, b: i64, c: i64, d: i64, x: f64, y: f64) -> u64 {
    let mut h = (a as u64).wrapping_mul(6364136223846793005);
    h ^= (b as u64).wrapping_mul(1442695040888963407);
    h = h.wrapping_add((c as u64) ^ ((d as u64) << 7));
    h = h.wrapping_add((x + y) as u64);
    h
}

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_struct_slice(
    hdr: *const BenchHeader,
    data: *const u64,
    n: usize,
) -> u64 {
    unsafe {
        let h = &*hdr;
        let mut acc = h.seed ^ h.flags;
        let m = h.mult;
        let bias = h.bias;
        for i in 0..n {
            acc = acc.wrapping_mul(m).wrapping_add(*data.add(i)).wrapping_add(bias);
        }
        acc
    }
}

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_leaf_step(acc: u64, v: u64) -> u64 {
    acc.wrapping_mul(6364136223846793005)
        .wrapping_add(v)
        .wrapping_add(17)
}

#[inline(never)]
#[no_mangle]
pub extern "C" fn bench_cffi_callback_reentry(
    n: i64,
    seed: u64,
    cb: BenchCallback,
    ctx: *mut c_void,
) -> u64 {
    let mut acc = seed;
    for i in 0..n {
        acc = cb(acc, i as u64, ctx);
    }
    acc
}

#[inline(never)]
extern "C" fn rust_reentry_cb(acc: u64, idx: u64, _ctx: *mut c_void) -> u64 {
    bench_cffi_leaf_step(acc ^ idx.wrapping_add(17), idx.wrapping_add(3))
}

fn main() {
    let mut n_noop: usize = 4_000_000;
    let mut n_scalars: usize = 4_000_000;
    let mut n_slice: usize = 200_000;
    let mut n_cb: i64 = 400_000;
    if env::var("BENCH_QUICK").as_deref() == Ok("1") {
        n_noop = 400_000;
        n_scalars = 400_000;
        n_slice = 25_000;
        n_cb = 40_000;
    }

    let fn_noop: extern "C" fn() = black_box(bench_cffi_noop);
    bench_cffi_reset_noop();
    let t0 = Instant::now();
    for _ in 0..n_noop {
        fn_noop();
    }
    let d_noop = t0.elapsed().as_nanos();
    let c_noop = bench_cffi_noop_count();
    println!(
        "RESULT cffi_noop checksum={:016x} ops={} elapsed_ns={}",
        c_noop, n_noop, d_noop
    );

    let fn_scalars: extern "C" fn(i64, i64, i64, i64, f64, f64) -> u64 =
        black_box(bench_cffi_scalars);
    let t0 = Instant::now();
    let mut c_scalars: u64 = 0;
    for i in 0..n_scalars {
        let v = i as i64;
        c_scalars ^= fn_scalars(
            v,
            v + 1,
            v * 3,
            v + 7,
            (i & 1023) as f64,
            ((i * 3) & 1023) as f64,
        );
    }
    let d_scalars = t0.elapsed().as_nanos();
    println!(
        "RESULT cffi_scalars checksum={:016x} ops={} elapsed_ns={}",
        c_scalars, n_scalars, d_scalars
    );

    let mut buf = [0u64; 64];
    for (i, slot) in buf.iter_mut().enumerate() {
        *slot = (i as u64) * 131 + 17;
    }
    let mut hdr = BenchHeader {
        seed: 0x9e3779b97f4a7c15,
        mult: 6364136223846793005,
        bias: 1442695040888963407,
        flags: 0x55aa,
    };
    let fn_slice: extern "C" fn(*const BenchHeader, *const u64, usize) -> u64 =
        black_box(bench_cffi_struct_slice);
    let t0 = Instant::now();
    let mut c_slice: u64 = 0;
    for i in 0..n_slice {
        hdr.seed = (i as u64) + 1;
        c_slice ^= fn_slice(&hdr, buf.as_ptr(), buf.len());
    }
    let d_slice = t0.elapsed().as_nanos();
    println!(
        "RESULT cffi_struct_slice checksum={:016x} ops={} elapsed_ns={}",
        c_slice, n_slice, d_slice
    );

    let fn_cb: extern "C" fn(i64, u64, BenchCallback, *mut c_void) -> u64 =
        black_box(bench_cffi_callback_reentry);
    let t0 = Instant::now();
    let c_cb = fn_cb(n_cb, 0x123456789abcdef0, rust_reentry_cb, ptr::null_mut());
    let d_cb = t0.elapsed().as_nanos();
    println!(
        "RESULT cffi_callback_reentry checksum={:016x} ops={} elapsed_ns={}",
        c_cb, n_cb, d_cb
    );

    let combined = c_noop ^ c_scalars ^ c_slice ^ c_cb;
    println!("CHECKSUM {:016x}", combined);
}
