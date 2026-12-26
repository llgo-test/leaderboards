const std = @import("std");

const fnv_offset: u64 = 14695981039346656037;
const fnv_prime: u64 = 1099511628211;

noinline fn gemm_f32(c: []f32, a: []const f32, b: []const f32, m: usize, k: usize, n: usize) void {
    for (0..m) |i| {
        const c_row = c[i * n .. (i + 1) * n];
        @memset(c_row, 0.0);
        const a_row = a[i * k .. (i + 1) * k];
        for (0..k) |kk| {
            const aik = a_row[kk];
            const b_row = b[kk * n .. (kk + 1) * n];
            for (0..n) |j| {
                c_row[j] += aik * b_row[j];
            }
        }
    }
}

noinline fn relu2_gate_f32(dst: []f32, src: []const f32) void {
    const n = @min(dst.len, src.len);
    for (0..n) |i| {
        const x = src[i];
        dst[i] = if (x > 0.0) x * x else 0.0;
    }
}

noinline fn softmax_rows_f32(dst: []f32, src: []const f32, rows: usize, cols: usize) void {
    for (0..rows) |r| {
        const s_row = src[r * cols .. (r + 1) * cols];
        const d_row = dst[r * cols .. (r + 1) * cols];
        var max_v = s_row[0];
        for (s_row[1..]) |v| {
            if (v > max_v) max_v = v;
        }
        var sum: f32 = 0.0;
        for (0..cols) |col| {
            const e = @exp(s_row[col] - max_v);
            d_row[col] = e;
            sum += e;
        }
        const inv: f32 = 1.0 / sum;
        for (d_row) |*v| {
            v.* *= inv;
        }
    }
}

