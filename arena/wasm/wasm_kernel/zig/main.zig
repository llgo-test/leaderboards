const std = @import("std");
const builtin = @import("builtin");

const default_n: usize = 200_000;
const quick_n: usize = 40_000;
const fnv_offset: u64 = 0xcbf29ce484222325;
const fnv_prime: u64 = 0x100000001b3;

inline fn fnvU32LE(h_in: u64, v: u32) u64 {
    var h = h_in;
    h = (h ^ @as(u64, v & 0xff)) *% fnv_prime;
    h = (h ^ @as(u64, (v >> 8) & 0xff)) *% fnv_prime;
    h = (h ^ @as(u64, (v >> 16) & 0xff)) *% fnv_prime;
    h = (h ^ @as(u64, (v >> 24) & 0xff)) *% fnv_prime;
    return h;
}

inline fn fnvU64LE(h_in: u64, v: u64) u64 {
    const h = fnvU32LE(h_in, @as(u32, @truncate(v)));
    return fnvU32LE(h, @as(u32, @truncate(v >> 32)));
}

inline fn mix64(z_in: u64) u64 {
    var z = z_in;
    z = (z ^ (z >> 30)) *% 0xbf58476d1ce4e5b9;
    z = (z ^ (z >> 27)) *% 0x94d049bb133111eb;
    return z ^ (z >> 31);
}

const Record = struct {
    id: u64,
    tenant: u64,
    score: u64,
    flags: u64,
    payload: u64,
};

const KernelOut = struct {
    checksum: u64,
    primes: u64,
    matched: u64,
};

fn runKernel(alloc: std.mem.Allocator, n: usize) !KernelOut {
    const is_comp = try alloc.alloc(u8, n + 1);
    defer alloc.free(is_comp);
    @memset(is_comp, 0);
    is_comp[0] = 1;
    is_comp[1] = 1;

    var p: usize = 2;
    while (p * p <= n) : (p += 1) {
        if (is_comp[p] == 0) {
            var m: usize = p * p;
            while (m <= n) : (m += p) {
                is_comp[m] = 1;
            }
        }
    }

    var prime_count: u64 = 0;
    var prime_hash: u64 = fnv_offset;
    for (2..n + 1) |i| {
        if (is_comp[i] == 0) {
            prime_count += 1;
            prime_hash = fnvU32LE(prime_hash, @as(u32, @intCast(i)));
        }
    }

    var state: u64 = 0x243f6a8885a308d3;
    var buckets: [64]u64 = [_]u64{0} ** 64;
    var matched: u64 = 0;
    var rec_hash: u64 = fnv_offset;
    for (0..n) |i| {
        state +%= 0x9e3779b97f4a7c15;
        const r = mix64(state);
        const rec: Record = .{
            .id = @as(u64, @intCast(i)),
            .tenant = r & 63,
            .score = (r >> 8) & 1023,
            .flags = (r >> 20) & 15,
            .payload = r ^ (@as(u64, @intCast(i)) *% 0x9e3779b97f4a7c15),
        };
        if ((rec.flags & 3) != 0 and rec.score >= 256 and (rec.tenant % 5) != 0) {
            matched += 1;
            const ti: usize = @intCast(rec.tenant);
            buckets[ti] +%= rec.score *% 17 +% (rec.payload & 0xffff);
            rec_hash = fnvU32LE(rec_hash, @as(u32, @truncate(rec.payload)));
        }
    }

    var final_h = prime_hash ^ rec_hash ^ (prime_count *% 0x9e3779b97f4a7c15) ^ (matched *% 0xbf58476d1ce4e5b9);
    for (0..64) |b| {
        final_h = fnvU64LE(final_h, buckets[b]);
    }
    return .{
        .checksum = final_h,
        .primes = prime_count,
        .matched = matched,
    };
}

fn writeWasiStdout(bytes: []const u8) void {
    var rem = bytes;
    while (rem.len > 0) {
        const iov = [_]std.os.wasi.ciovec_t{.{ .base = rem.ptr, .len = rem.len }};
        var nwritten: usize = 0;
        const rc = std.os.wasi.fd_write(1, &iov, 1, &nwritten);
        if (rc != .SUCCESS or nwritten == 0) break;
        rem = rem[nwritten..];
    }
}

fn wasiNowNs() u64 {
    var ts: std.os.wasi.timestamp_t = 0;
    _ = std.os.wasi.clock_time_get(.MONOTONIC, 1, &ts);
    return ts;
}

const MainInit = if (builtin.os.tag == .wasi) std.process.Init.Minimal else std.process.Init;

pub fn main(init: MainInit) !void {
    if (comptime builtin.os.tag == .wasi) {
        const alloc = std.heap.wasm_allocator;
        var n: usize = default_n;
        if (init.environ.createMap(alloc)) |*emap| {
            var env_map = emap.*;
            defer env_map.deinit();
            if (env_map.get("BENCH_QUICK")) |q| {
                if (std.mem.eql(u8, q, "1")) {
                    n = quick_n;
                }
            }
        } else |_| {}

        var args_it = try init.args.iterateAllocator(alloc);
        defer args_it.deinit();
        _ = args_it.next();
        if (args_it.next()) |a1| {
            if (std.fmt.parseInt(usize, a1, 10)) |v| {
                if (v >= 2) n = v;
            } else |_| {}
        }

        const t0 = wasiNowNs();
        const res = try runKernel(alloc, n);
        const t1 = wasiNowNs();
        const elapsed_ns: u64 = if (t1 >= t0) (t1 - t0) else 0;

        var buf: [256]u8 = undefined;
        const msg = try std.fmt.bufPrint(
            &buf,
            "RESULT wasm_kernel checksum={x:0>16} ops={d} elapsed_ns={d} primes={d} matched={d}\nCHECKSUM {x:0>16}\n",
            .{ res.checksum, n, elapsed_ns, res.primes, res.matched, res.checksum },
        );
        writeWasiStdout(msg);
    } else {
        const io = init.io;
        const gpa = init.gpa;
        var n: usize = default_n;
        if (init.environ_map.get("BENCH_QUICK")) |q| {
            if (std.mem.eql(u8, q, "1")) {
                n = quick_n;
            }
        }
        var args_it = try init.minimal.args.iterateAllocator(gpa);
        defer args_it.deinit();
        _ = args_it.next();
        if (args_it.next()) |a1| {
            if (std.fmt.parseInt(usize, a1, 10)) |v| {
                if (v >= 2) n = v;
            } else |_| {}
        }

        const t0 = std.Io.Clock.awake.now(io);
        const res = try runKernel(gpa, n);
        const elapsed_ns = t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds;

        var out_buf: [256]u8 = undefined;
        var stdout_w = std.Io.File.stdout().writer(io, &out_buf);
        const out = &stdout_w.interface;
        try out.print(
            "RESULT wasm_kernel checksum={x:0>16} ops={d} elapsed_ns={d} primes={d} matched={d}\n",
            .{ res.checksum, n, elapsed_ns, res.primes, res.matched },
        );
        try out.print("CHECKSUM {x:0>16}\n", .{res.checksum});
        try out.flush();
    }
}
