// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/tga

package tga

import (
	"bytes"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"
)

const (
	// maxFuzzPixels caps the image size the fuzzer is allowed to request.
	maxFuzzPixels = 1 << 22
	// maxFuzzDecodedBytes limits expanded pixel storage in decoder fuzz targets.
	maxFuzzDecodedBytes = 16 << 20
	// maxFuzzMetadataBytes limits expanded TGA 2.0 data in metadata fuzzing.
	maxFuzzMetadataBytes = 4 << 20
)

// FuzzParseHeader asserts that arbitrary fixed-size headers never panic
// while being parsed and validated.
func FuzzParseHeader(f *testing.F) {
	f.Add(makeRawTGA24(1, 1, true)[:headerSize])
	f.Fuzz(func(_ *testing.T, data []byte) {
		var raw [headerSize]byte

		copy(raw[:], data)

		_, _ = parseHeader(raw)
	})
}

// FuzzPaletteIndex checks the normalization boundary for arbitrary palette
// origins and lengths without allocating a decoded image.
func FuzzPaletteIndex(f *testing.F) {
	f.Add(byte(0), uint8(0), uint8(1))
	f.Add(byte(255), uint8(255), uint8(1))
	f.Fuzz(func(_ *testing.T, index byte, start, length uint8) {
		_, _ = normalizePaletteIndex(index, int(start), int(length))
	})
}

// FuzzDecodeWithMetadata exercises footer, offset, extension,
// and thumbnail parsing with the same bounded input used by the ordinary decoder fuzzer.
func FuzzDecodeWithMetadata(f *testing.F) {
	addTGASeeds(f)
	f.Fuzz(func(_ *testing.T, data []byte) {
		if len(data) > 1<<20 || declaredPixels(data) > maxFuzzPixels {
			return
		}

		_, _, _ = DecodeWithMetadataOptions(bytes.NewReader(data), DecodeOptions{
			MaxPixels:        maxFuzzPixels,
			MaxDecodedBytes:  maxFuzzDecodedBytes,
			MaxMetadataBytes: maxFuzzMetadataBytes,
		})
	})
}

// FuzzRoundTripBounded generates small images from fuzz bytes
// and verifies that encoding followed by decoding remains bounded and panic-free.
func FuzzRoundTripBounded(f *testing.F) {
	f.Add([]byte{4, 3, 17, 29, 41, 53})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			t.Skip()
		}

		w := int(data[0]%32) + 1
		h := int(data[1]%32) + 1
		img := image.NewNRGBA(image.Rect(0, 0, w, h))

		for i := range img.Pix {
			img.Pix[i] = data[(i+2)%len(data)]
		}

		var buf bytes.Buffer

		if err := Encode(&buf, img); err != nil {
			t.Fatalf("Encode: %v", err)
		}

		decoded, err := Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("Decode encoded image: %v", err)
		}

		if decoded.Bounds().Dx() != w || decoded.Bounds().Dy() != h {
			t.Fatalf("decoded bounds=%v, want %dx%d", decoded.Bounds(), w, h)
		}
	})
}

// FuzzDecode asserts that Decode never panics on arbitrary input,
// and that any image it does return is self-consistent and safe to use
// (bounds, pixel access, and re-encoding must not panic either).
func FuzzDecode(f *testing.F) {
	addTGASeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		if declaredPixels(data) > maxFuzzPixels {
			return // intentional huge allocation, not a logic bug
		}

		img, err := DecodeWithOptions(bytes.NewReader(data), DecodeOptions{
			MaxPixels:       maxFuzzPixels,
			MaxDecodedBytes: maxFuzzDecodedBytes,
		})
		if err != nil {
			return // malformed input is expected to error, not panic
		}

		b := img.Bounds()
		if b.Dx() <= 0 || b.Dy() <= 0 {
			t.Fatalf("decoded image has non-positive bounds: %v", b)
		}

		// Touch the corners to surface any lazy out-of-bounds access.
		_ = img.At(b.Min.X, b.Min.Y)
		_ = img.At(b.Max.X-1, b.Max.Y-1)

		// Re-encoding the decoder's own output must not panic; an error is fine.
		_ = Encode(io.Discard, img)
	})
}

// FuzzDecodeConfig asserts that DecodeConfig never panics on arbitrary input.
func FuzzDecodeConfig(f *testing.F) {
	addTGASeeds(f)
	f.Fuzz(func(_ *testing.T, data []byte) {
		_, _ = DecodeConfig(bytes.NewReader(data))
	})
}

// TestDeclaredPixelsWideArithmetic checks the full 16-bit dimension product.
func TestDeclaredPixelsWideArithmetic(t *testing.T) {
	data := make([]byte, headerSize)
	data[12], data[13], data[14], data[15] = 0xff, 0xff, 0xff, 0xff

	const want = uint64(65535) * 65535

	if got := declaredPixels(data); got != want {
		t.Fatalf("declaredPixels() = %d, want %d", got, want)
	}
}

// declaredPixels parses width*height from a TGA header, or 0 if too short.
func declaredPixels(data []byte) uint64 {
	if len(data) < headerSize {
		return 0
	}

	w := uint64(data[12]) | uint64(data[13])<<8
	h := uint64(data[14]) | uint64(data[15])<<8

	return w * h
}

// addTGASeeds seeds f with every testdata/*.tga file
// plus a couple of tiny synthetic headers,
// so the fuzzer starts from structurally valid inputs.
func addTGASeeds(f *testing.F) {
	f.Add(makeRawTGA24(2, 2, true))
	f.Add(makeRawTGA24(4, 4, false))
	f.Add(makeConformanceTrueColor(16, true, maskOriginTop|maskOriginRight))
	f.Add(makeConformanceGray(16, true, maskOriginTop))
	f.Add(makeConformancePaletted(true, maskOriginRight))

	entries, err := os.ReadDir("testdata")
	if err != nil {
		return
	}

	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".tga" {
			continue
		}

		data, err := os.ReadFile(filepath.Join("testdata", e.Name()))
		if err != nil {
			continue
		}

		f.Add(data)
	}
}
