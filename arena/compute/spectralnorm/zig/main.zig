const std = @import("std");

inline fn evalA(i: usize, j: usize) f64 {
    const denom: usize = ((i + j) * (i + j + 1)) / 2 + i + 1;
    return 1.0 / @as(f64, @floatFromInt(denom));
}

noinline fn times(dst: []f64, src: []const f64) void {
    const n = src.len;
    for (0..n) |i| {
        var sum: f64 = 0.0;
        for (0..n) |j| {
            sum += evalA(i, j) * src[j];
        }
        dst[i] = sum;
    }
}

noinline fn timesTrans(dst: []f64, src: []const f64) void {
    const n = src.len;
    for (0..n) |i| {
        var sum: f64 = 0.0;
        for (0..n) |j| {
            sum += evalA(j, i) * src[j];
        }
        dst[i] = sum;
    }
}

fn aTa(dst: []f64, tmp: []f64, src: []const f64) void {
    times(tmp, src);
    timesTrans(dst, tmp);
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    var n: usize = 1500;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            n = 400;
        }
    }
    var args_it = try std.process.Args.Iterator.initAllocator(init.minimal.args, alloc);
    defer args_it.deinit();
    _ = args_it.next();
    if (args_it.next()) |arg| {
        if (std.fmt.parseInt(usize, arg, 10)) |v| {
            if (v > 0) n = v;
        } else |_| {}
    }

    const u = try alloc.alloc(f64, n);
    defer alloc.free(u);
    const v = try alloc.alloc(f64, n);
    defer alloc.free(v);
    const tmp = try alloc.alloc(f64, n);
    defer alloc.free(tmp);
    @memset(u, 1.0);
    @memset(v, 0.0);
    @memset(tmp, 0.0);

    const t0 = std.Io.Clock.awake.now(io);
    for (0..10) |_| {
        aTa(v, tmp, u);
        aTa(u, tmp, v);
    }
    var v_bv: f64 = 0.0;
    var vv: f64 = 0.0;
    for (0..n) |i| {
        v_bv += u[i] * v[i];
        vv += v[i] * v[i];
    }
    const res = @sqrt(v_bv / vv);
    std.mem.doNotOptimizeAway(res);
    const elapsed_ns: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);

    const ops: u64 = @as(u64, n) * @as(u64, n) * 40;
    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;
    try out.print("RESULT spectralnorm checksum={d:.9} ops={d} elapsed_ns={d}\n", .{ res, ops, elapsed_ns });
    try out.print("CHECKSUM {d:.9}\n", .{res});
    try out.flush();
}
