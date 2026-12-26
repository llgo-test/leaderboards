const std = @import("std");

noinline fn dot_autovec_f64(a: []const f64, b: []const f64) f64 {
    const n = @min(a.len, b.len);
    var s0: f64 = 0.0;
    var s1: f64 = 0.0;
    var s2: f64 = 0.0;
    var s3: f64 = 0.0;
    var i: usize = 0;
    while (i + 3 < n) : (i += 4) {
        s0 += a[i] * b[i];
        s1 += a[i + 1] * b[i + 1];
        s2 += a[i + 2] * b[i + 2];
        s3 += a[i + 3] * b[i + 3];
    }
    while (i < n) : (i += 1) {
        s0 += a[i] * b[i];
    }
    return (s0 + s1) + (s2 + s3);
}

noinline fn dot_autovec_f32(a: []const f32, b: []const f32) f32 {
    const n = @min(a.len, b.len);
    var s0: f32 = 0.0;
    var s1: f32 = 0.0;
    var s2: f32 = 0.0;
    var s3: f32 = 0.0;
    var i: usize = 0;
    while (i + 3 < n) : (i += 4) {
        s0 += a[i] * b[i];
        s1 += a[i + 1] * b[i + 1];
        s2 += a[i + 2] * b[i + 2];
        s3 += a[i + 3] * b[i + 3];
    }
    while (i < n) : (i += 1) {
        s0 += a[i] * b[i];
    }
    return (s0 + s1) + (s2 + s3);
}

noinline fn saxpy_autovec_f32(alpha: f32, x: []const f32, y: []f32) void {
    const n = @min(x.len, y.len);
    for (0..n) |i| {
        y[i] = alpha * x[i] + y[i];
    }
}

noinline fn sum_autovec_i32(a: []const i32) i32 {
    var sum: i32 = 0;
    for (a) |v| {
        sum +%= v;
    }
    return sum;
}

noinline fn ascii_upper_autovec(dst: []u8, src: []const u8) usize {
    const n = @min(dst.len, src.len);
    var changed: usize = 0;
    for (0..n) |i| {
        const c = src[i];
        if (c >= 'a' and c <= 'z') {
            dst[i] = c - 32;
            changed += 1;
        } else {
            dst[i] = c;
        }
    }
    return changed;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    const vec_n: usize = 16384;
    const i32_n: usize = 65536;
    const byte_n: usize = 65536;
    const pad: usize = 16;
    var iters: usize = 4000;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            iters = 600;
        }
    }

    const af64 = try alloc.alloc(f64, vec_n + pad);
    defer alloc.free(af64);
    const bf64 = try alloc.alloc(f64, vec_n + pad);
    defer alloc.free(bf64);
    const af32 = try alloc.alloc(f32, vec_n + pad);
    defer alloc.free(af32);
    const bf32 = try alloc.alloc(f32, vec_n + pad);
    defer alloc.free(bf32);
    const xf32 = try alloc.alloc(f32, vec_n);
    defer alloc.free(xf32);
    const yf32 = try alloc.alloc(f32, vec_n);
    defer alloc.free(yf32);
    const ints = try alloc.alloc(i32, i32_n + pad);
    defer alloc.free(ints);
    const src_b = try alloc.alloc(u8, byte_n + pad);
    defer alloc.free(src_b);
    const dst_b = try alloc.alloc(u8, byte_n);
    defer alloc.free(dst_b);

    for (0..vec_n + pad) |i| {
        af64[i] = 0.5 + @as(f64, @floatFromInt(i & 7)) * 0.25;
        bf64[i] = 1.0 + @as(f64, @floatFromInt((i * 3) & 7)) * 0.125;
        af32[i] = 0.5 + @as(f32, @floatFromInt(i & 3)) * 0.25;
        bf32[i] = 0.5 + @as(f32, @floatFromInt((i * 3) & 3)) * 0.25;
    }
    for (0..vec_n) |i| {
        xf32[i] = 0.25 + @as(f32, @floatFromInt(i & 3)) * 0.25;
        yf32[i] = @floatFromInt(i & 7);
    }
    for (0..i32_n + pad) |i| {
        ints[i] = @as(i32, @intCast((i * 13) & 127)) - 64;
    }
    for (0..byte_n + pad) |i| {
        src_b[i] = @as(u8, 'A') + @as(u8, @intCast(i % 58));
    }

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;

    var t0 = std.Io.Clock.awake.now(io);
    var sum64: f64 = 0.0;
    for (0..iters) |k| {
        const off = k & 7;
        sum64 += dot_autovec_f64(af64[off .. off + vec_n], bf64[off .. off + vec_n]);
    }
    const d_dot64: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    const c_dot64: u64 = @bitCast(sum64);
    try out.print("RESULT dot_f64 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_dot64, iters * vec_n, d_dot64 });

    t0 = std.Io.Clock.awake.now(io);
    var sum32: u64 = 0;
    for (0..iters) |k| {
        const off = k & 7;
        const bits: u32 = @bitCast(dot_autovec_f32(af32[off .. off + vec_n], bf32[off .. off + vec_n]));
        sum32 +%= @as(u64, bits);
    }
    const d_dot32: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT dot_f32 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ sum32, iters * vec_n, d_dot32 });

    t0 = std.Io.Clock.awake.now(io);
    for (0..iters / 4) |_| {
        saxpy_autovec_f32(0.5, xf32, yf32);
    }
    const d_saxpy: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    const y0_bits: u32 = @bitCast(yf32[0]);
    const ylast_bits: u32 = @bitCast(yf32[vec_n - 1]);
    const c_saxpy: u64 = @as(u64, y0_bits) ^ (@as(u64, ylast_bits) << 32);
    try out.print("RESULT saxpy_f32 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_saxpy, (iters / 4) * vec_n, d_saxpy });

    t0 = std.Io.Clock.awake.now(io);
    var sum_i: i32 = 0;
    for (0..iters) |k| {
        const off = k & 7;
        sum_i +%= sum_autovec_i32(ints[off .. off + i32_n]);
    }
    const d_sumi: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    const c_sumi: u64 = @as(u64, @as(u32, @bitCast(sum_i)));
    try out.print("RESULT sum_i32 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_sumi, iters * i32_n, d_sumi });

    t0 = std.Io.Clock.awake.now(io);
    var total_changed: u64 = 0;
    for (0..iters / 2) |k| {
        const off = k & 7;
        total_changed += @as(u64, ascii_upper_autovec(dst_b, src_b[off .. off + byte_n]));
    }
    const d_ascii: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    const c_ascii: u64 = total_changed ^ @as(u64, dst_b[0]) ^ (@as(u64, dst_b[byte_n - 1]) << 8);
    try out.print("RESULT ascii_upper checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_ascii, (iters / 2) * byte_n, d_ascii });

    const combined = c_dot64 ^ sum32 ^ c_saxpy ^ c_sumi ^ c_ascii;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
