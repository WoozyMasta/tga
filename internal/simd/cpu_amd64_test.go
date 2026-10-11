// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/tga

//go:build amd64 && !purego

package simd

import "testing"

// TestDetectCPUFeatures verifies CPUID leaf handling, XGETBV safety,
// and GODEBUG overrides.
func TestDetectCPUFeatures(t *testing.T) {
	const leaf1AVXBits = cpuidFeatureXSAVE | cpuidFeatureOSXSAVE | cpuidFeatureAVX

	type cpuState struct {
		maxLeaf  uint32
		leaf1ECX uint32
		leaf7EBX uint32
		xcr0     uint32
	}

	hardware := cpuState{
		maxLeaf:  cpuidLeafStructured,
		leaf1ECX: cpuidFeatureSSSE3 | leaf1AVXBits,
		leaf7EBX: cpuidFeatureAVX2,
		xcr0:     xcr0AVXState,
	}

	tests := []struct {
		name            string
		cpu             cpuState
		godebug         string
		wantSSSE3       bool
		wantAVX2        bool
		wantLeaf1Calls  int
		wantLeaf7Calls  int
		wantXGETBVCalls int
	}{
		{
			name: "leaf 1 unavailable; overrides cannot enable unsupported features",
			godebug: "cpu.all=on,cpu.ssse3=on,cpu.avx=on," +
				"cpu.avx2=on,cpu.osxsave=on",
		},
		{
			name: "SSSE3 works without leaf 7",
			cpu: cpuState{
				maxLeaf:  cpuidLeafBasicFeatures,
				leaf1ECX: cpuidFeatureSSSE3,
			},
			wantSSSE3:      true,
			wantLeaf1Calls: 1,
		},
		{
			name: "XGETBV requires XSAVE, OSXSAVE, and AVX",
			cpu: cpuState{
				maxLeaf:  cpuidLeafStructured,
				leaf1ECX: cpuidFeatureSSSE3 | cpuidFeatureXSAVE | cpuidFeatureAVX,
				leaf7EBX: cpuidFeatureAVX2,
			},
			wantSSSE3:      true,
			wantLeaf1Calls: 1,
		},
		{
			name: "AVX2 requires XMM and YMM state",
			cpu: cpuState{
				maxLeaf:  hardware.maxLeaf,
				leaf1ECX: hardware.leaf1ECX,
				leaf7EBX: hardware.leaf7EBX,
				xcr0:     1 << 1,
			},
			wantSSSE3:       true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "supported features",
			cpu:             hardware,
			wantSSSE3:       true,
			wantAVX2:        true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "cpu.all off disables supported features",
			cpu:             hardware,
			godebug:         "cpu.all=off",
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "specific on overrides cpu.all off",
			cpu:             hardware,
			godebug:         "cpu.all=off,cpu.ssse3=on,cpu.avx=on,cpu.avx2=on,cpu.osxsave=on",
			wantSSSE3:       true,
			wantAVX2:        true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "cpu.all on overrides an earlier specific setting",
			cpu:             hardware,
			godebug:         "cpu.avx2=off,cpu.all=on",
			wantSSSE3:       true,
			wantAVX2:        true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "AVX off disables AVX2",
			cpu:             hardware,
			godebug:         "cpu.avx=off",
			wantSSSE3:       true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "AVX2 off preserves SSSE3",
			cpu:             hardware,
			godebug:         "cpu.avx2=off",
			wantSSSE3:       true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
		{
			name:            "OSXSAVE off disables AVX2",
			cpu:             hardware,
			godebug:         "cpu.osxsave=off",
			wantSSSE3:       true,
			wantLeaf1Calls:  1,
			wantLeaf7Calls:  1,
			wantXGETBVCalls: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			leaf1Calls, leaf7Calls, xgetbvCalls := 0, 0, 0
			queryCPUID := func(leaf, subleaf uint32) (eax, ebx, ecx, edx uint32) {
				if subleaf != 0 {
					t.Errorf("CPUID subleaf = %d, want 0", subleaf)
				}

				switch leaf {
				case cpuidLeafMaxBasic:
					return test.cpu.maxLeaf, 0, 0, 0

				case cpuidLeafBasicFeatures:
					leaf1Calls++

					return 0, 0, test.cpu.leaf1ECX, 0

				case cpuidLeafStructured:
					leaf7Calls++

					return 0, test.cpu.leaf7EBX, 0, 0

				default:
					t.Errorf("unexpected CPUID leaf %d", leaf)

					return 0, 0, 0, 0
				}
			}
			queryXGETBV := func(index uint32) (eax, edx uint32) {
				xgetbvCalls++

				if index != 0 {
					t.Errorf("XGETBV index = %d, want 0", index)
				}

				return test.cpu.xcr0, 0
			}

			gotSSSE3, gotAVX2 := detectCPUFeatures(queryCPUID, queryXGETBV, test.godebug)
			if gotSSSE3 != test.wantSSSE3 || gotAVX2 != test.wantAVX2 {
				t.Fatalf("detectCPUFeatures() = (%t, %t), want (%t, %t)",
					gotSSSE3, gotAVX2, test.wantSSSE3, test.wantAVX2)
			}

			if leaf1Calls != test.wantLeaf1Calls {
				t.Errorf("CPUID leaf 1 calls = %d, want %d", leaf1Calls, test.wantLeaf1Calls)
			}

			if leaf7Calls != test.wantLeaf7Calls {
				t.Errorf("CPUID leaf 7 calls = %d, want %d", leaf7Calls, test.wantLeaf7Calls)
			}

			if xgetbvCalls != test.wantXGETBVCalls {
				t.Errorf("XGETBV calls = %d, want %d", xgetbvCalls, test.wantXGETBVCalls)
			}
		})
	}
}
