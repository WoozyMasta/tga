// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/tga

package tga

import (
	"errors"
	"io"
	"testing"
)

// TestWrapTruncatedPreservesErrorIdentity checks that truncation wrapping preserves both error identities.
func TestWrapTruncatedPreservesErrorIdentity(t *testing.T) {
	for _, cause := range []error{io.EOF, io.ErrUnexpectedEOF} {
		err := wrapTruncated(cause)
		if !errors.Is(err, ErrTruncated) {
			t.Fatalf("error=%v, want ErrTruncated", err)
		}

		if !errors.Is(err, cause) {
			t.Fatalf("error=%v, want underlying %v", err, cause)
		}
	}
}

// TestWrapTruncatedLeavesOtherErrorsUnchanged checks that unrelated errors pass through unchanged.
func TestWrapTruncatedLeavesOtherErrorsUnchanged(t *testing.T) {
	if got := wrapTruncated(ErrFormat); !errors.Is(got, ErrFormat) {
		t.Fatalf("error=%v, want ErrFormat", got)
	}
}
