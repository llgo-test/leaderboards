use std::convert::TryInto;
use std::env;
use std::hint::black_box;
use std::time::Instant;

#[inline(never)]
#[no_mangle]
pub fn hw_fma_loop(a: &[f64], b: &[f64], c: &[f64], iters: usize) -> f64 {
    let n = a.len().min(b.len()).min(c.len());
    let mut acc = 0.0_f64;
    for _ in 0..iters {
        let mut s = 0.0_f64;
        for i in 0..n {
            s = a[i].mul_add(b[i], s + c[i]);
        }
        acc = s;
    }
    acc
}

#[inline(never)]
#[no_mangle]
pub fn hw_bits_loop(vals: &[u64], iters: usize) -> u64 {
    let mut acc: u64 = 0;
    for _ in 0..iters {
        for &x in vals {
            let v = x ^ acc;
            let p = v.count_ones() as u64;
            let lz = (v | 1).leading_zeros() as u64;
            let tz = (v | (1u64 << 63)).trailing_zeros() as u64;
            let r = v.rotate_left(13);
            acc = (acc ^ r)
                .wrapping_add(p << 3)
                .wrapping_add(lz)
                .wrapping_add(tz);
        }
    }
    acc
}

#[cfg(target_arch = "aarch64")]
#[target_feature(enable = "crc")]
unsafe fn crc32c_aarch64(mut c: u32, buf: &[u8]) -> u32 {
    use std::arch::aarch64::{__crc32cb, __crc32cd};
    let mut chunks = buf.chunks_exact(8);
    for ch in chunks.by_ref() {
        let w = u64::from_le_bytes(ch.try_into().unwrap());
        c = __crc32cd(c, w);
    }
    for &b in chunks.remainder() {
        c = __crc32cb(c, b);
    }
    c
}

#[cfg(target_arch = "x86_64")]
#[target_feature(enable = "sse4.2")]
unsafe fn crc32c_x86_64(mut c: u32, buf: &[u8]) -> u32 {
    use std::arch::x86_64::{_mm_crc32_u64, _mm_crc32_u8};
    let mut chunks = buf.chunks_exact(8);
    for ch in chunks.by_ref() {
        let w = u64::from_le_bytes(ch.try_into().unwrap());
        c = _mm_crc32_u64(c as u64, w) as u32;
    }
    for &b in chunks.remainder() {
        c = _mm_crc32_u8(c, b);
    }
    c
}

fn crc32c_scalar(mut c: u32, buf: &[u8]) -> u32 {
    for &b in buf {
        c ^= b as u32;
        for _ in 0..8 {
            c = (c >> 1) ^ (0x82F63B78u32 & 0u32.wrapping_sub(c & 1));
        }
    }
    c
}

#[inline(never)]
#[no_mangle]
pub fn hw_crc32c(buf: &[u8], iters: usize) -> u32 {
    let mut crc: u32 = 0;
    #[cfg(target_arch = "aarch64")]
    let has_hw = std::arch::is_aarch64_feature_detected!("crc");
    #[cfg(target_arch = "x86_64")]
    let has_hw = std::arch::is_x86_feature_detected!("sse4.2");

    for _ in 0..iters {
        let c = !crc;
        #[cfg(target_arch = "aarch64")]
        let next = if has_hw {
            unsafe { crc32c_aarch64(c, buf) }
        } else {
            crc32c_scalar(c, buf)
        };
        #[cfg(target_arch = "x86_64")]
        let next = if has_hw {
            unsafe { crc32c_x86_64(c, buf) }
        } else {
            crc32c_scalar(c, buf)
        };
        #[cfg(not(any(target_arch = "aarch64", target_arch = "x86_64")))]
        let next = crc32c_scalar(c, buf);
        crc = !next;
    }
    crc
}

const SHA256_K: [u32; 64] = [
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
];

fn sha256_compress(state: &mut [u32; 8], block: &[u8; 64]) {
    let mut w = [0u32; 64];
    for i in 0..16 {
        let o = i * 4;
        w[i] = u32::from_be_bytes([block[o], block[o + 1], block[o + 2], block[o + 3]]);
    }
    for i in 16..64 {
        let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
        let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
        w[i] = w[i - 16]
            .wrapping_add(s0)
            .wrapping_add(w[i - 7])
            .wrapping_add(s1);
    }
    let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut h] = *state;
    for i in 0..64 {
        let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
        let ch = (e & f) ^ ((!e) & g);
        let t1 = h
            .wrapping_add(s1)
            .wrapping_add(ch)
            .wrapping_add(SHA256_K[i])
            .wrapping_add(w[i]);
        let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
        let maj = (a & b) ^ (a & c) ^ (b & c);
        let t2 = s0.wrapping_add(maj);

        h = g;
        g = f;
        f = e;
        e = d.wrapping_add(t1);
        d = c;
        c = b;
        b = a;
        a = t1.wrapping_add(t2);
    }
    state[0] = state[0].wrapping_add(a);
    state[1] = state[1].wrapping_add(b);
    state[2] = state[2].wrapping_add(c);
    state[3] = state[3].wrapping_add(d);
    state[4] = state[4].wrapping_add(e);
    state[5] = state[5].wrapping_add(f);
    state[6] = state[6].wrapping_add(g);
    state[7] = state[7].wrapping_add(h);
}

