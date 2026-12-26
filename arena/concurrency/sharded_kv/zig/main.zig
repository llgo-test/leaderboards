const std = @import("std");
const Io = std.Io;

const num_shards: usize = 64;
const init_keys: u64 = 1024;
const default_ops: usize = 400_000;
const quick_ops: usize = 40_000;
const default_workers: usize = 8;

const Shard = struct {
    mu: Io.Mutex align(64) = .init,
    map: std.AutoHashMapUnmanaged(u64, u64) = .empty,
};

inline fn mix64(z_in: u64) u64 {
    var z = z_in;
    z = (z ^ (z >> 30)) *% 0xbf58476d1ce4e5b9;
    z = (z ^ (z >> 27)) *% 0x94d049bb133111eb;
    return z ^ (z >> 31);
}

inline fn nextRand(state: *u64) u64 {
    state.* +%= 0x9e3779b97f4a7c15;
    return mix64(state.*);
}

inline fn shardIndex(key: u64) usize {
    return @as(usize, @intCast(mix64(key) & (num_shards - 1)));
}

const WorkerCtx = struct {
    io: Io,
    gpa: std.mem.Allocator,
    shards: *[num_shards]Shard,
    wid: usize,
    ops_per_worker: usize,
    out_acc: *u64,
};

fn workerFn(ctx: WorkerCtx) void {
    const wu: u64 = @intCast(ctx.wid);
    var state: u64 = 0x517cc1b727220a95 ^ ((wu + 1) *% 0x9e3779b97f4a7c15);
    var acc: u64 = 0;

    for (0..ctx.ops_per_worker) |i| {
        const r1 = nextRand(&state);
        const r2 = nextRand(&state);
        const local_key: u64 = if ((r1 % 10) < 8) ((r1 >> 8) & 63) else ((r1 >> 8) & 4095);
        const key = (local_key << 4) | wu;
        const sh = &ctx.shards[shardIndex(key)];
        const op = r2 % 10;
        if (op < 7) {
            sh.mu.lockUncancelable(ctx.io);
            const found = sh.map.get(key);
            sh.mu.unlock(ctx.io);
            if (found) |val| {
                acc ^= mix64(val ^ key);
            } else {
                acc ^= mix64(key ^ 0xdeadbeefcafebabe);
            }
        } else if (op < 9) {
            const new_val = r2 ^ (@as(u64, @intCast(i)) *% 0x9e3779b97f4a7c15);
            sh.mu.lockUncancelable(ctx.io);
            sh.map.put(ctx.gpa, key, new_val) catch unreachable;
            sh.mu.unlock(ctx.io);
            acc +%= new_val;
        } else if ((i & 1) == 0) {
            sh.mu.lockUncancelable(ctx.io);
            _ = sh.map.remove(key);
            sh.mu.unlock(ctx.io);
            acc ^= mix64(key ^ @as(u64, @intCast(i)));
        } else {
            sh.mu.lockUncancelable(ctx.io);
            const gop = sh.map.getOrPut(ctx.gpa, key) catch unreachable;
            const nxt = if (gop.found_existing) gop.value_ptr.* +% 1 else 1;
            gop.value_ptr.* = nxt;
            sh.mu.unlock(ctx.io);
            acc +%= nxt;
        }
    }
    ctx.out_acc.* = acc;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const gpa = init.gpa;

    var ops_per_worker: usize = default_ops;
    var workers: usize = default_workers;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            ops_per_worker = quick_ops;
        }
    }

    var args_it = try init.minimal.args.iterateAllocator(gpa);
    defer args_it.deinit();
    _ = args_it.next(); // program name
    if (args_it.next()) |a1| {
        if (std.fmt.parseInt(usize, a1, 10)) |v| {
            if (v > 0) ops_per_worker = v;
        } else |_| {}
    }
    if (args_it.next()) |a2| {
        if (std.fmt.parseInt(usize, a2, 10)) |v| {
            if (v > 0) workers = @min(v, 16);
        } else |_| {}
    }

    var shards: [num_shards]Shard = [_]Shard{.{}} ** num_shards;
    for (&shards) |*sh| {
        try sh.map.ensureTotalCapacity(gpa, 1024);
    }
    defer {
        for (&shards) |*sh| {
            sh.map.deinit(gpa);
        }
    }

    for (0..workers) |w| {
        const wu: u64 = @intCast(w);
        for (0..init_keys) |k| {
            const key = (k << 4) | wu;
            const val = mix64(key ^ 0x123456789abcdef0);
            try shards[shardIndex(key)].map.put(gpa, key, val);
        }
    }

    var worker_acc: [16]u64 = [_]u64{0} ** 16;
    var threads: [16]std.Thread = undefined;

    const t0 = Io.Clock.awake.now(io);
    for (0..workers) |w| {
        threads[w] = try std.Thread.spawn(.{}, workerFn, .{WorkerCtx{
            .io = io,
            .gpa = gpa,
            .shards = &shards,
            .wid = w,
            .ops_per_worker = ops_per_worker,
            .out_acc = &worker_acc[w],
        }});
    }
    for (0..workers) |w| {
        threads[w].join();
    }
    const elapsed_ns = t0.durationTo(Io.Clock.awake.now(io)).nanoseconds;

    var worker_xor: u64 = 0;
    for (0..workers) |w| {
        worker_xor ^= worker_acc[w];
    }

    var store_hash: u64 = 0;
    var live_keys: u64 = 0;
    for (&shards) |*sh| {
        var it = sh.map.iterator();
        while (it.next()) |entry| {
            store_hash ^= mix64(entry.key_ptr.* ^ mix64(entry.value_ptr.*));
            live_keys += 1;
        }
    }
    const checksum = mix64(worker_xor ^ store_hash ^ (live_keys *% 0x9e3779b97f4a7c15));
    const total_ops = workers * ops_per_worker;

    var out_buf: [512]u8 = undefined;
    var stdout_w = Io.File.stdout().writer(io, &out_buf);
    const out = &stdout_w.interface;
    try out.print(
        "RESULT sharded_kv checksum={x:0>16} ops={d} elapsed_ns={d} shards={d} workers={d} live_keys={d}\n",
        .{ checksum, total_ops, elapsed_ns, num_shards, workers, live_keys },
    );
    try out.print("CHECKSUM {x:0>16}\n", .{checksum});
    try out.flush();
}
