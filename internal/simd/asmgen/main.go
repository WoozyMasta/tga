// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/tga

// Command asmgen generates the SIMD kernels used by package simd.
//
// It emits ../kernels_amd64.s and ../kernels_stub_amd64.go. Regenerate with:
//
//	make generate
//
// The kernels operate on whole groups of pixels only;
// callers (the Go wrappers in package simd) are responsible
// for feeding a safe pixel count and handling the scalar tail.
package main

import (
	"github.com/mmcloughlin/avo/build"
	"github.com/mmcloughlin/avo/operand"
)

// main configures and runs the SIMD assembly generator.
func main() {
	// Keep the generated assembly out of purego builds.
	// Combined with the _amd64 file suffix
	// the effective constraint is "amd64 && !purego".
	build.ConstraintExpr("!purego")

	// PSHUFB control byte 0x80 selects a zero byte in the destination.
	const z = 0x80

	// 16-byte shuffle masks (one 128-bit register = 4 pixels).
	swapMask16 := constBytes("swapRB32Mask16", []byte{
		2, 1, 0, 3, 6, 5, 4, 7, 10, 9, 8, 11, 14, 13, 12, 15,
	})
	// 32-byte mask for AVX2: the 16-byte pattern repeated per 128-bit lane.
	swapMask32 := constBytes("swapRB32Mask32", []byte{
		2, 1, 0, 3, 6, 5, 4, 7, 10, 9, 8, 11, 14, 13, 12, 15,
		2, 1, 0, 3, 6, 5, 4, 7, 10, 9, 8, 11, 14, 13, 12, 15,
	})
	// BGR(3) -> RGBA(4): gather R,G,B and zero the alpha slot.
	bgrShuf := constBytes("bgrToRGBAShuf", []byte{
		2, 1, 0, z, 5, 4, 3, z, 8, 7, 6, z, 11, 10, 9, z,
	})
	// OR mask that sets every alpha byte to 0xff.
	bgrAlpha := constBytes("bgrToRGBAAlpha", []byte{
		0, 0, 0, 0xff, 0, 0, 0, 0xff, 0, 0, 0, 0xff, 0, 0, 0, 0xff,
	})
	// RGBA(4) -> BGR(3): pack B,G,R for 4 pixels into the low 12 bytes.
	rgbShuf := constBytes("rgbaToBGRShuf", []byte{
		2, 1, 0, 6, 5, 4, 10, 9, 8, 14, 13, 12, z, z, z, z,
	})
	rgb555Mask := constBytes("rgb555Mask", []byte{
		0x1f, 0x00, 0x1f, 0x00, 0x1f, 0x00, 0x1f, 0x00,
		0x1f, 0x00, 0x1f, 0x00, 0x1f, 0x00, 0x1f, 0x00,
	})
	rgb555Alpha := constBytes("rgb555Alpha", []byte{
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	})

	genSwapRB32SSE(swapMask16)
	genSwapRB32AVX2(swapMask32)
	genBGRToRGBASSE(bgrShuf, bgrAlpha)
	genRGBAToBGRSSE(rgbShuf)
	genRGB555ToRGBASSE(rgb555Mask, rgb555Alpha, bgrAlpha)

	build.Generate()
}

