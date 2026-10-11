// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/tga

//go:build amd64 && !purego

package simd

import "strings"

// cpuidLeafMaxBasic and related constants identify CPUID leaves
// used to query the maximum basic leaf and x86 features.
const (
	cpuidLeafMaxBasic      uint32 = 0
	cpuidLeafBasicFeatures uint32 = 1
	cpuidLeafStructured    uint32 = 7
)

// cpuidFeatureSSSE3 and related constants identify feature bits
// required to dispatch the amd64 SIMD kernels safely.
const (
	cpuidFeatureSSSE3   uint32 = 1 << 9
	cpuidFeatureXSAVE   uint32 = 1 << 26
	cpuidFeatureOSXSAVE uint32 = 1 << 27
	cpuidFeatureAVX     uint32 = 1 << 28
	cpuidFeatureAVX2    uint32 = 1 << 5
	xcr0AVXState        uint32 = 1<<1 | 1<<2
)

// cpuid reads the requested CPUID leaf and subleaf.
func cpuid(leaf, subleaf uint32) (eax, ebx, ecx, edx uint32)

// xgetbv reads the requested extended control register.
func xgetbv(index uint32) (eax, edx uint32)

// detectCPUFeatures detects the SSSE3 and AVX2 features used by the kernels.
// XGETBV is called only after CPUID reports XSAVE, OSXSAVE, and AVX support.
func detectCPUFeatures(
	queryCPUID func(leaf, subleaf uint32) (eax, ebx, ecx, edx uint32),
	queryXGETBV func(index uint32) (eax, edx uint32),
	godebug string,
) (ssse3, avx2 bool) {
	maxBasicLeaf, _, _, _ := queryCPUID(cpuidLeafMaxBasic, 0)
	if maxBasicLeaf < cpuidLeafBasicFeatures {
		return false, false
	}

	_, _, featureECX, _ := queryCPUID(cpuidLeafBasicFeatures, 0)
	ssse3 = featureECX&cpuidFeatureSSSE3 != 0

	const avxStateFeatures = cpuidFeatureXSAVE | cpuidFeatureOSXSAVE | cpuidFeatureAVX

	if maxBasicLeaf >= cpuidLeafStructured && featureECX&avxStateFeatures == avxStateFeatures {
		_, structuredEBX, _, _ := queryCPUID(cpuidLeafStructured, 0)
		if structuredEBX&cpuidFeatureAVX2 != 0 {
			xcr0, _ := queryXGETBV(0)
			avx2 = xcr0&xcr0AVXState == xcr0AVXState
		}
	}

	ssse3Enabled, avxEnabled, avx2Enabled, osxsaveEnabled := true, true, true, true

	for _, setting := range strings.Split(godebug, ",") {
		name, value, ok := strings.Cut(setting, "=")
		if !ok || (value != "on" && value != "off") {
			continue
		}

		enabled := value == "on"

		switch name {
		case "cpu.all":
			ssse3Enabled, avxEnabled, avx2Enabled, osxsaveEnabled = enabled, enabled, enabled, enabled

		case "cpu.ssse3":
			ssse3Enabled = enabled

		case "cpu.avx":
			avxEnabled = enabled

		case "cpu.avx2":
			avx2Enabled = enabled

		case "cpu.osxsave":
			osxsaveEnabled = enabled
		}
	}

	return ssse3 && ssse3Enabled,
		avx2 && avxEnabled && avx2Enabled && osxsaveEnabled
}
