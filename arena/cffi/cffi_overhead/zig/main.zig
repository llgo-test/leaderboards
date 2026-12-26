const std = @import("std");

const BenchHeader = extern struct {
    seed: u64,
    mult: u64,
    bias: u64,
    flags: u64,
};

const BenchCallback = *const fn (u64, u64, ?*anyopaque) callconv(.c) u64;

var g_noop_count: u64 = 0;

noinline fn bench_cffi_reset_noop() callconv(.c) void {
    const p: *volatile u64 = &g_noop_count;
    p.* = 0;
}

noinline fn bench_cffi_noop() callconv(.c) void {
    const p: *volatile u64 = &g_noop_count;
    p.* = p.* +% 1;
}

noinline fn bench_cffi_noop_count() callconv(.c) u64 {
    const p: *const volatile u64 = &g_noop_count;
    return p.*;
}

noinline fn bench_cffi_scalars(a: i64, b: i64, c: i64, d: i64, x: f64, y: f64) callconv(.c) u64 {
    var h: u64 = @as(u64, @bitCast(a)) *% 6364136223846793005;
    h ^= @as(u64, @bitCast(b)) *% 1442695040888963407;
    h +%= @as(u64, @bitCast(c)) ^ (@as(u64, @bitCast(d)) << 7);
    h +%= @as(u64, @intFromFloat(x + y));
    return h;
}

noinline fn bench_cffi_struct_slice(hdr: *const BenchHeader, data: [*]const u64, n: usize) callconv(.c) u64 {
    var acc: u64 = hdr.seed ^ hdr.flags;
    const m = hdr.mult;
    const bias = hdr.bias;
    for (0..n) |i| {
        acc = acc *% m +% data[i] +% bias;
    }
    return acc;
}

noinline fn bench_cffi_leaf_step(acc: u64, v: u64) callconv(.c) u64 {
    return acc *% 6364136223846793005 +% v +% 17;
}

noinline fn bench_cffi_callback_reentry(n: i64, seed: u64, cb: BenchCallback, ctx: ?*anyopaque) callconv(.c) u64 {
    var acc = seed;
    var i: i64 = 0;
    while (i < n) : (i += 1) {
        acc = cb(acc, @as(u64, @intCast(i)), ctx);
    }
    return acc;
}

noinline fn zigReentryCb(acc: u64, idx: u64, _: ?*anyopaque) callconv(.c) u64 {
    return bench_cffi_leaf_step(acc ^ (idx +% 17), idx +% 3);
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    var n_noop: usize = 4_000_000;
    var n_scalars: usize = 4_000_000;
    var n_slice: usize = 200_000;
    var n_cb: i64 = 400_000;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            n_noop = 400_000;
            n_scalars = 400_000;
            n_slice = 25_000;
            n_cb = 40_000;
        }
    }

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;

    // 1. Empty noop C-ABI call
    var fn_noop: *const fn () callconv(.c) void = &bench_cffi_noop;
    std.mem.doNotOptimizeAway(&fn_noop);
    bench_cffi_reset_noop();
    var t0 = std.Io.Clock.awake.now(io);
    for (0..n_noop) |_| {
        fn_noop();
    }
    const d_noop: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    const c_noop = bench_cffi_noop_count();
    try out.print("RESULT cffi_noop checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_noop, n_noop, d_noop });

    // 2. 6-scalar C-ABI call
    var fn_scalars: *const fn (i64, i64, i64, i64, f64, f64) callconv(.c) u64 = &bench_cffi_scalars;
    std.mem.doNotOptimizeAway(&fn_scalars);
    t0 = std.Io.Clock.awake.now(io);
    var c_scalars: u64 = 0;
    for (0..n_scalars) |i| {
        const v: i64 = @intCast(i);
        c_scalars ^= fn_scalars(
            v,
            v + 1,
            v * 3,
            v + 7,
            @floatFromInt(i & 1023),
            @floatFromInt((i * 3) & 1023),
        );
    }
    const d_scalars: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT cffi_scalars checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_scalars, n_scalars, d_scalars });

    // 3. Struct + slice pointer handoff
    var buf: [64]u64 = undefined;
    for (0..64) |i| {
        buf[i] = @as(u64, i) * 131 + 17;
    }
    var hdr = BenchHeader{
        .seed = 0x9e3779b97f4a7c15,
        .mult = 6364136223846793005,
        .bias = 1442695040888963407,
        .flags = 0x55aa,
    };
    var fn_slice: *const fn (*const BenchHeader, [*]const u64, usize) callconv(.c) u64 = &bench_cffi_struct_slice;
    std.mem.doNotOptimizeAway(&fn_slice);
    t0 = std.Io.Clock.awake.now(io);
    var c_slice: u64 = 0;
    for (0..n_slice) |i| {
        hdr.seed = @as(u64, i) + 1;
        c_slice ^= fn_slice(&hdr, &buf, buf.len);
    }
    const d_slice: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT cffi_struct_slice checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_slice, n_slice, d_slice });

    // 4. C-ABI callback reentry
    var fn_cb: *const fn (i64, u64, BenchCallback, ?*anyopaque) callconv(.c) u64 = &bench_cffi_callback_reentry;
    std.mem.doNotOptimizeAway(&fn_cb);
    t0 = std.Io.Clock.awake.now(io);
    const c_cb = fn_cb(n_cb, 0x123456789abcdef0, &zigReentryCb, null);
    const d_cb: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT cffi_callback_reentry checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_cb, n_cb, d_cb });

    const combined = c_noop ^ c_scalars ^ c_slice ^ c_cb;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
