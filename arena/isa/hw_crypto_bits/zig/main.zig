const std = @import("std");

noinline fn hw_fma_loop(a: []const f64, b: []const f64, c: []const f64, iters: usize) f64 {
    const n = @min(a.len, @min(b.len, c.len));
    var acc: f64 = 0.0;
    for (0..iters) |_| {
        var s: f64 = 0.0;
        for (0..n) |i| {
            s = @mulAdd(f64, a[i], b[i], s + c[i]);
        }
        acc = s;
    }
    return acc;
}

noinline fn hw_bits_loop(vals: []const u64, iters: usize) u64 {
    var acc: u64 = 0;
    for (0..iters) |_| {
        for (vals) |x| {
            const v = x ^ acc;
            const p: u64 = @popCount(v);
            const lz: u64 = @clz(v | 1);
            const tz: u64 = @ctz(v | (@as(u64, 1) << 63));
            const r = std.math.rotl(u64, v, 13);
            acc = (acc ^ r) +% (p << 3) +% lz +% tz;
        }
    }
    return acc;
}

noinline fn hw_crc32c(buf: []const u8, iters: usize) u32 {
    var h = std.hash.crc.Crc32Iscsi.init();
    for (0..iters) |_| {
        h.update(buf);
    }
    return h.final();
}

noinline fn hw_sha256(buf: []u8, iters: usize) u64 {
    var digest: [32]u8 = undefined;
    for (0..iters) |_| {
        std.crypto.hash.sha2.Sha256.hash(buf, &digest, .{});
        buf[0] ^= digest[0];
    }
    return std.mem.readInt(u64, digest[0..8], .little);
}

noinline fn hw_aes_gcm(alloc: std.mem.Allocator, buf: []const u8, iters: usize) !u64 {
    var key: [32]u8 = undefined;
    for (0..32) |i| {
        key[i] = @intCast((i * 7 + 3) & 0xff);
    }
    var nonce: [12]u8 = undefined;
    for (0..12) |i| {
        nonce[i] = @intCast(i + 1);
    }
    const ct = try alloc.alloc(u8, buf.len);
    defer alloc.free(ct);
    var tag: [16]u8 = undefined;
    var acc: u64 = 0;
    for (0..iters) |k| {
        nonce[0] = @intCast(k & 0xff);
        std.crypto.aead.aes_gcm.Aes256Gcm.encrypt(ct, &tag, buf, &.{}, nonce, key);
        acc ^= std.mem.readInt(u64, tag[8..16], .little);
    }
    return acc;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    var fma_iters: usize = 4000;
    var bits_iters: usize = 1000;
    var crypto_iters: usize = 400;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            fma_iters = 600;
            bits_iters = 200;
            crypto_iters = 80;
        }
    }

    const vec_n: usize = 2048;
    const fa = try alloc.alloc(f64, vec_n);
    defer alloc.free(fa);
    const fb = try alloc.alloc(f64, vec_n);
    defer alloc.free(fb);
    const fc = try alloc.alloc(f64, vec_n);
    defer alloc.free(fc);
    for (0..vec_n) |i| {
        fa[i] = 1.0 + @as(f64, @floatFromInt(i & 7)) * 0.125;
        fb[i] = 0.5 + @as(f64, @floatFromInt((i * 3) & 7)) * 0.25;
        fc[i] = @as(f64, @floatFromInt(i & 15)) * 0.0625;
    }

    const bits_n: usize = 4096;
    const bvals = try alloc.alloc(u64, bits_n);
    defer alloc.free(bvals);
    for (0..bits_n) |i| {
        bvals[i] = (@as(u64, i) + 1) *% 6364136223846793005 +% 1442695040888963407;
    }

    const buf_n: usize = 65536;
    const payload = try alloc.alloc(u8, buf_n);
    defer alloc.free(payload);
    for (0..buf_n) |i| {
        payload[i] = @intCast((i * 31 + 17) & 0xff);
    }

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;

    var t0 = std.Io.Clock.awake.now(io);
    const f_res = hw_fma_loop(fa, fb, fc, fma_iters);
    const d_fma: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    const c_fma: u64 = @bitCast(f_res);
    try out.print("RESULT fma_f64 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_fma, fma_iters * vec_n, d_fma });

    t0 = std.Io.Clock.awake.now(io);
    const c_bits = hw_bits_loop(bvals, bits_iters);
    const d_bits: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT bits_ops checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_bits, bits_iters * bits_n, d_bits });

    t0 = std.Io.Clock.awake.now(io);
    const c_crc: u64 = hw_crc32c(payload, crypto_iters);
    const d_crc: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT crc32c checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_crc, crypto_iters * buf_n, d_crc });

    const sha_buf = try alloc.dupe(u8, payload);
    defer alloc.free(sha_buf);
    t0 = std.Io.Clock.awake.now(io);
    const c_sha = hw_sha256(sha_buf, crypto_iters);
    const d_sha: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT sha256 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_sha, crypto_iters * buf_n, d_sha });

    t0 = std.Io.Clock.awake.now(io);
    const c_aes = try hw_aes_gcm(alloc, payload, crypto_iters);
    const d_aes: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT aes_gcm checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_aes, crypto_iters * buf_n, d_aes });

    const combined = c_fma ^ c_bits ^ c_crc;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
