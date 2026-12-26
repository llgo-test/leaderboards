use std::env;
use std::hint::black_box;
use std::time::Instant;

const STEP_MUL: u64 = 6364136223846793005;

#[inline(never)]
fn step_direct(acc: u64, x: u64) -> u64 {
    acc.wrapping_mul(STEP_MUL).wrapping_add(x).wrapping_add(1)
}

#[inline(never)]
fn run_nonescape_closure(n: usize, f: &dyn Fn(u64, u64) -> u64) -> u64 {
    let mut acc: u64 = 1;
    for i in 0..n {
        acc = f(acc, i as u64);
    }
    acc
}

#[inline(never)]
fn make_escaped_closure(b1: u64, b2: u64) -> Box<dyn Fn(u64, u64) -> u64> {
    Box::new(move |acc: u64, x: u64| {
        acc.wrapping_mul(STEP_MUL)
            .wrapping_add(x)
            .wrapping_add(b1)
            .wrapping_add(b2)
    })
}

trait Stepper {
    fn step(&self, acc: u64, x: u64) -> u64;
}

struct MonoImpl {
    k: u64,
}

impl Stepper for MonoImpl {
    #[inline(never)]
    fn step(&self, acc: u64, x: u64) -> u64 {
        acc.wrapping_mul(STEP_MUL)
            .wrapping_add(x)
            .wrapping_add(self.k)
    }
}

macro_rules! define_mega {
    ($name:ident, $bias:expr) => {
        struct $name {
            k: u64,
        }
        impl Stepper for $name {
            #[inline(never)]
            fn step(&self, acc: u64, x: u64) -> u64 {
                acc.wrapping_mul(STEP_MUL)
                    .wrapping_add(x)
                    .wrapping_add(self.k)
                    .wrapping_add($bias)
            }
        }
    };
}

define_mega!(Mega0, 0);
define_mega!(Mega1, 1);
define_mega!(Mega2, 2);
define_mega!(Mega3, 3);
define_mega!(Mega4, 4);
define_mega!(Mega5, 5);
define_mega!(Mega6, 6);
define_mega!(Mega7, 7);

#[inline(never)]
fn run_mono_iface(n: usize, s: &dyn Stepper) -> u64 {
    let mut acc: u64 = 1;
    for i in 0..n {
        acc = s.step(acc, i as u64);
    }
    acc
}

#[inline(never)]
fn run_mega_iface(n: usize, table: &[&dyn Stepper]) -> u64 {
    let mut acc: u64 = 1;
    let mask = table.len() - 1;
    for i in 0..n {
        acc = table[i & mask].step(acc, i as u64);
    }
    acc
}

fn main() {
    let mut n: usize = 20_000_000;
    if env::var("BENCH_QUICK").as_deref() == Ok("1") {
        n = 2_000_000;
    }

    let t0 = Instant::now();
    let mut c_direct: u64 = 1;
    for i in 0..n {
        c_direct = step_direct(c_direct, i as u64);
    }
    let d_direct = t0.elapsed().as_nanos();
    println!(
        "RESULT direct checksum={:016x} ops={} elapsed_ns={}",
        c_direct, n, d_direct
    );

    let fptr: fn(u64, u64) -> u64 = black_box(step_direct as fn(u64, u64) -> u64);
    let t0 = Instant::now();
    let mut c_func_ptr: u64 = 1;
    for i in 0..n {
        c_func_ptr = fptr(c_func_ptr, i as u64);
    }
    let d_func_ptr = t0.elapsed().as_nanos();
    println!(
        "RESULT func_ptr checksum={:016x} ops={} elapsed_ns={}",
        c_func_ptr, n, d_func_ptr
    );

    let b1 = black_box(3u64);
    let b2 = black_box(4u64);
    let nonesc = |acc: u64, x: u64| {
        acc.wrapping_mul(STEP_MUL)
            .wrapping_add(x)
            .wrapping_add(b1)
            .wrapping_add(b2)
    };
    let t0 = Instant::now();
    let c_nonesc = run_nonescape_closure(n, black_box(&nonesc as &dyn Fn(u64, u64) -> u64));
    let d_nonesc = t0.elapsed().as_nanos();
    println!(
        "RESULT closure_nonescape checksum={:016x} ops={} elapsed_ns={}",
        c_nonesc, n, d_nonesc
    );

    let escaped_closures: Vec<Box<dyn Fn(u64, u64) -> u64>> =
        vec![make_escaped_closure(black_box(5), black_box(6))];
    let efn = &escaped_closures[0];
    let t0 = Instant::now();
    let mut c_esc: u64 = 1;
    for i in 0..n {
        c_esc = efn(c_esc, i as u64);
    }
    let d_esc = t0.elapsed().as_nanos();
    println!(
        "RESULT closure_escape checksum={:016x} ops={} elapsed_ns={}",
        c_esc, n, d_esc
    );

    let mono = MonoImpl { k: 3 };
    let t0 = Instant::now();
    let c_mono = run_mono_iface(n, black_box(&mono as &dyn Stepper));
    let d_mono = t0.elapsed().as_nanos();
    println!(
        "RESULT iface_mono checksum={:016x} ops={} elapsed_ns={}",
        c_mono, n, d_mono
    );

    let m0 = Mega0 { k: 1 };
    let m1 = Mega1 { k: 1 };
    let m2 = Mega2 { k: 1 };
    let m3 = Mega3 { k: 1 };
    let m4 = Mega4 { k: 1 };
    let m5 = Mega5 { k: 1 };
    let m6 = Mega6 { k: 1 };
    let m7 = Mega7 { k: 1 };
    let impls: [&dyn Stepper; 8] = [&m0, &m1, &m2, &m3, &m4, &m5, &m6, &m7];
    let mut table: Vec<&dyn Stepper> = Vec::with_capacity(4096);
    let mut rng: u64 = 0x123456789abcdef0;
    for _ in 0..4096 {
        rng = rng.wrapping_mul(STEP_MUL).wrapping_add(1442695040888963407);
        table.push(impls[((rng >> 61) & 7) as usize]);
    }
    let t0 = Instant::now();
    let c_mega = run_mega_iface(n, black_box(&table));
    let d_mega = t0.elapsed().as_nanos();
    println!(
        "RESULT iface_mega checksum={:016x} ops={} elapsed_ns={}",
        c_mega, n, d_mega
    );

    let combined = c_direct ^ c_func_ptr ^ c_nonesc ^ c_esc ^ c_mono ^ c_mega;
    println!("CHECKSUM {:016x}", combined);
}
