// arena/compute/nbody/grace/main.grace
use std.math
use std.str
use std.sys
use std.time

fn fmt_fixed9(v: f64) -> str {
    var neg: i64 = 0
    var a = v
    if a < 0.0 {
        neg = 1
        a = -a
    }
    let scaled = math.round(a * 1.0e9) as i64
    let whole = scaled / 1_000_000_000
    let frac = scaled % 1_000_000_000
    var fstr = str.from_i64(frac)
    while str.len(fstr) < 9 {
        fstr = "0" + fstr
    }
    if neg == 1 {
        "-" + str.from_i64(whole) + "." + fstr
    } else {
        str.from_i64(whole) + "." + fstr
    }
}

fn advance(mut x: Vec[f64], mut y: Vec[f64], mut z: Vec[f64], mut vx: Vec[f64], mut vy: Vec[f64], mut vz: Vec[f64], mass: Vec[f64], dt: f64) {
    for i in 0..5 {
        var j: i64 = i + 1
        while j < 5 {
            let dx = x[i] - x[j]
            let dy = y[i] - y[j]
            let dz = z[i] - z[j]
            let d2 = dx * dx + dy * dy + dz * dz
            let mag = dt / (d2 * math.sqrt(d2))
            let mj = mass[j] * mag
            let mi = mass[i] * mag
            vx[i] -= dx * mj
            vy[i] -= dy * mj
            vz[i] -= dz * mj
            vx[j] += dx * mi
            vy[j] += dy * mi
            vz[j] += dz * mi
            j += 1
        }
    }
    for i in 0..5 {
        x[i] += dt * vx[i]
        y[i] += dt * vy[i]
        z[i] += dt * vz[i]
    }
}

fn energy(x: Vec[f64], y: Vec[f64], z: Vec[f64], vx: Vec[f64], vy: Vec[f64], vz: Vec[f64], mass: Vec[f64]) -> f64 {
    var e: f64 = 0.0
    for i in 0..5 {
        e += 0.5 * mass[i] * (vx[i] * vx[i] + vy[i] * vy[i] + vz[i] * vz[i])
        var j: i64 = i + 1
        while j < 5 {
            let dx = x[i] - x[j]
            let dy = y[i] - y[j]
            let dz = z[i] - z[j]
            e -= (mass[i] * mass[j]) / math.sqrt(dx * dx + dy * dy + dz * dz)
            j += 1
        }
    }
    e
}

pub fn main() -> i64 {
    var n: i64 = 5_000_000
    if str.eq(sys.env("BENCH_QUICK"), "1") {
        n = 500_000
    }
    if sys.argc() > 1 {
        let parsed = str.parse_i64_or(sys.arg(1), 0)
        if parsed > 0 { n = parsed }
    }
    let pi: f64 = 3.141592653589793
    let solar_mass: f64 = 4.0 * pi * pi
    let dpy: f64 = 365.24

    var x = Vec[f64].zeroed(5)
    var y = Vec[f64].zeroed(5)
    var z = Vec[f64].zeroed(5)
    var vx = Vec[f64].zeroed(5)
    var vy = Vec[f64].zeroed(5)
    var vz = Vec[f64].zeroed(5)
    var mass = Vec[f64].zeroed(5)

    x[0] = 0.0; x[1] = 4.84143144246472090e+00; x[2] = 8.34336671824457987e+00; x[3] = 1.28943695621391310e+01; x[4] = 1.53796971148509165e+01
    y[0] = 0.0; y[1] = -1.16032004402742839e+00; y[2] = 4.12479856412430479e+00; y[3] = -1.51111514016986312e+01; y[4] = -2.59193146099879641e+01
    z[0] = 0.0; z[1] = -1.03622044471123109e-01; z[2] = -4.03523417114321381e-01; z[3] = -2.23307578892655734e-01; z[4] = 1.79258772950371181e-01
    vx[0] = 0.0; vx[1] = 1.66007664274403694e-03 * dpy; vx[2] = -2.76742510726862411e-03 * dpy; vx[3] = 2.96460137564761618e-03 * dpy; vx[4] = 2.68067772490389322e-03 * dpy
    vy[0] = 0.0; vy[1] = 7.69901118419740425e-03 * dpy; vy[2] = 4.99852801234917238e-03 * dpy; vy[3] = 2.37847173959480950e-03 * dpy; vy[4] = 1.62824170038242295e-03 * dpy
    vz[0] = 0.0; vz[1] = -6.90460016972063023e-05 * dpy; vz[2] = 2.30417297573763929e-05 * dpy; vz[3] = -2.96589568540237556e-05 * dpy; vz[4] = -9.51592254519715870e-05 * dpy
    mass[0] = solar_mass; mass[1] = 9.54791938424326609e-04 * solar_mass; mass[2] = 2.85885980666130812e-04 * solar_mass; mass[3] = 4.36624404335156298e-05 * solar_mass; mass[4] = 5.15138902046611451e-05 * solar_mass

    var px: f64 = 0.0
    var py: f64 = 0.0
    var pz: f64 = 0.0
    for i in 0..5 {
        px += vx[i] * mass[i]
        py += vy[i] * mass[i]
        pz += vz[i] * mass[i]
    }
    vx[0] = -px / solar_mass
    vy[0] = -py / solar_mass
    vz[0] = -pz / solar_mass

    let e0 = energy(x, y, z, vx, vy, vz, mass)
    let t0 = time.now_ns()
    for _ in 0..n {
        advance(mut x, mut y, mut z, mut vx, mut vy, mut vz, mass, 0.01)
    }
    let elapsed = time.now_ns() - t0
    let e1 = energy(x, y, z, vx, vy, vz, mass)

    let chk = fmt_fixed9(e0) + "_" + fmt_fixed9(e1)
    println("RESULT nbody checksum=" + chk + " ops=" + str.from_i64(n) + " elapsed_ns=" + str.from_i64(elapsed))
    println("CHECKSUM " + chk)
    0
}
