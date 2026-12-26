package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"math/bits"
	"os"
	"time"
)

//go:noinline
func hwFMALoop(a, b, c []float64, iters int) float64 {
	n := len(a)
	_ = a[n-1]
	_ = b[n-1]
	_ = c[n-1]
	var acc float64
	for k := 0; k < iters; k++ {
		var s float64
		for i := 0; i < n; i++ {
			s = math.FMA(a[i], b[i], s+c[i])
		}
		acc = s
	}
	return acc
}

//go:noinline
func hwBitsLoop(vals []uint64, iters int) uint64 {
	n := len(vals)
	_ = vals[n-1]
	var acc uint64
	for k := 0; k < iters; k++ {
		for i := 0; i < n; i++ {
			v := vals[i] ^ acc
			p := uint64(bits.OnesCount64(v))
			lz := uint64(bits.LeadingZeros64(v | 1))
			tz := uint64(bits.TrailingZeros64(v | (1 << 63)))
			r := bits.RotateLeft64(v, 13)
			acc = (acc ^ r) + (p << 3) + lz + tz
		}
	}
	return acc
}

//go:noinline
func hwCRC32C(table *crc32.Table, buf []byte, iters int) uint32 {
	var crc uint32
	for k := 0; k < iters; k++ {
		crc = crc32.Update(crc, table, buf)
	}
	return crc
}

//go:noinline
func hwSHA256(buf []byte, iters int) uint64 {
	var digest [32]byte
	for k := 0; k < iters; k++ {
		digest = sha256.Sum256(buf)
		buf[0] ^= digest[0]
	}
	return binary.LittleEndian.Uint64(digest[:8])
}

//go:noinline
func hwAESGCM(buf []byte, iters int) uint64 {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i*7 + 3)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	nonce := make([]byte, gcm.NonceSize())
	for i := range nonce {
		nonce[i] = byte(i + 1)
	}
	dst := make([]byte, 0, len(buf)+gcm.Overhead())
	var acc uint64
	for k := 0; k < iters; k++ {
		nonce[0] = byte(k)
		ct := gcm.Seal(dst[:0], nonce, buf, nil)
		acc ^= binary.LittleEndian.Uint64(ct[len(ct)-8:])
	}
	return acc
}

func main() {
	fmaIters := 4000
	bitsIters := 1000
	cryptoIters := 400
	if os.Getenv("BENCH_QUICK") == "1" {
		fmaIters = 600
		bitsIters = 200
		cryptoIters = 80
	}

	const vecN = 2048
	fa := make([]float64, vecN)
	fb := make([]float64, vecN)
	fc := make([]float64, vecN)
	for i := 0; i < vecN; i++ {
		fa[i] = 1.0 + float64(i&7)*0.125
		fb[i] = 0.5 + float64((i*3)&7)*0.25
		fc[i] = float64(i&15) * 0.0625
	}

	const bitsN = 4096
	bvals := make([]uint64, bitsN)
	for i := 0; i < bitsN; i++ {
		bvals[i] = uint64(i+1)*6364136223846793005 + 1442695040888963407
	}

	const bufN = 65536
	payload := make([]byte, bufN)
	for i := 0; i < bufN; i++ {
		payload[i] = byte((i*31 + 17) & 0xff)
	}

	// 1. Hardware FMA
	t0 := time.Now()
	fRes := hwFMALoop(fa, fb, fc, fmaIters)
	dFMA := time.Since(t0)
	cFMA := math.Float64bits(fRes)
	fmt.Printf("RESULT fma_f64 checksum=%016x ops=%d elapsed_ns=%d\n", cFMA, fmaIters*vecN, dFMA.Nanoseconds())

	// 2. Hardware bitmanip (POPCNT/CNT, CLZ, CTZ, ROR)
	t0 = time.Now()
	cBits := hwBitsLoop(bvals, bitsIters)
	dBits := time.Since(t0)
	fmt.Printf("RESULT bits_ops checksum=%016x ops=%d elapsed_ns=%d\n", cBits, bitsIters*bitsN, dBits.Nanoseconds())

	// 3. Hardware CRC32C (Castagnoli)
	castTable := crc32.MakeTable(crc32.Castagnoli)
	t0 = time.Now()
	cCRC := uint64(hwCRC32C(castTable, payload, cryptoIters))
	dCRC := time.Since(t0)
	fmt.Printf("RESULT crc32c checksum=%016x ops=%d elapsed_ns=%d\n", cCRC, cryptoIters*bufN, dCRC.Nanoseconds())

	// 4. Hardware SHA-256
	shaBuf := append([]byte(nil), payload...)
	t0 = time.Now()
	cSHA := hwSHA256(shaBuf, cryptoIters)
	dSHA := time.Since(t0)
	fmt.Printf("RESULT sha256 checksum=%016x ops=%d elapsed_ns=%d\n", cSHA, cryptoIters*bufN, dSHA.Nanoseconds())

	// 5. Hardware AES-GCM
	t0 = time.Now()
	cAES := hwAESGCM(payload, cryptoIters)
	dAES := time.Since(t0)
	fmt.Printf("RESULT aes_gcm checksum=%016x ops=%d elapsed_ns=%d\n", cAES, cryptoIters*bufN, dAES.Nanoseconds())

	// Cross-language checksum covers FMA + bitmanip + CRC32C (shared identically with C).
	// SHA-256 and AES-GCM subcase checksums are verified across Go and LLGo by benchrun.
	combined := cFMA ^ cBits ^ cCRC
	fmt.Printf("CHECKSUM %016x\n", combined)
}
