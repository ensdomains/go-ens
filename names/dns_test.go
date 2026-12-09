// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package names_test

import (
	"strings"
	"testing"

	"github.com/ensdomains/go-ens/v5/names"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDNSEncode_Empty(t *testing.T) {
	out, err := names.DNSEncode("")
	require.NoError(t, err)
	assert.Equal(t, []byte{0}, out)
}

func TestDNSEncode_SingleLabel(t *testing.T) {
	out, err := names.DNSEncode("eth")
	require.NoError(t, err)
	assert.Equal(t, []byte{3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_TwoLabels(t *testing.T) {
	out, err := names.DNSEncode("foo.eth")
	require.NoError(t, err)
	assert.Equal(t, []byte{3, 'f', 'o', 'o', 3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_DeepLabels(t *testing.T) {
	out, err := names.DNSEncode("a.b.c.eth")
	require.NoError(t, err)
	assert.Equal(t, []byte{1, 'a', 1, 'b', 1, 'c', 3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_SingleCharLabels(t *testing.T) {
	out, err := names.DNSEncode("a.b.c")
	require.NoError(t, err)
	assert.Equal(t, []byte{1, 'a', 1, 'b', 1, 'c', 0}, out)
}

func TestDNSEncode_NumericLabel(t *testing.T) {
	out, err := names.DNSEncode("123.eth")
	require.NoError(t, err)
	assert.Equal(t, []byte{3, '1', '2', '3', 3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_HyphenatedLabel(t *testing.T) {
	out, err := names.DNSEncode("foo-bar.eth")
	require.NoError(t, err)
	assert.Equal(t, []byte{7, 'f', 'o', 'o', '-', 'b', 'a', 'r', 3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_NormalizesToLowercase(t *testing.T) {
	out, err := names.DNSEncode("FOO.ETH")
	require.NoError(t, err)
	assert.Equal(t, []byte{3, 'f', 'o', 'o', 3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_NormalizesMixedCase(t *testing.T) {
	out, err := names.DNSEncode("Foo.ETH")
	require.NoError(t, err)
	assert.Equal(t, []byte{3, 'f', 'o', 'o', 3, 'e', 't', 'h', 0}, out)
}

func TestDNSEncode_SingleTrailingDot(t *testing.T) {
	out, err := names.DNSEncode("foo.eth.")
	require.NoError(t, err)
	assert.Equal(t, []byte{3, 'f', 'o', 'o', 3, 'e', 't', 'h', 0}, out)
}

// Only one trailing dot is trimmed; a second leaves an empty label.
func TestDNSEncode_DoubleTrailingDot(t *testing.T) {
	_, err := names.DNSEncode("foo.eth..")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty label")
}

func TestDNSEncode_LeadingDot(t *testing.T) {
	_, err := names.DNSEncode(".eth")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty label")
}

// A single dot is the DNS root domain — it encodes to a single null byte,
// matching the empty-string case. The trailing-dot trim absorbs the dot
// before normalisation runs, so this is allowed (consistent with
// TestDNSEncode_Empty).
func TestDNSEncode_OnlyDot(t *testing.T) {
	out, err := names.DNSEncode(".")
	require.NoError(t, err)
	require.Equal(t, []byte{0}, out)
}

func TestDNSEncode_DoubleDotInMiddle(t *testing.T) {
	_, err := names.DNSEncode("foo..eth")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty label")
}

// A label is preceded by a single length octet, so it may be up to 255 bytes.
func TestDNSEncode_Label63Bytes(t *testing.T) {
	label := strings.Repeat("a", 63)
	out, err := names.DNSEncode(label + ".eth")
	require.NoError(t, err)
	assert.Equal(t, byte(63), out[0])
	assert.Equal(t, label, string(out[1:64]))
}

func TestDNSEncode_Label64Bytes(t *testing.T) {
	label := strings.Repeat("a", 64)
	out, err := names.DNSEncode(label + ".eth")
	require.NoError(t, err)
	assert.Equal(t, byte(64), out[0])
	assert.Equal(t, label, string(out[1:65]))
}

func TestDNSEncode_Label255Bytes(t *testing.T) {
	label := strings.Repeat("a", 255)
	out, err := names.DNSEncode(label + ".eth")
	require.NoError(t, err)
	assert.Equal(t, byte(255), out[0])
	assert.Equal(t, label, string(out[1:256]))
}

func TestDNSEncode_Label256Bytes_Errors(t *testing.T) {
	label := strings.Repeat("a", 256)
	_, err := names.DNSEncode(label + ".eth")
	require.Error(t, err)
	require.ErrorIs(t, err, names.ErrLabelTooLong)
	var typed *names.LabelTooLongError
	require.ErrorAs(t, err, &typed)
	require.Equal(t, label, typed.Label)
}

// ENSIP-10 removes RFC 1035's 255-octet cap on the total encoded name, so
// only the per-label limit applies.
//
// 255 octets total: 63 + 63 + 63 + 61 data bytes; +4 length bytes +1 null.
func TestDNSEncode_TotalLength255(t *testing.T) {
	parts := []string{
		strings.Repeat("a", 63),
		strings.Repeat("b", 63),
		strings.Repeat("c", 63),
		strings.Repeat("d", 61),
	}
	out, err := names.DNSEncode(strings.Join(parts, "."))
	require.NoError(t, err)
	assert.Len(t, out, 255)
}

// 256 octets — past the RFC 1035 total-length cap, but ENSIP-10 removes that
// cap, so this must still succeed.
func TestDNSEncode_TotalLength256(t *testing.T) {
	parts := []string{
		strings.Repeat("a", 63),
		strings.Repeat("b", 63),
		strings.Repeat("c", 63),
		strings.Repeat("d", 62),
	}
	out, err := names.DNSEncode(strings.Join(parts, "."))
	require.NoError(t, err, "ENSIP-10 explicitly removes the RFC 1035 255-octet cap")
	assert.Len(t, out, 256)
}

// Far beyond RFC 1035's cap — ENSIP-10 still requires this to succeed.
func TestDNSEncode_TotalLengthFarAbove255(t *testing.T) {
	// 10 labels of 63 bytes each = 630 data + 10 length + 1 null = 641 octets.
	parts := make([]string, 10)
	for i := range parts {
		parts[i] = strings.Repeat("a", 63)
	}
	out, err := names.DNSEncode(strings.Join(parts, "."))
	require.NoError(t, err)
	assert.Len(t, out, 641)
}

// ENSIP-15 normalisation yields Unicode, not Punycode, and DNSEncode writes
// its UTF-8 bytes verbatim: "münchen" is 8 bytes (ü is 0xC3 0xBC).
func TestDNSEncode_NonASCII(t *testing.T) {
	out, err := names.DNSEncode("münchen.eth")
	require.NoError(t, err)
	expected := []byte{
		8, 'm', 0xC3, 0xBC, 'n', 'c', 'h', 'e', 'n',
		3, 'e', 't', 'h',
		0,
	}
	assert.Equal(t, expected, out)
}

// Normalisation case-folds non-ASCII letters too.
func TestDNSEncode_NonASCIIUppercase(t *testing.T) {
	out, err := names.DNSEncode("MÜNCHEN.eth")
	require.NoError(t, err)
	expected := []byte{
		8, 'm', 0xC3, 0xBC, 'n', 'c', 'h', 'e', 'n',
		3, 'e', 't', 'h',
		0,
	}
	assert.Equal(t, expected, out)
}

func TestDNSDecode_TrailingBytes(t *testing.T) {
	_, err := names.DNSDecode([]byte{3, 'e', 't', 'h', 0, 0xff})
	require.Error(t, err)
}

func TestNormalizeLabel(t *testing.T) {
	label, err := names.NormalizeLabel("Vitalik")
	require.NoError(t, err)
	require.Equal(t, "vitalik", label)
	_, err = names.NormalizeLabel("vitalik.eth")
	require.ErrorIs(t, err, names.ErrNotLabel)
}

func TestEVMCoinType_ZeroChainID(t *testing.T) {
	_, err := names.EVMCoinType(0)
	require.ErrorIs(t, err, names.ErrChainID)
}