// genRGB555ToRGBASSE converts four little-endian RGB555 pixels to opaque RGBA.
func genRGB555ToRGBASSE(mask, alpha, outputAlpha operand.Mem) {
	build.TEXT("rgb555ToRGBASSE", build.NOSPLIT, "func(dst, src *byte, pixels int)")
	build.Pragma("noescape")
	build.Doc("rgb555ToRGBASSE converts RGB555 pixels to opaque RGBA using SSE2; pixels must be a multiple of 4.")

	dst := build.Load(build.Param("dst"), build.GP64())
	src := build.Load(build.Param("src"), build.GP64())
	pixels := build.Load(build.Param("pixels"), build.GP64())

	maskReg := build.XMM()
	build.MOVOU(mask, maskReg)

	alphaReg := build.XMM()
	build.MOVOU(alpha, alphaReg)

	build.Label("loop")
	build.CMPQ(pixels, operand.Imm(4))
	build.JL(operand.LabelRef("done"))

	v := build.XMM()
	build.MOVQ(operand.Mem{Base: src}, v)

	r := build.XMM()
	build.MOVO(v, r)
	build.PSRLW(operand.Imm(10), r)
	build.PAND(maskReg, r)
	build.PSLLW(operand.Imm(3), r)

	rShift := build.XMM()
	build.MOVO(r, rShift)
	build.PSRLW(operand.Imm(5), rShift)
	build.POR(rShift, r)
	build.PACKUSWB(r, r)

	g := build.XMM()
	build.MOVO(v, g)
	build.PSRLW(operand.Imm(5), g)
	build.PAND(maskReg, g)
	build.PSLLW(operand.Imm(3), g)

	gShift := build.XMM()
	build.MOVO(g, gShift)
	build.PSRLW(operand.Imm(5), gShift)
	build.POR(gShift, g)
	build.PACKUSWB(g, g)

	b := build.XMM()
	build.MOVO(v, b)
	build.PAND(maskReg, b)
	build.PSLLW(operand.Imm(3), b)

	bShift := build.XMM()
	build.MOVO(b, bShift)
	build.PSRLW(operand.Imm(5), bShift)
	build.POR(bShift, b)
	build.PACKUSWB(b, b)

	a := build.XMM()
	build.MOVO(alphaReg, a)
	build.PACKUSWB(a, a)

	rg := build.XMM()

	build.PUNPCKLBW(g, r)
	build.PUNPCKLBW(a, b)
	build.MOVO(r, rg)
	build.PUNPCKLWL(b, rg)

	outAlpha := build.XMM()
	build.MOVOU(outputAlpha, outAlpha)
	build.POR(outAlpha, rg)
	build.MOVOU(rg, operand.Mem{Base: dst})

	build.ADDQ(operand.Imm(8), src)
	build.ADDQ(operand.Imm(16), dst)
	build.SUBQ(operand.Imm(4), pixels)
	build.JMP(operand.LabelRef("loop"))

	build.Label("done")
	build.RET()
}

// constBytes defines a read-only data constant and returns its address.
func constBytes(name string, b []byte) operand.Mem {
	return build.ConstData(name, operand.String(string(b)))
}

// genSwapRB32SSE swaps R and B of every RGBA pixel, 4 pixels per iteration.
func genSwapRB32SSE(mask operand.Mem) {
	build.TEXT("swapRB32SSE", build.NOSPLIT, "func(dst, src *byte, pixels int)")
	build.Pragma("noescape")
	build.Doc("swapRB32SSE swaps R<->B in pixels RGBA pixels (pixels must be a multiple of 4) using SSSE3.")

	dst := build.Load(build.Param("dst"), build.GP64())
	src := build.Load(build.Param("src"), build.GP64())
	pixels := build.Load(build.Param("pixels"), build.GP64())

	m := build.XMM()
	build.MOVOU(mask, m)

	build.Label("loop")
	build.CMPQ(pixels, operand.Imm(4))
	build.JL(operand.LabelRef("done"))

	x := build.XMM()
	build.MOVOU(operand.Mem{Base: src}, x)
	build.PSHUFB(m, x)
	build.MOVOU(x, operand.Mem{Base: dst})

	build.ADDQ(operand.Imm(16), src)
	build.ADDQ(operand.Imm(16), dst)
	build.SUBQ(operand.Imm(4), pixels)
	build.JMP(operand.LabelRef("loop"))

	build.Label("done")
	build.RET()
}

