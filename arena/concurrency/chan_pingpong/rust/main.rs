use std::env;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{mpsc, Arc, Mutex};
use std::thread;
use std::time::Instant;

fn run_ping_pong(n: usize, buf: usize) -> u64 {
    let (tx1, rx1) = mpsc::sync_channel::<u64>(buf);
    let (tx2, rx2) = mpsc::sync_channel::<u64>(buf);
    let (done_tx, done_rx) = mpsc::sync_channel::<u64>(1);

    let worker = thread::spawn(move || {
        let mut acc: u64 = 0;
        for _ in 0..n {
            let v = rx1.recv().expect("rx1 recv");
            acc = acc.wrapping_add(v);
            tx2.send(v.wrapping_add(1)).expect("tx2 send");
        }
        done_tx.send(acc).expect("done send");
    });

    let mut sum: u64 = 0;
    for i in 0..n {
        tx1.send((i + 1) as u64).expect("tx1 send");
        sum = sum.wrapping_add(rx2.recv().expect("rx2 recv"));
    }
    let acc = done_rx.recv().expect("done recv");
    worker.join().expect("worker join");
    sum ^ acc
}

// Spawn and join n genuine OS threads in bounded concurrency waves to stay
// below per-process OS thread limits while still performing n real spawns/joins.
fn run_fanout(n: usize) -> u64 {
    const WAVE: usize = 64;
    let total = Arc::new(AtomicU64::new(0));
    let mut handles = Vec::with_capacity(WAVE);

    let mut base = 0;
    while base < n {
        let end = (base + WAVE).min(n);
        handles.clear();
        for i in base..end {
            let x = (i + 1) as u64;
            let t = Arc::clone(&total);
            handles.push(thread::spawn(move || {
                t.fetch_add(x.wrapping_mul(3).wrapping_add(1), Ordering::Relaxed);
            }));
        }
        for h in handles.drain(..) {
            h.join().expect("fanout join");
        }
        base = end;
    }
    total.load(Ordering::Relaxed)
}

fn run_contention(workers: usize, iters: usize) -> u64 {
    let mu_count = Arc::new(Mutex::new(0u64));
    let atom_count = Arc::new(AtomicU64::new(0));
    let mut handles = Vec::with_capacity(workers);

    for _ in 0..workers {
        let mc = Arc::clone(&mu_count);
        let ac = Arc::clone(&atom_count);
        handles.push(thread::spawn(move || {
            for _ in 0..iters {
                {
                    let mut g = mc.lock().expect("mutex lock");
                    *g = g.wrapping_add(1);
                }
                ac.fetch_add(1, Ordering::Relaxed);
            }
        }));
    }
    for h in handles {
        h.join().expect("contention join");
    }
    let m = *mu_count.lock().expect("final lock");
    let a = atom_count.load(Ordering::Relaxed);
    m.wrapping_mul(1_000_003).wrapping_add(a)
}

fn main() {
    let mut n_ping: usize = 200_000;
    let mut n_fanout: usize = 20_000;
    let mut n_cont_iters: usize = 80_000;
    if env::var("BENCH_QUICK").ok().as_deref() == Some("1") {
        n_ping = 30_000;
        n_fanout = 4_000;
        n_cont_iters = 15_000;
    }

    let t0 = Instant::now();
    let c_p1 = run_ping_pong(n_ping, 0);
    let d_p1 = t0.elapsed().as_nanos();
    println!(
        "RESULT chan_unbuf_p1 checksum={:016x} ops={} elapsed_ns={}",
        c_p1, n_ping, d_p1
    );

    let t0 = Instant::now();
    let c_pn = run_ping_pong(n_ping, 0);
    let d_pn = t0.elapsed().as_nanos();
    println!(
        "RESULT chan_unbuf_pn checksum={:016x} ops={} elapsed_ns={}",
        c_pn, n_ping, d_pn
    );

    let t0 = Instant::now();
    let c_buf = run_ping_pong(n_ping, 64);
    let d_buf = t0.elapsed().as_nanos();
    println!(
        "RESULT chan_buf64_pn checksum={:016x} ops={} elapsed_ns={}",
        c_buf, n_ping, d_buf
    );

    let t0 = Instant::now();
    let c_fan = run_fanout(n_fanout);
    let d_fan = t0.elapsed().as_nanos();
    println!(
        "RESULT goroutine_fanout checksum={:016x} ops={} elapsed_ns={}",
        c_fan, n_fanout, d_fan
    );

    const WORKERS: usize = 8;
    let t0 = Instant::now();
    let c_cont = run_contention(WORKERS, n_cont_iters);
    let d_cont = t0.elapsed().as_nanos();
    println!(
        "RESULT mutex_atomic_contention checksum={:016x} ops={} elapsed_ns={}",
        c_cont,
        WORKERS * n_cont_iters,
        d_cont
    );

    let combined = c_p1 ^ c_pn ^ c_buf ^ c_fan ^ c_cont;
    println!("CHECKSUM {:016x}", combined);
}
