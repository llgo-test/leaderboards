const std = @import("std");
const Io = std.Io;

fn UnbufChannel(comptime T: type) type {
    return struct {
        const Self = @This();
        mu: Io.Mutex = .init,
        cv_slot: Io.Condition = .init,
        cv_recv: Io.Condition = .init,
        cv_done: Io.Condition = .init,
        has_val: bool = false,
        val: T = undefined,
        ticket: u64 = 0,
        done_ticket: u64 = 0,

        fn send(self: *Self, io: Io, v: T) void {
            self.mu.lockUncancelable(io);
            defer self.mu.unlock(io);
            while (self.has_val) {
                self.cv_slot.waitUncancelable(io, &self.mu);
            }
            self.val = v;
            self.has_val = true;
            self.ticket += 1;
            const my_ticket = self.ticket;
            self.cv_recv.signal(io);
            while (self.done_ticket < my_ticket) {
                self.cv_done.waitUncancelable(io, &self.mu);
            }
        }

        fn recv(self: *Self, io: Io) T {
            self.mu.lockUncancelable(io);
            defer self.mu.unlock(io);
            while (!self.has_val) {
                self.cv_recv.waitUncancelable(io, &self.mu);
            }
            const out = self.val;
            self.has_val = false;
            self.done_ticket = self.ticket;
            self.cv_done.broadcast(io);
            self.cv_slot.signal(io);
            return out;
        }
    };
}

fn BoundedChannel(comptime T: type, comptime cap: usize) type {
    return struct {
        const Self = @This();
        mu: Io.Mutex = .init,
        cv_not_full: Io.Condition = .init,
        cv_not_empty: Io.Condition = .init,
        buf: [cap]T = undefined,
        head: usize = 0,
        tail: usize = 0,
        count: usize = 0,

        fn send(self: *Self, io: Io, v: T) void {
            self.mu.lockUncancelable(io);
            defer self.mu.unlock(io);
            while (self.count == cap) {
                self.cv_not_full.waitUncancelable(io, &self.mu);
            }
            self.buf[self.tail] = v;
            self.tail = (self.tail + 1) % cap;
            self.count += 1;
            self.cv_not_empty.signal(io);
        }

        fn recv(self: *Self, io: Io) T {
            self.mu.lockUncancelable(io);
            defer self.mu.unlock(io);
            while (self.count == 0) {
                self.cv_not_empty.waitUncancelable(io, &self.mu);
            }
            const out = self.buf[self.head];
            self.head = (self.head + 1) % cap;
            self.count -= 1;
            self.cv_not_full.signal(io);
            return out;
        }
    };
}

fn unbufWorker(io: Io, n: usize, ch1: *UnbufChannel(u64), ch2: *UnbufChannel(u64), done: *BoundedChannel(u64, 1)) void {
    var acc: u64 = 0;
    for (0..n) |_| {
        const v = ch1.recv(io);
        acc +%= v;
        ch2.send(io, v +% 1);
    }
    done.send(io, acc);
}

fn runPingPongUnbuf(io: Io, n: usize) !u64 {
    var ch1: UnbufChannel(u64) = .{};
    var ch2: UnbufChannel(u64) = .{};
    var done: BoundedChannel(u64, 1) = .{};

    const worker = try std.Thread.spawn(.{}, unbufWorker, .{ io, n, &ch1, &ch2, &done });
    var sum: u64 = 0;
    for (0..n) |i| {
        ch1.send(io, @as(u64, @intCast(i + 1)));
        sum +%= ch2.recv(io);
    }
    const acc = done.recv(io);
    worker.join();
    return sum ^ acc;
}

fn bufWorker(io: Io, n: usize, ch1: *BoundedChannel(u64, 64), ch2: *BoundedChannel(u64, 64), done: *BoundedChannel(u64, 1)) void {
    var acc: u64 = 0;
    for (0..n) |_| {
        const v = ch1.recv(io);
        acc +%= v;
        ch2.send(io, v +% 1);
    }
    done.send(io, acc);
}

