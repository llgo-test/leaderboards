//go:build llgo

package main

import "unsafe"

//llgo:cdecl
type benchCallback func(acc uint64, idx uint64, ctx unsafe.Pointer) uint64

//go:linkname cResetNoop C.bench_cffi_reset_noop
func cResetNoop()

//go:linkname cNoop C.bench_cffi_noop
func cNoop()

//go:linkname cNoopCount C.bench_cffi_noop_count
func cNoopCount() uint64

//go:linkname cScalars C.bench_cffi_scalars
func cScalars(a, b, c, d int64, x, y float64) uint64

//go:linkname cStructSlice C.bench_cffi_struct_slice
func cStructSlice(hdr *benchHeader, data *uint64, n uintptr) uint64

//go:linkname cLeafStep C.bench_cffi_leaf_step
func cLeafStep(acc, v uint64) uint64

//go:linkname cCallbackReentry C.bench_cffi_callback_reentry
func cCallbackReentry(n int64, seed uint64, cb benchCallback, ctx unsafe.Pointer) uint64

func llgoReentryCallback(acc, idx uint64, _ unsafe.Pointer) uint64 {
	return cLeafStep(acc^(idx+17), idx+3)
}

func bridgeResetNoop() {
	cResetNoop()
}

func bridgeNoop() {
	cNoop()
}

func bridgeNoopCount() uint64 {
	return cNoopCount()
}

func bridgeScalars(a, b, c, d int64, x, y float64) uint64 {
	return cScalars(a, b, c, d, x, y)
}

func bridgeStructSlice(hdr *benchHeader, data []uint64) uint64 {
	var ptr *uint64
	if len(data) > 0 {
		ptr = &data[0]
	}
	return cStructSlice(hdr, ptr, uintptr(len(data)))
}

func bridgeCallbackReentry(n int64, seed uint64) uint64 {
	return cCallbackReentry(n, seed, llgoReentryCallback, nil)
}
