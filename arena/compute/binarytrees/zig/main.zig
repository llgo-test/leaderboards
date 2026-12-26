const std = @import("std");

const Node = struct {
    left: ?*Node,
    right: ?*Node,
};

fn makeTree(alloc: std.mem.Allocator, depth: i32) !*Node {
    const n = try alloc.create(Node);
    if (depth <= 0) {
        n.* = .{ .left = null, .right = null };
        return n;
    }
    n.* = .{
        .left = try makeTree(alloc, depth - 1),
        .right = try makeTree(alloc, depth - 1),
    };
    return n;
}

fn checkTree(n: *const Node) i64 {
    if (n.left) |l| {
        return 1 + checkTree(l) + checkTree(n.right.?);
    }
    return 1;
}

fn freeTree(alloc: std.mem.Allocator, n: *Node) void {
    if (n.left) |l| {
        freeTree(alloc, l);
        freeTree(alloc, n.right.?);
    }
    alloc.destroy(n);
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    var max_depth: i32 = 16;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            max_depth = 13;
        }
    }
    var args_it = try std.process.Args.Iterator.initAllocator(init.minimal.args, alloc);
    defer args_it.deinit();
    _ = args_it.next();
    if (args_it.next()) |arg| {
        if (std.fmt.parseInt(i32, arg, 10)) |v| {
            if (v >= 6) max_depth = v;
        } else |_| {}
    }

    const min_depth: i32 = 4;
    const stretch_depth = max_depth + 1;

    const t0 = std.Io.Clock.awake.now(io);
    var total: i64 = 0;

    const stretch = try makeTree(alloc, stretch_depth);
    total += checkTree(stretch);
    freeTree(alloc, stretch);

    const long_lived = try makeTree(alloc, max_depth);

    var depth: i32 = min_depth;
    while (depth <= max_depth) : (depth += 2) {
        const shift: u5 = @intCast(max_depth - depth + min_depth);
        const iterations: usize = @as(usize, 1) << shift;
        var check: i64 = 0;
        for (0..iterations) |_| {
            const t = try makeTree(alloc, depth);
            check += checkTree(t);
            freeTree(alloc, t);
        }
        total += check;
    }

    total += checkTree(long_lived);
    freeTree(alloc, long_lived);
    std.mem.doNotOptimizeAway(total);
    const elapsed_ns: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;
    try out.print("RESULT binarytrees checksum={d} ops={d} elapsed_ns={d}\n", .{ total, total, elapsed_ns });
    try out.print("CHECKSUM {d}\n", .{total});
    try out.flush();
}