fn sha256_sum(data: &[u8]) -> [u8; 32] {
    let mut state: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
    ];
    let mut chunks = data.chunks_exact(64);
    for ch in chunks.by_ref() {
        let blk: &[u8; 64] = ch.try_into().unwrap();
        sha256_compress(&mut state, blk);
    }
    let rem = chunks.remainder();
    let mut pad = [0u8; 128];
    pad[..rem.len()].copy_from_slice(rem);
    pad[rem.len()] = 0x80;
    let total_len = if rem.len() < 56 { 64 } else { 128 };
    let bit_len = (data.len() as u64) * 8;
    pad[total_len - 8..total_len].copy_from_slice(&bit_len.to_be_bytes());
    sha256_compress(&mut state, pad[..64].try_into().unwrap());
    if total_len == 128 {
        sha256_compress(&mut state, pad[64..128].try_into().unwrap());
    }
    let mut out = [0u8; 32];
    for (i, &word) in state.iter().enumerate() {
        out[i * 4..i * 4 + 4].copy_from_slice(&word.to_be_bytes());
    }
    out
}

#[inline(never)]
#[no_mangle]
pub fn hw_sha256(buf: &mut [u8], iters: usize) -> u64 {
    let mut digest = [0u8; 32];
    for _ in 0..iters {
        digest = sha256_sum(buf);
        buf[0] ^= digest[0];
    }
    u64::from_le_bytes(digest[..8].try_into().unwrap())
}

fn main() {
    let mut fma_iters: usize = 4000;
    let mut bits_iters: usize = 1000;
    let mut crypto_iters: usize = 400;
    if env::var("BENCH_QUICK").as_deref() == Ok("1") {
        fma_iters = 600;
        bits_iters = 200;
        crypto_iters = 80;
    }

    const VEC_N: usize = 2048;
    let mut fa = vec![0.0_f64; VEC_N];
    let mut fb = vec![0.0_f64; VEC_N];
    let mut fc = vec![0.0_f64; VEC_N];
    for i in 0..VEC_N {
        fa[i] = 1.0 + (i & 7) as f64 * 0.125;
        fb[i] = 0.5 + ((i * 3) & 7) as f64 * 0.25;
        fc[i] = (i & 15) as f64 * 0.0625;
    }

    const BITS_N: usize = 4096;
    let mut bvals = vec![0u64; BITS_N];
    for i in 0..BITS_N {
        bvals[i] = ((i + 1) as u64)
            .wrapping_mul(6364136223846793005)
            .wrapping_add(1442695040888963407);
    }

    const BUF_N: usize = 65536;
    let mut payload = vec![0u8; BUF_N];
    for i in 0..BUF_N {
        payload[i] = ((i * 31 + 17) & 0xff) as u8;
    }

    let t0 = Instant::now();
    let f_res = hw_fma_loop(&fa, &fb, &fc, fma_iters);
    let d_fma = t0.elapsed().as_nanos();
    let c_fma = black_box(f_res).to_bits();
    println!(
        "RESULT fma_f64 checksum={:016x} ops={} elapsed_ns={}",
        c_fma,
        fma_iters * VEC_N,
        d_fma
    );

    let t0 = Instant::now();
    let c_bits = black_box(hw_bits_loop(&bvals, bits_iters));
    let d_bits = t0.elapsed().as_nanos();
    println!(
        "RESULT bits_ops checksum={:016x} ops={} elapsed_ns={}",
        c_bits,
        bits_iters * BITS_N,
        d_bits
    );

    let t0 = Instant::now();
    let c_crc = black_box(hw_crc32c(&payload, crypto_iters)) as u64;
    let d_crc = t0.elapsed().as_nanos();
    println!(
        "RESULT crc32c checksum={:016x} ops={} elapsed_ns={}",
        c_crc,
        crypto_iters * BUF_N,
        d_crc
    );

    let mut sha_buf = payload.clone();
    let t0 = Instant::now();
    let c_sha = black_box(hw_sha256(&mut sha_buf, crypto_iters));
    let d_sha = t0.elapsed().as_nanos();
    println!(
        "RESULT sha256 checksum={:016x} ops={} elapsed_ns={}",
        c_sha,
        crypto_iters * BUF_N,
        d_sha
    );

    let combined = c_fma ^ c_bits ^ c_crc;
    println!("CHECKSUM {:016x}", combined);
}