fn runPingPongBuf64(io: Io, n: usize) !u64 {
    var ch1: BoundedChannel(u64, 64) = .{};
    var ch2: BoundedChannel(u64, 64) = .{};
    var done: BoundedChannel(u64, 1) = .{};

    const worker = try std.Thread.spawn(.{}, bufWorker, .{ io, n, &ch1, &ch2, &done });
    var sum: u64 = 0;
    for (0..n) |i| {
        ch1.send(io, @as(u64, @intCast(i + 1)));
        sum +%= ch2.recv(io);
    }
    const acc = done.recv(io);
    worker.join();
    return sum ^ acc;
}

fn fanoutTask(total: *std.atomic.Value(u64), x: u64) void {
    _ = total.fetchAdd(x *% 3 +% 1, .monotonic);
}

fn runFanout(n: usize) !u64 {
    const wave: usize = 64;
    var total = std.atomic.Value(u64).init(0);
    var threads: [wave]std.Thread = undefined;

    var base: usize = 0;
    while (base < n) : (base += wave) {
        const count = @min(wave, n - base);
        for (0..count) |j| {
            const x: u64 = @intCast(base + j + 1);
            threads[j] = try std.Thread.spawn(.{}, fanoutTask, .{ &total, x });
        }
        for (0..count) |j| {
            threads[j].join();
        }
    }
    return total.load(.monotonic);
}

const ContentionCtx = struct {
    io: Io,
    mu: Io.Mutex = .init,
    mu_count: u64 = 0,
    atom_count: std.atomic.Value(u64) = std.atomic.Value(u64).init(0),
    iters: usize,
};

fn contentionWorker(ctx: *ContentionCtx) void {
    for (0..ctx.iters) |_| {
        ctx.mu.lockUncancelable(ctx.io);
        ctx.mu_count +%= 1;
        ctx.mu.unlock(ctx.io);
        _ = ctx.atom_count.fetchAdd(1, .monotonic);
    }
}

fn runContention(io: Io, comptime workers: usize, iters: usize) !u64 {
    var ctx: ContentionCtx = .{
        .io = io,
        .iters = iters,
    };
    var threads: [workers]std.Thread = undefined;
    for (0..workers) |w| {
        threads[w] = try std.Thread.spawn(.{}, contentionWorker, .{&ctx});
    }
    for (0..workers) |w| {
        threads[w].join();
    }
    return ctx.mu_count *% 1_000_003 +% ctx.atom_count.load(.monotonic);
}

fn elapsedNs(io: Io, t0: Io.Timestamp) i96 {
    const t1 = Io.Clock.awake.now(io);
    return t0.durationTo(t1).nanoseconds;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    var n_ping: usize = 200_000;
    var n_fanout: usize = 20_000;
    var n_cont_iters: usize = 80_000;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            n_ping = 30_000;
            n_fanout = 4_000;
            n_cont_iters = 15_000;
        }
    }

    var out_buf: [1024]u8 = undefined;
    var stdout_w = Io.File.stdout().writer(io, &out_buf);
    const out = &stdout_w.interface;

    var t0 = Io.Clock.awake.now(io);
    const c_p1 = try runPingPongUnbuf(io, n_ping);
    const d_p1 = elapsedNs(io, t0);
    try out.print("RESULT chan_unbuf_p1 checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_p1, n_ping, d_p1 });

    t0 = Io.Clock.awake.now(io);
    const c_pn = try runPingPongUnbuf(io, n_ping);
    const d_pn = elapsedNs(io, t0);
    try out.print("RESULT chan_unbuf_pn checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_pn, n_ping, d_pn });

    t0 = Io.Clock.awake.now(io);
    const c_buf = try runPingPongBuf64(io, n_ping);
    const d_buf = elapsedNs(io, t0);
    try out.print("RESULT chan_buf64_pn checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_buf, n_ping, d_buf });

    t0 = Io.Clock.awake.now(io);
    const c_fan = try runFanout(n_fanout);
    const d_fan = elapsedNs(io, t0);
    try out.print("RESULT goroutine_fanout checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_fan, n_fanout, d_fan });

    const workers: usize = 8;
    t0 = Io.Clock.awake.now(io);
    const c_cont = try runContention(io, workers, n_cont_iters);
    const d_cont = elapsedNs(io, t0);
    try out.print("RESULT mutex_atomic_contention checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_cont, workers * n_cont_iters, d_cont });

    const combined = c_p1 ^ c_pn ^ c_buf ^ c_fan ^ c_cont;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
