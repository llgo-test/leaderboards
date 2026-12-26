use std::collections::HashMap;
use std::env;
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Instant;

const NUM_SHARDS: usize = 64;
const INIT_KEYS: u64 = 1024;
const DEFAULT_OPS: usize = 400_000;
const QUICK_OPS: usize = 40_000;
const DEFAULT_WORKERS: usize = 8;

#[repr(align(64))]
struct Shard {
    map: Mutex<HashMap<u64, u64>>,
}

#[inline]
fn mix64(mut z: u64) -> u64 {
    z = (z ^ (z >> 30)).wrapping_mul(0xbf58476d1ce4e5b9);
    z = (z ^ (z >> 27)).wrapping_mul(0x94d049bb133111eb);
    z ^ (z >> 31)
}

#[inline]
fn next_rand(state: &mut u64) -> u64 {
    *state = state.wrapping_add(0x9e3779b97f4a7c15);
    mix64(*state)
}

#[inline]
fn shard_index(key: u64) -> usize {
    (mix64(key) as usize) & (NUM_SHARDS - 1)
}

fn main() {
    let mut ops_per_worker = DEFAULT_OPS;
    let mut workers = DEFAULT_WORKERS;
    if env::var("BENCH_QUICK").ok().as_deref() == Some("1") {
        ops_per_worker = QUICK_OPS;
    }
    let args: Vec<String> = env::args().collect();
    if args.len() > 1 {
        if let Ok(v) = args[1].parse::<usize>() {
            if v > 0 {
                ops_per_worker = v;
            }
        }
    }
    if args.len() > 2 {
        if let Ok(v) = args[2].parse::<usize>() {
            if v > 0 {
                workers = v.min(16);
            }
        }
    }

    let mut shard_vec = Vec::with_capacity(NUM_SHARDS);
    for _ in 0..NUM_SHARDS {
        shard_vec.push(Shard {
            map: Mutex::new(HashMap::with_capacity(1024)),
        });
    }

    for w in 0..workers {
        let wu = w as u64;
        for k in 0..INIT_KEYS {
            let key = (k << 4) | wu;
            let val = mix64(key ^ 0x123456789abcdef0);
            shard_vec[shard_index(key)]
                .map
                .lock()
                .expect("init lock")
                .insert(key, val);
        }
    }

    let shards = Arc::new(shard_vec);
    let mut handles = Vec::with_capacity(workers);

    let start = Instant::now();
    for w in 0..workers {
        let shards_ref = Arc::clone(&shards);
        handles.push(thread::spawn(move || {
            let wu = w as u64;
            let mut state = 0x517cc1b727220a95u64 ^ (wu + 1).wrapping_mul(0x9e3779b97f4a7c15);
            let mut acc: u64 = 0;
            for i in 0..ops_per_worker {
                let r1 = next_rand(&mut state);
                let r2 = next_rand(&mut state);
                let local_key = if (r1 % 10) < 8 {
                    (r1 >> 8) & 63
                } else {
                    (r1 >> 8) & 4095
                };
                let key = (local_key << 4) | wu;
                let sh = &shards_ref[shard_index(key)];
                let op = r2 % 10;
                if op < 7 {
                    let found = {
                        let m = sh.map.lock().expect("get lock");
                        m.get(&key).copied()
                    };
                    match found {
                        Some(val) => acc ^= mix64(val ^ key),
                        None => acc ^= mix64(key ^ 0xdeadbeefcafebabe),
                    }
                } else if op < 9 {
                    let new_val = r2 ^ (i as u64).wrapping_mul(0x9e3779b97f4a7c15);
                    {
                        let mut m = sh.map.lock().expect("put lock");
                        m.insert(key, new_val);
                    }
                    acc = acc.wrapping_add(new_val);
                } else if (i & 1) == 0 {
                    {
                        let mut m = sh.map.lock().expect("del lock");
                        m.remove(&key);
                    }
                    acc ^= mix64(key ^ (i as u64));
                } else {
                    let nxt = {
                        let mut m = sh.map.lock().expect("inc lock");
                        let entry = m.entry(key).or_insert(0);
                        *entry = entry.wrapping_add(1);
                        *entry
                    };
                    acc = acc.wrapping_add(nxt);
                }
            }
            acc
        }));
    }

    let mut worker_xor: u64 = 0;
    for h in handles {
        worker_xor ^= h.join().expect("worker join");
    }
    let elapsed_ns = start.elapsed().as_nanos();

    let mut store_hash: u64 = 0;
    let mut live_keys: u64 = 0;
    for sh in shards.iter() {
        let m = sh.map.lock().expect("digest lock");
        for (&k, &v) in m.iter() {
            store_hash ^= mix64(k ^ mix64(v));
            live_keys += 1;
        }
    }
    let checksum = mix64(worker_xor ^ store_hash ^ live_keys.wrapping_mul(0x9e3779b97f4a7c15));
    let total_ops = workers * ops_per_worker;

    println!(
        "RESULT sharded_kv checksum={:016x} ops={} elapsed_ns={} shards={} workers={} live_keys={}",
        checksum, total_ops, elapsed_ns, NUM_SHARDS, workers, live_keys
    );
    println!("CHECKSUM {:016x}", checksum);
}
