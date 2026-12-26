#include <array>
#include <chrono>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>

namespace {

constexpr double kPi = 3.141592653589793;
constexpr double kSolarMass = 4.0 * kPi * kPi;
constexpr double kDaysPerYr = 365.24;

struct Body {
    double x = 0.0, y = 0.0, z = 0.0;
    double vx = 0.0, vy = 0.0, vz = 0.0;
    double mass = 0.0;
};

std::array<Body, 5> init_bodies() {
    std::array<Body, 5> b{};
    b[0].mass = kSolarMass;

    b[1] = {
        4.84143144246472090e+00, -1.16032004402742839e+00, -1.03622044471123109e-01,
        1.66007664274403694e-03 * kDaysPerYr, 7.69901118419740425e-03 * kDaysPerYr,
        -6.90460016972063023e-05 * kDaysPerYr, 9.54791938424326609e-04 * kSolarMass
    };
    b[2] = {
        8.34336671824457987e+00, 4.12479856412430479e+00, -4.03523417114321381e-01,
        -2.76742510726862411e-03 * kDaysPerYr, 4.99852801234917238e-03 * kDaysPerYr,
        2.30417297573763929e-05 * kDaysPerYr, 2.85885980666130812e-04 * kSolarMass
    };
    b[3] = {
        1.28943695621391310e+01, -1.51111514016986312e+01, -2.23307578892655734e-01,
        2.96460137564761618e-03 * kDaysPerYr, 2.37847173959480950e-03 * kDaysPerYr,
        -2.96589568540237556e-05 * kDaysPerYr, 4.36624404335156298e-05 * kSolarMass
    };
    b[4] = {
        1.53796971148509165e+01, -2.59193146099879641e+01, 1.79258772950371181e-01,
        2.68067772490389322e-03 * kDaysPerYr, 1.62824170038242295e-03 * kDaysPerYr,
        -9.51592254519715870e-05 * kDaysPerYr, 5.15138902046611451e-05 * kSolarMass
    };

    double px = 0.0, py = 0.0, pz = 0.0;
    for (const auto& body : b) {
        px += body.vx * body.mass;
        py += body.vy * body.mass;
        pz += body.vz * body.mass;
    }
    b[0].vx = -px / kSolarMass;
    b[0].vy = -py / kSolarMass;
    b[0].vz = -pz / kSolarMass;
    return b;
}

__attribute__((noinline))
void advance(std::array<Body, 5>& b, double dt) {
    for (int i = 0; i < 5; i++) {
        Body& bi = b[i];
        for (int j = i + 1; j < 5; j++) {
            Body& bj = b[j];
            double dx = bi.x - bj.x;
            double dy = bi.y - bj.y;
            double dz = bi.z - bj.z;
            double d2 = dx * dx + dy * dy + dz * dz;
            double mag = dt / (d2 * std::sqrt(d2));

            bi.vx -= dx * bj.mass * mag;
            bi.vy -= dy * bj.mass * mag;
            bi.vz -= dz * bj.mass * mag;
            bj.vx += dx * bi.mass * mag;
            bj.vy += dy * bi.mass * mag;
            bj.vz += dz * bi.mass * mag;
        }
    }
    for (int i = 0; i < 5; i++) {
        b[i].x += dt * b[i].vx;
        b[i].y += dt * b[i].vy;
        b[i].z += dt * b[i].vz;
    }
}

double energy(const std::array<Body, 5>& b) {
    double e = 0.0;
    for (int i = 0; i < 5; i++) {
        const Body& bi = b[i];
        e += 0.5 * bi.mass * (bi.vx * bi.vx + bi.vy * bi.vy + bi.vz * bi.vz);
        for (int j = i + 1; j < 5; j++) {
            const Body& bj = b[j];
            double dx = bi.x - bj.x;
            double dy = bi.y - bj.y;
            double dz = bi.z - bj.z;
            e -= (bi.mass * bj.mass) / std::sqrt(dx * dx + dy * dy + dz * dz);
        }
    }
    return e;
}

} // namespace

int main(int argc, char** argv) {
    int n = 5000000;
    const char* q = std::getenv("BENCH_QUICK");
    if (q != nullptr && std::strcmp(q, "1") == 0) {
        n = 500000;
    }
    if (argc > 1) {
        int v = std::atoi(argv[1]);
        if (v > 0) n = v;
    }

    auto sys = init_bodies();
    double e0 = energy(sys);
    auto t0 = std::chrono::steady_clock::now();
    for (int i = 0; i < n; i++) {
        advance(sys, 0.01);
    }
    auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - t0).count();
    double e1 = energy(sys);

    std::printf("RESULT nbody checksum=%.9f_%.9f ops=%d elapsed_ns=%lld\n",
                e0, e1, n, static_cast<long long>(elapsed));
    std::printf("CHECKSUM %.9f_%.9f\n", e0, e1);
    return 0;
}
