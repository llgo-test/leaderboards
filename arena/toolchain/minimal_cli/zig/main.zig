const std = @import("std");
const Io = std.Io;

fn computeFnv(n: u64) u64 {
    var h: u64 = 0xcbf29ce484222325;
    const prime: u64 = 0x100000001b3;
    var i: u64 = 0;
    while (i < n) : (i += 1) {
        const x = i *% 0x9e3779b97f4a7c15 +% 0xbf58476d1ce4e5b9;
        h = (h ^ (x & 0xff)) *% prime;
        h = (h ^ ((x >> 8) & 0xff)) *% prime;
        h = (h ^ ((x >> 16) & 0xff)) *% prime;
        h = (h ^ ((x >> 24) & 0xff)) *% prime;
    }
    return h;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    var n: u64 = 10_000;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            n = 1_000;
        }
    }

    var args_it = try init.minimal.args.iterateAllocator(init.gpa);
    defer args_it.deinit();
    _ = args_it.next();
    if (args_it.next()) |a1| {
        if (std.fmt.parseInt(u64, a1, 10)) |v| {
            if (v > 0) n = v;
        } else |_| {}
    }

    const t0 = Io.Clock.awake.now(io);
    const chk = computeFnv(n);
    const elapsed_ns = t0.durationTo(Io.Clock.awake.now(io)).nanoseconds;

    var out_buf: [256]u8 = undefined;
    var stdout_w = Io.File.stdout().writer(io, &out_buf);
    const out = &stdout_w.interface;
    try out.print("RESULT cold_start checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ chk, n, elapsed_ns });
    try out.print("CHECKSUM {x:0>16}\n", .{chk});
    try out.flush();
}