// genSwapRB32AVX2 swaps R and B of every RGBA pixel, 8 pixels per iteration.
func genSwapRB32AVX2(mask operand.Mem) {
	build.TEXT("swapRB32AVX2", build.NOSPLIT, "func(dst, src *byte, pixels int)")
	build.Pragma("noescape")
	build.Doc("swapRB32AVX2 swaps R<->B in pixels RGBA pixels (pixels must be a multiple of 8) using AVX2.")

	dst := build.Load(build.Param("dst"), build.GP64())
	src := build.Load(build.Param("src"), build.GP64())
	pixels := build.Load(build.Param("pixels"), build.GP64())

	m := build.YMM()
	build.VMOVDQU(mask, m)

	build.Label("loop")
	build.CMPQ(pixels, operand.Imm(8))
	build.JL(operand.LabelRef("done"))

	y := build.YMM()
	build.VMOVDQU(operand.Mem{Base: src}, y)
	build.VPSHUFB(m, y, y)
	build.VMOVDQU(y, operand.Mem{Base: dst})

	build.ADDQ(operand.Imm(32), src)
	build.ADDQ(operand.Imm(32), dst)
	build.SUBQ(operand.Imm(8), pixels)
	build.JMP(operand.LabelRef("loop"))

	build.Label("done")
	build.VZEROUPPER()
	build.RET()
}

// genBGRToRGBASSE expands BGR (3 bytes) to RGBA (4 bytes), 4 pixels per iteration.
// It reads 16 bytes per group, so the caller must guarantee
// at least 16 readable source bytes for every group it requests.
func genBGRToRGBASSE(shuf, alpha operand.Mem) {
	build.TEXT("bgrToRGBASSE", build.NOSPLIT, "func(dst, src *byte, pixels int)")
	build.Pragma("noescape")
	build.Doc(
		"bgrToRGBASSE converts pixels BGR pixels to RGBA (alpha 0xff) using SSSE3; " +
			"pixels must be a multiple of 4 and the source must hold 16 readable bytes per group.",
	)

	dst := build.Load(build.Param("dst"), build.GP64())
	src := build.Load(build.Param("src"), build.GP64())
	pixels := build.Load(build.Param("pixels"), build.GP64())

	s := build.XMM()
	build.MOVOU(shuf, s)

	a := build.XMM()
	build.MOVOU(alpha, a)

	build.Label("loop")
	build.CMPQ(pixels, operand.Imm(4))
	build.JL(operand.LabelRef("done"))

	x := build.XMM()
	build.MOVOU(operand.Mem{Base: src}, x)
	build.PSHUFB(s, x)
	build.POR(a, x)
	build.MOVOU(x, operand.Mem{Base: dst})

	build.ADDQ(operand.Imm(12), src)
	build.ADDQ(operand.Imm(16), dst)
	build.SUBQ(operand.Imm(4), pixels)
	build.JMP(operand.LabelRef("loop"))

	build.Label("done")
	build.RET()
}

// genRGBAToBGRSSE packs RGBA (4 bytes) to BGR (3 bytes), 4 pixels per iteration.
// It writes 16 bytes per group, so the caller must guarantee
// at least 16 writable destination bytes for every group it requests.
func genRGBAToBGRSSE(shuf operand.Mem) {
	build.TEXT("rgbaToBGRSSE", build.NOSPLIT, "func(dst, src *byte, pixels int)")
	build.Pragma("noescape")
	build.Doc(
		"rgbaToBGRSSE converts pixels RGBA pixels to BGR using SSSE3; " +
			"pixels must be a multiple of 4 and the destination must hold 16 writable bytes per group.",
	)

	dst := build.Load(build.Param("dst"), build.GP64())
	src := build.Load(build.Param("src"), build.GP64())
	pixels := build.Load(build.Param("pixels"), build.GP64())

	s := build.XMM()
	build.MOVOU(shuf, s)

	build.Label("loop")
	build.CMPQ(pixels, operand.Imm(4))
	build.JL(operand.LabelRef("done"))

	x := build.XMM()
	build.MOVOU(operand.Mem{Base: src}, x)
	build.PSHUFB(s, x)
	build.MOVOU(x, operand.Mem{Base: dst})

	build.ADDQ(operand.Imm(16), src)
	build.ADDQ(operand.Imm(12), dst)
	build.SUBQ(operand.Imm(4), pixels)
	build.JMP(operand.LabelRef("loop"))

	build.Label("done")
	build.RET()
}