fn rowExpectationQ100(row: []const f32) i64 {
    var dot: f64 = 0.0;
    for (row, 0..) |v, col| {
        dot += @as(f64, v) * @as(f64, @floatFromInt(col + 1));
    }
    return @intFromFloat(@round(dot * 100.0));
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    var m: usize = 256;
    var k: usize = 512;
    var n: usize = 64;
    var gemm_iters: usize = 16;
    var gate_n: usize = 65536;
    var gate_iters: usize = 1000;
    var sm_rows: usize = 1024;
    var sm_cols: usize = 256;
    var sm_iters: usize = 20;

    var quick = false;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) quick = true;
    }
    var args_it = try std.process.Args.Iterator.initAllocator(init.minimal.args, alloc);
    defer args_it.deinit();
    _ = args_it.next();
    if (args_it.next()) |arg| {
        if (std.mem.eql(u8, arg, "quick")) quick = true;
    }
    if (quick) {
        m = 128;
        k = 256;
        n = 32;
        gemm_iters = 8;
        gate_n = 16384;
        gate_iters = 250;
        sm_rows = 256;
        sm_cols = 128;
        sm_iters = 10;
    }

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;

    // 1. Thin FP32 GEMM
    const a = try alloc.alloc(f32, (m + 8) * k);
    defer alloc.free(a);
    const b = try alloc.alloc(f32, k * n);
    defer alloc.free(b);
    const c = try alloc.alloc(f32, m * n);
    defer alloc.free(c);
    for (0..m + 8) |r| {
        for (0..k) |kk| {
            const iv: i32 = @as(i32, @intCast((r * 7 + kk * 13) & 15)) - 8;
            a[r * k + kk] = @as(f32, @floatFromInt(iv)) * 0.125;
        }
    }
    for (0..k) |kk| {
        for (0..n) |j| {
            const iv: i32 = @as(i32, @intCast((kk * 11 + j * 5) & 15)) - 8;
            b[kk * n + j] = @as(f32, @floatFromInt(iv)) * 0.125;
        }
    }

    var t0 = std.Io.Clock.awake.now(io);
    var iter_hash: u64 = fnv_offset;
    for (0..gemm_iters) |it| {
        const off = it & 7;
        gemm_f32(c, a[off * k .. (off + m) * k], b, m, k, n);
        const qv: i64 = @intFromFloat(c[(it * 97) % (m * n)] * 64.0);
        iter_hash = (iter_hash ^ @as(u64, @bitCast(qv))) *% fnv_prime;
    }
    const d_gemm: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(c.ptr);
    var c_gemm: u64 = fnv_offset;
    for (c) |v| {
        const qv: i64 = @intFromFloat(v * 64.0);
        c_gemm = (c_gemm ^ @as(u64, @bitCast(qv))) *% fnv_prime;
    }
    c_gemm ^= iter_hash;
    const gemm_ops: u64 = 2 * @as(u64, m) * @as(u64, k) * @as(u64, n) * @as(u64, gemm_iters);
    try out.print("RESULT gemm_f32 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_gemm, gemm_ops, d_gemm });

    // 2. Squared ReLU gate
    const gx = try alloc.alloc(f32, gate_n + 16);
    defer alloc.free(gx);
    const gy = try alloc.alloc(f32, gate_n);
    defer alloc.free(gy);
    for (0..gate_n + 16) |i| {
        const iv: i32 = @as(i32, @intCast((i * 19 + 5) & 31)) - 16;
        gx[i] = @as(f32, @floatFromInt(iv)) * 0.25;
    }
    t0 = std.Io.Clock.awake.now(io);
    iter_hash = fnv_offset;
    for (0..gate_iters) |it| {
        const off = it & 7;
        relu2_gate_f32(gy, gx[off .. off + gate_n]);
        const qv: i64 = @intFromFloat(gy[(it * 131) % gate_n] * 16.0);
        iter_hash = (iter_hash ^ @as(u64, @bitCast(qv))) *% fnv_prime;
    }
    const d_relu: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(gy.ptr);
    var c_relu: u64 = fnv_offset;
    for (gy) |v| {
        const qv: i64 = @intFromFloat(v * 16.0);
        c_relu = (c_relu ^ @as(u64, @bitCast(qv))) *% fnv_prime;
    }
    c_relu ^= iter_hash;
    try out.print("RESULT relu2_gate checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_relu, @as(u64, gate_iters) * @as(u64, gate_n), d_relu });

    // 3. Numerically stable row-wise Softmax
    const sx = try alloc.alloc(f32, (sm_rows + 8) * sm_cols);
    defer alloc.free(sx);
    const sy = try alloc.alloc(f32, sm_rows * sm_cols);
    defer alloc.free(sy);
    for (0..sm_rows + 8) |r| {
        for (0..sm_cols) |col| {
            const iv: i32 = @as(i32, @intCast((r * 17 + col * 13 + 3) & 31)) - 16;
            sx[r * sm_cols + col] = @as(f32, @floatFromInt(iv)) * 0.25;
        }
    }
    t0 = std.Io.Clock.awake.now(io);
    iter_hash = fnv_offset;
    for (0..sm_iters) |it| {
        const off = it & 7;
        softmax_rows_f32(sy, sx[off * sm_cols .. (off + sm_rows) * sm_cols], sm_rows, sm_cols);
        const r = (it * 7) % sm_rows;
        const qv = rowExpectationQ100(sy[r * sm_cols .. (r + 1) * sm_cols]);
        iter_hash = (iter_hash ^ @as(u64, @bitCast(qv))) *% fnv_prime;
    }
    const d_soft: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(sy.ptr);
    var c_soft: u64 = fnv_offset;
    for (0..sm_rows) |r| {
        const qv = rowExpectationQ100(sy[r * sm_cols .. (r + 1) * sm_cols]);
        c_soft = (c_soft ^ @as(u64, @bitCast(qv))) *% fnv_prime;
    }
    c_soft ^= iter_hash;
    try out.print("RESULT softmax_rows checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_soft, @as(u64, sm_iters) * @as(u64, sm_rows) * @as(u64, sm_cols), d_soft });

    const combined = c_gemm ^ c_relu ^ c_soft;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
