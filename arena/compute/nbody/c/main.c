#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

#define PI 3.141592653589793
#define SOLAR_MASS (4.0 * PI * PI)
#define DAYS_PER_YR 365.24

typedef struct {
    double x, y, z;
    double vx, vy, vz;
    double mass;
} Body;

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

static void init_bodies(Body b[5]) {
    memset(b, 0, sizeof(Body) * 5);
    b[0].mass = SOLAR_MASS;

    b[1].x = 4.84143144246472090e+00;
    b[1].y = -1.16032004402742839e+00;
    b[1].z = -1.03622044471123109e-01;
    b[1].vx = 1.66007664274403694e-03 * DAYS_PER_YR;
    b[1].vy = 7.69901118419740425e-03 * DAYS_PER_YR;
    b[1].vz = -6.90460016972063023e-05 * DAYS_PER_YR;
    b[1].mass = 9.54791938424326609e-04 * SOLAR_MASS;

    b[2].x = 8.34336671824457987e+00;
    b[2].y = 4.12479856412430479e+00;
    b[2].z = -4.03523417114321381e-01;
    b[2].vx = -2.76742510726862411e-03 * DAYS_PER_YR;
    b[2].vy = 4.99852801234917238e-03 * DAYS_PER_YR;
    b[2].vz = 2.30417297573763929e-05 * DAYS_PER_YR;
    b[2].mass = 2.85885980666130812e-04 * SOLAR_MASS;

    b[3].x = 1.28943695621391310e+01;
    b[3].y = -1.51111514016986312e+01;
    b[3].z = -2.23307578892655734e-01;
    b[3].vx = 2.96460137564761618e-03 * DAYS_PER_YR;
    b[3].vy = 2.37847173959480950e-03 * DAYS_PER_YR;
    b[3].vz = -2.96589568540237556e-05 * DAYS_PER_YR;
    b[3].mass = 4.36624404335156298e-05 * SOLAR_MASS;

    b[4].x = 1.53796971148509165e+01;
    b[4].y = -2.59193146099879641e+01;
    b[4].z = 1.79258772950371181e-01;
    b[4].vx = 2.68067772490389322e-03 * DAYS_PER_YR;
    b[4].vy = 1.62824170038242295e-03 * DAYS_PER_YR;
    b[4].vz = -9.51592254519715870e-05 * DAYS_PER_YR;
    b[4].mass = 5.15138902046611451e-05 * SOLAR_MASS;

    double px = 0.0, py = 0.0, pz = 0.0;
    for (int i = 0; i < 5; i++) {
        px += b[i].vx * b[i].mass;
        py += b[i].vy * b[i].mass;
        pz += b[i].vz * b[i].mass;
    }
    b[0].vx = -px / SOLAR_MASS;
    b[0].vy = -py / SOLAR_MASS;
    b[0].vz = -pz / SOLAR_MASS;
}

__attribute__((noinline))
static void advance(Body b[5], double dt) {
    for (int i = 0; i < 5; i++) {
        Body *bi = &b[i];
        for (int j = i + 1; j < 5; j++) {
            Body *bj = &b[j];
            double dx = bi->x - bj->x;
            double dy = bi->y - bj->y;
            double dz = bi->z - bj->z;
            double d2 = dx * dx + dy * dy + dz * dz;
            double mag = dt / (d2 * sqrt(d2));

            bi->vx -= dx * bj->mass * mag;
            bi->vy -= dy * bj->mass * mag;
            bi->vz -= dz * bj->mass * mag;
            bj->vx += dx * bi->mass * mag;
            bj->vy += dy * bi->mass * mag;
            bj->vz += dz * bi->mass * mag;
        }
    }
    for (int i = 0; i < 5; i++) {
        b[i].x += dt * b[i].vx;
        b[i].y += dt * b[i].vy;
        b[i].z += dt * b[i].vz;
    }
}

static double energy(const Body b[5]) {
    double e = 0.0;
    for (int i = 0; i < 5; i++) {
        const Body *bi = &b[i];
        e += 0.5 * bi->mass * (bi->vx * bi->vx + bi->vy * bi->vy + bi->vz * bi->vz);
        for (int j = i + 1; j < 5; j++) {
            const Body *bj = &b[j];
            double dx = bi->x - bj->x;
            double dy = bi->y - bj->y;
            double dz = bi->z - bj->z;
            e -= (bi->mass * bj->mass) / sqrt(dx * dx + dy * dy + dz * dz);
        }
    }
    return e;
}

int main(int argc, char **argv) {
    int n = 5000000;
    const char *q = getenv("BENCH_QUICK");
    if (q != NULL && strcmp(q, "1") == 0) {
        n = 500000;
    }
    if (argc > 1) {
        int v = atoi(argv[1]);
        if (v > 0) n = v;
    }

    Body sys[5];
    init_bodies(sys);
    double e0 = energy(sys);
    int64_t t0 = now_ns();
    for (int i = 0; i < n; i++) {
        advance(sys, 0.01);
    }
    int64_t elapsed = now_ns() - t0;
    double e1 = energy(sys);

    printf("RESULT nbody checksum=%.9f_%.9f ops=%d elapsed_ns=%lld\n",
           e0, e1, n, (long long)elapsed);
    printf("CHECKSUM %.9f_%.9f\n", e0, e1);
    return 0;
}
