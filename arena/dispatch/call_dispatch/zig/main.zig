const std = @import("std");

const step_mul: u64 = 6364136223846793005;

noinline fn stepDirect(acc: u64, x: u64) u64 {
    return acc *% step_mul +% x +% 1;
}

const StepFn = *const fn (u64, u64) u64;

const BiasEnv = struct {
    b1: u64,
    b2: u64,
};

const Closure = struct {
    fn_ptr: *const fn (*const anyopaque, u64, u64) u64,
    env: *const anyopaque,
};

noinline fn closureBody(env_ptr: *const anyopaque, acc: u64, x: u64) u64 {
    const e: *const BiasEnv = @ptrCast(@alignCast(env_ptr));
    return acc *% step_mul +% x +% e.b1 +% e.b2;
}

noinline fn runClosure(n: usize, c: Closure) u64 {
    var acc: u64 = 1;
    for (0..n) |i| {
        acc = c.fn_ptr(c.env, acc, @as(u64, i));
    }
    return acc;
}

const VTable = struct {
    step: *const fn (*const anyopaque, u64, u64) u64,
};

const Stepper = struct {
    ptr: *const anyopaque,
    vtable: *const VTable,

    inline fn step(self: Stepper, acc: u64, x: u64) u64 {
        return self.vtable.step(self.ptr, acc, x);
    }
};

fn MegaImpl(comptime bias: u64) type {
    return struct {
        const Self = @This();
        k: u64,

        noinline fn stepImpl(ptr: *const anyopaque, acc: u64, x: u64) u64 {
            const self: *const Self = @ptrCast(@alignCast(ptr));
            return acc *% step_mul +% x +% self.k +% bias;
        }

        const vtable = VTable{ .step = stepImpl };

        fn stepper(self: *const Self) Stepper {
            return .{ .ptr = self, .vtable = &vtable };
        }
    };
}

const Mega0 = MegaImpl(0);
const Mega1 = MegaImpl(1);
const Mega2 = MegaImpl(2);
const Mega3 = MegaImpl(3);
const Mega4 = MegaImpl(4);
const Mega5 = MegaImpl(5);
const Mega6 = MegaImpl(6);
const Mega7 = MegaImpl(7);

noinline fn runMonoIface(n: usize, s: Stepper) u64 {
    var acc: u64 = 1;
    for (0..n) |i| {
        acc = s.step(acc, @as(u64, i));
    }
    return acc;
}

noinline fn runMegaIface(n: usize, table: []const Stepper) u64 {
    var acc: u64 = 1;
    const mask = table.len - 1;
    for (0..n) |i| {
        acc = table[i & mask].step(acc, @as(u64, i));
    }
    return acc;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const alloc = init.gpa;
    var n: usize = 20_000_000;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            n = 2_000_000;
        }
    }

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;

    // 1. Direct call
    var t0 = std.Io.Clock.awake.now(io);
    var c_direct: u64 = 1;
    for (0..n) |i| {
        c_direct = stepDirect(c_direct, @as(u64, i));
    }
    const d_direct: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT direct checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_direct, n, d_direct });

    // 2. Indirect function pointer
    var fn_ptr: StepFn = &stepDirect;
    std.mem.doNotOptimizeAway(&fn_ptr);
    t0 = std.Io.Clock.awake.now(io);
    var c_func_ptr: u64 = 1;
    for (0..n) |i| {
        c_func_ptr = fn_ptr(c_func_ptr, @as(u64, i));
    }
    const d_func_ptr: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT func_ptr checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_func_ptr, n, d_func_ptr });

    // 3. Non-escaping closure (stack env)
    var stack_env = BiasEnv{ .b1 = 3, .b2 = 4 };
    var nonesc = Closure{ .fn_ptr = &closureBody, .env = &stack_env };
    std.mem.doNotOptimizeAway(&nonesc);
    t0 = std.Io.Clock.awake.now(io);
    const c_nonesc = runClosure(n, nonesc);
    const d_nonesc: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT closure_nonescape checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_nonesc, n, d_nonesc });

    // 4. Escaping closure (heap env)
    const heap_env = try alloc.create(BiasEnv);
    defer alloc.destroy(heap_env);
    heap_env.* = .{ .b1 = 5, .b2 = 6 };
    var esc = Closure{ .fn_ptr = &closureBody, .env = heap_env };
    std.mem.doNotOptimizeAway(&esc);
    t0 = std.Io.Clock.awake.now(io);
    const c_esc = runClosure(n, esc);
    const d_esc: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT closure_escape checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_esc, n, d_esc });

    // 5. Monomorphic vtable interface
    const mono_data = Mega0{ .k = 3 };
    var mono = mono_data.stepper();
    std.mem.doNotOptimizeAway(&mono);
    t0 = std.Io.Clock.awake.now(io);
    const c_mono = runMonoIface(n, mono);
    const d_mono: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT iface_mono checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_mono, n, d_mono });

    // 6. Megamorphic vtable interface (8 distinct concrete types)
    const m0 = Mega0{ .k = 1 };
    const m1 = Mega1{ .k = 1 };
    const m2 = Mega2{ .k = 1 };
    const m3 = Mega3{ .k = 1 };
    const m4 = Mega4{ .k = 1 };
    const m5 = Mega5{ .k = 1 };
    const m6 = Mega6{ .k = 1 };
    const m7 = Mega7{ .k = 1 };
    const impls = [8]Stepper{
        m0.stepper(), m1.stepper(), m2.stepper(), m3.stepper(),
        m4.stepper(), m5.stepper(), m6.stepper(), m7.stepper(),
    };
    var table: [4096]Stepper = undefined;
    var rng: u64 = 0x123456789abcdef0;
    for (&table) |*slot| {
        rng = rng *% step_mul +% 1442695040888963407;
        slot.* = impls[@intCast((rng >> 61) & 7)];
    }
    std.mem.doNotOptimizeAway(&table);
    t0 = std.Io.Clock.awake.now(io);
    const c_mega = runMegaIface(n, &table);
    const d_mega: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    try out.print("RESULT iface_mega checksum={x:0>16} ops={d} elapsed_ns={d}\n", .{ c_mega, n, d_mega });

    const combined = c_direct ^ c_func_ptr ^ c_nonesc ^ c_esc ^ c_mono ^ c_mega;
    try out.print("CHECKSUM {x:0>16}\n", .{combined});
    try out.flush();
}
