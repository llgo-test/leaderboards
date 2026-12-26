//go:build !llgo

package main

/*
#include "bench_cffi.h"

extern uint64_t goCFFIReentryCallback(uint64_t acc, uint64_t idx, void *ctx);

static uint64_t run_reentry_cgo(int64_t n, uint64_t seed) {
    return bench_cffi_callback_reentry(n, seed, goCFFIReentryCallback, NULL);
}
*/
import "C"
import "unsafe"

//export goCFFIReentryCallback
func goCFFIReentryCallback(acc C.uint64_t, idx C.uint64_t, _ unsafe.Pointer) C.uint64_t {
	return C.bench_cffi_leaf_step(acc^(idx+17), idx+3)
}

func bridgeResetNoop() {
	C.bench_cffi_reset_noop()
}

func bridgeNoop() {
	C.bench_cffi_noop()
}

func bridgeNoopCount() uint64 {
	return uint64(C.bench_cffi_noop_count())
}

func bridgeScalars(a, b, c, d int64, x, y float64) uint64 {
	return uint64(C.bench_cffi_scalars(C.int64_t(a), C.int64_t(b), C.int64_t(c), C.int64_t(d), C.double(x), C.double(y)))
}

func bridgeStructSlice(hdr *benchHeader, data []uint64) uint64 {
	var ptr *C.uint64_t
	if len(data) > 0 {
		ptr = (*C.uint64_t)(unsafe.Pointer(&data[0]))
	}
	return uint64(C.bench_cffi_struct_slice((*C.BenchHeader)(unsafe.Pointer(hdr)), ptr, C.size_t(len(data))))
}

func bridgeCallbackReentry(n int64, seed uint64) uint64 {
	return uint64(C.run_reentry_cgo(C.int64_t(n), C.uint64_t(seed)))
}
