// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package names

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// These tests cover the wiring of Normalize to adraffy/go-ens-normalize: its
// output, its error surface, and the ENSIP-15 rules that differ from IDNA.
// The upstream library runs the full ENSIP-15 validation suite, so it is not
// repeated here.

func TestNormalize_AcceptsCanonicalInputs(t *testing.T) {
	cases := []struct {
		name string
		in   string
		out  string
	}{
		{"already-normalised ASCII", "vitalik.eth", "vitalik.eth"},
		{"case-folds ASCII", "VITALIK.ETH", "vitalik.eth"},
		{"mixed case", "ViTaLiK.eTh", "vitalik.eth"},
		{"non-ASCII passes through", "öbb.eth", "öbb.eth"},
		{"non-ASCII case-folds", "ÖBB.eth", "öbb.eth"},
		{"underscore at label start", "_foo.eth", "_foo.eth"},
		{"emoji label", "💷pound.eth", "💷pound.eth"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Normalize(c.in)
			require.NoError(t, err)
			require.Equal(t, c.out, got)
		})
	}
}

func TestNormalize_RejectsENSIP15Violations(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"empty label / leading dot", ".eth"},
		{"empty label in middle", "foo..eth"},
		{"empty label / trailing dot", "foo."},
		{"bare dot", "."},
		{"XX-- label extension", "te--st.eth"},
		{"underscore mid-label", "a_b.eth"},
		{"whole-script confusable", "apple.дррӏе.аррӏе.aррӏе"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Normalize(c.in)
			require.Error(t, err, "expected ENSIP-15 to reject %q", c.in)
		})
	}
}

// ENSIP-15 differs from IDNA on Arabic-Indic digits: IDNA maps them to ASCII
// digits, ENSIP-15 maps Extended Arabic-Indic (U+06F0-U+06F9) to Arabic-Indic
// (U+0660-U+0669) and never folds to ASCII, so the NameHash differs from an
// IDNA one.
func TestNormalize_ArabicIndicDigitsNotFoldedToASCII(t *testing.T) {
	got, err := Normalize("۰۱۲۳۷۸۹.eth")
	require.NoError(t, err)
	require.NotEqual(t, "0123789.eth", got, "digits must NOT be ASCII-folded")
	require.Equal(t, "٠١٢٣٧٨٩.eth", got)
}

// Normalize errors carry the "failed to ensip-15 normalize" prefix and wrap
// the underlying ensip15 error.
func TestNormalize_ErrorIsWrapped(t *testing.T) {
	_, err := Normalize(".eth")
	require.Error(t, err)
	require.Contains(t, err.Error(), "normalise")
	// Underlying ensip15 error is preserved via errors.Unwrap.
	require.NotNil(t, errors.Unwrap(err))
}
