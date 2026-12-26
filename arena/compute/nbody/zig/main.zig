const std = @import("std");

const pi: f64 = 3.141592653589793;
const solar_mass: f64 = 4.0 * pi * pi;
const days_per_yr: f64 = 365.24;

const Body = struct {
    x: f64 = 0.0,
    y: f64 = 0.0,
    z: f64 = 0.0,
    vx: f64 = 0.0,
    vy: f64 = 0.0,
    vz: f64 = 0.0,
    mass: f64 = 0.0,
};

fn initBodies() [5]Body {
    var b = [_]Body{
        .{ .mass = solar_mass },
        .{
            .x = 4.84143144246472090e+00,
            .y = -1.16032004402742839e+00,
            .z = -1.03622044471123109e-01,
            .vx = 1.66007664274403694e-03 * days_per_yr,
            .vy = 7.69901118419740425e-03 * days_per_yr,
            .vz = -6.90460016972063023e-05 * days_per_yr,
            .mass = 9.54791938424326609e-04 * solar_mass,
        },
        .{
            .x = 8.34336671824457987e+00,
            .y = 4.12479856412430479e+00,
            .z = -4.03523417114321381e-01,
            .vx = -2.76742510726862411e-03 * days_per_yr,
            .vy = 4.99852801234917238e-03 * days_per_yr,
            .vz = 2.30417297573763929e-05 * days_per_yr,
            .mass = 2.85885980666130812e-04 * solar_mass,
        },
        .{
            .x = 1.28943695621391310e+01,
            .y = -1.51111514016986312e+01,
            .z = -2.23307578892655734e-01,
            .vx = 2.96460137564761618e-03 * days_per_yr,
            .vy = 2.37847173959480950e-03 * days_per_yr,
            .vz = -2.96589568540237556e-05 * days_per_yr,
            .mass = 4.36624404335156298e-05 * solar_mass,
        },
        .{
            .x = 1.53796971148509165e+01,
            .y = -2.59193146099879641e+01,
            .z = 1.79258772950371181e-01,
            .vx = 2.68067772490389322e-03 * days_per_yr,
            .vy = 1.62824170038242295e-03 * days_per_yr,
            .vz = -9.51592254519715870e-05 * days_per_yr,
            .mass = 5.15138902046611451e-05 * solar_mass,
        },
    };
    var px: f64 = 0.0;
    var py: f64 = 0.0;
    var pz: f64 = 0.0;
    for (b) |body| {
        px += body.vx * body.mass;
        py += body.vy * body.mass;
        pz += body.vz * body.mass;
    }
    b[0].vx = -px / solar_mass;
    b[0].vy = -py / solar_mass;
    b[0].vz = -pz / solar_mass;
    return b;
}

noinline fn advance(b: *[5]Body, dt: f64) void {
    for (0..5) |i| {
        const bi = &b[i];
        for (i + 1..5) |j| {
            const bj = &b[j];
            const dx = bi.x - bj.x;
            const dy = bi.y - bj.y;
            const dz = bi.z - bj.z;
            const d2 = dx * dx + dy * dy + dz * dz;
            const mag = dt / (d2 * @sqrt(d2));

            bi.vx -= dx * bj.mass * mag;
            bi.vy -= dy * bj.mass * mag;
            bi.vz -= dz * bj.mass * mag;
            bj.vx += dx * bi.mass * mag;
            bj.vy += dy * bi.mass * mag;
            bj.vz += dz * bi.mass * mag;
        }
    }
    for (b) |*body| {
        body.x += dt * body.vx;
        body.y += dt * body.vy;
        body.z += dt * body.vz;
    }
}

fn energy(b: *const [5]Body) f64 {
    var e: f64 = 0.0;
    for (0..5) |i| {
        const bi = &b[i];
        e += 0.5 * bi.mass * (bi.vx * bi.vx + bi.vy * bi.vy + bi.vz * bi.vz);
        for (i + 1..5) |j| {
            const bj = &b[j];
            const dx = bi.x - bj.x;
            const dy = bi.y - bj.y;
            const dz = bi.z - bj.z;
            e -= (bi.mass * bj.mass) / @sqrt(dx * dx + dy * dy + dz * dz);
        }
    }
    return e;
}

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    var n: usize = 5_000_000;
    if (init.environ_map.get("BENCH_QUICK")) |q| {
        if (std.mem.eql(u8, q, "1")) {
            n = 500_000;
        }
    }
    var args_it = try std.process.Args.Iterator.initAllocator(init.minimal.args, init.gpa);
    defer args_it.deinit();
    _ = args_it.next();
    if (args_it.next()) |arg| {
        if (std.fmt.parseInt(usize, arg, 10)) |v| {
            if (v > 0) n = v;
        } else |_| {}
    }

    var sys = initBodies();
    const e0 = energy(&sys);
    const t0 = std.Io.Clock.awake.now(io);
    for (0..n) |_| {
        advance(&sys, 0.01);
    }
    const elapsed_ns: i64 = @intCast(t0.durationTo(std.Io.Clock.awake.now(io)).nanoseconds);
    std.mem.doNotOptimizeAway(&sys);
    const e1 = energy(&sys);

    var stdout_buf: [4096]u8 = undefined;
    var stdout_w = std.Io.File.stdout().writer(io, &stdout_buf);
    const out = &stdout_w.interface;
    try out.print("RESULT nbody checksum={d:.9}_{d:.9} ops={d} elapsed_ns={d}\n", .{ e0, e1, n, elapsed_ns });
    try out.print("CHECKSUM {d:.9}_{d:.9}\n", .{ e0, e1 });
    try out.flush();
}
