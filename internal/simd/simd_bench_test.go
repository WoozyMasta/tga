// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/tga

package simd

import "testing"

// benchmarkPixels is the number of pixels used by SIMD conversion benchmarks.
const benchmarkPixels = 1920

// BenchmarkBGRToRGBA measures the dispatched BGR-to-RGBA conversion
// on a representative scanline-sized buffer.
func BenchmarkBGRToRGBA(b *testing.B) {
	dst, src := benchmarkBuffers(3, 4)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		BGRToRGBA(dst, src)
	}

	reportMPixPerSecond(b)
}

// BenchmarkSwapRB32 measures the dispatched four-byte channel swap.
func BenchmarkSwapRB32(b *testing.B) {
	dst, src := benchmarkBuffers(4, 4)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		SwapRB32(dst, src)
	}

	reportMPixPerSecond(b)
}

// BenchmarkRGBAToBGR measures the dispatched RGBA-to-BGR conversion.
func BenchmarkRGBAToBGR(b *testing.B) {
	dst, src := benchmarkBuffers(4, 3)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		RGBAToBGR(dst, src)
	}

	reportMPixPerSecond(b)
}

// BenchmarkRGB555ToRGBA measures RGB555 expansion on a representative scanline.
func BenchmarkRGB555ToRGBA(b *testing.B) {
	dst, src := benchmarkBuffers(2, 4)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		RGB555ToRGBA(dst, src)
	}

	reportMPixPerSecond(b)
}

// reportMPixPerSecond reports throughput using benchmarkPixels as the image width.
func reportMPixPerSecond(b *testing.B) {
	b.StopTimer()

	mpixPerSecond := float64(benchmarkPixels) * float64(b.N) / b.Elapsed().Seconds() / 1e6
	b.ReportMetric(mpixPerSecond, "MPix/s")
}

// benchmarkBuffers returns reusable source and destination scanline buffers.
func benchmarkBuffers(bytesPerSourcePixel, bytesPerDestinationPixel int) ([]byte, []byte) {
	src := make([]byte, benchmarkPixels*bytesPerSourcePixel)
	dst := make([]byte, benchmarkPixels*bytesPerDestinationPixel)

	for i := range src {
		src[i] = byte(i*31 + 7)
	}

	return dst, src
}
