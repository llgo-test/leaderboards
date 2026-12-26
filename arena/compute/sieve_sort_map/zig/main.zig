const std = @import("std");

const fnv_offset: u64 = 14695981039346656037;
const fnv_prime: u64 = 1099511628211;
const lcg_mul: u64 = 6364136223846793005;
const lcg_inc: u64 = 1442695040888963407;

inline fn mixKey(i: u64) u64 {
    const x = (i +% 1) *% 0x9e3779b97f4a7c15;
    return x ^ (x >> 32);
}

noinline fn runSieve(alloc: std.mem.Allocator, n: usize) !u64 {
    const is_comp = try alloc.alloc(u8, n + 1);
    defer alloc.free(is_comp);
    @memset(is_comp, 0);
    is_comp[0] = 1;
    is_comp[1] = 1;
    var p: usize = 2;
    while (p * p <= n) : (p += 1) {
        if (is_comp[p] == 0) {
            var m = p * p;
            while (m <= n) : (m += p) {
                is_comp[m] = 1;
            }
        }
    }
    var count: u64 = 0;
    var h: u64 = fnv_offset;
    for (2..n + 1) |i| {
        if (is_comp[i] == 0) {
            count += 1;
            h = (h ^ @as(u64, i)) *% fnv_prime;
        }
    }
    return h ^ (count << 32);
}

noinline fn runSortI64(arr: []i64) void {
    std.mem.sort(i64, arr, {}, std.sort.asc(i64));
}

noinline fn runHashMapLookup(alloc: std.mem.Allocator, num_keys: usize, num_lookups: usize) !u64 {
    var m = std.AutoHashMap(u64, u64).init(alloc);
    defer m.deinit();
    try m.ensureTotalCapacity(@intCast(num_keys));

    for (0..num_keys) |i| {
        const k = mixKey(@as(u64, i));
        try m.put(k, k ^ 0x517cc1b727220a95);
    }

    var rng: u64 = 0x123456789abcdef0;
    var acc: u64 = fnv_offset;
    var hits: u64 = 0;
    const span: u64 = @as(u64, num_keys) * 2;
    for (0..num_lookups) |_| {
        rng = rng *% lcg_mul +% lcg_inc;
        const q_idx = rng % span;
        const qk = mixKey(q_idx);
        if (m.get(qk)) |val| {
            acc = (acc ^ val) *% fnv_prime +% 1;
            hits += 1;
        } else {
            acc = (acc ^ qk) *% fnv_prime;
        }
    }
    return acc ^ (hits << 32);
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    var sieve_n: usize = 4_000_000;
    var sort_n: usize = 500_000;
    var map_keys: usize = 100_000;
    var map_lookups: usize = 1_000_000;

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
        sieve_n = 500_000;
        sort_n = 100_000;
        map_keys = 20_000;
        map_lookups = 200_000;
    }

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;

    var t0 = std.Io.Clock.awake.now(io);
    const c_sieve = try runSieve(alloc, sieve_n);
    const d_sieve: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(c_sieve);
    try out.print("RESULT sieve checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_sieve, sieve_n, d_sieve });

    const arr = try alloc.alloc(i64, sort_n);
    defer alloc.free(arr);
    var rng: u64 = 0x9e3779b97f4a7c15;
    for (arr) |*v| {
        rng = rng *% lcg_mul +% lcg_inc;
        v.* = @bitCast(rng ^ (rng >> 33));
    }
    t0 = std.Io.Clock.awake.now(io);
    runSortI64(arr);
    const d_sort: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(arr.ptr);
    var c_sort: u64 = fnv_offset;
    for (arr) |v| {
        c_sort = (c_sort ^ @as(u64, @bitCast(v))) *% fnv_prime;
    }
    try out.print("RESULT sort_i64 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_sort, sort_n, d_sort });

    t0 = std.Io.Clock.awake.now(io);
    const c_map = try runHashMapLookup(alloc, map_keys, map_lookups);
    const d_map: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(c_map);
    try out.print("RESULT hashmap_lookup checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_map, map_keys + map_lookups, d_map });

    const combined = c_sieve ^ c_sort ^ c_map;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
