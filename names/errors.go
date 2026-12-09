// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package names

import "errors"

// Sentinel errors. Compare with errors.Is.
var (
	// ErrLabelTooLong is returned when a label exceeds 255 bytes, which the
	// DNS wire format used by the Universal Resolver cannot carry.
	ErrLabelTooLong = errors.New("ens: label exceeds 255 bytes")
	// ErrEmptyLabel is returned when a name contains an empty label.
	ErrEmptyLabel = errors.New("ens: empty label")
	// ErrNotLabel is returned when a single label is expected and the input
	// holds a dot.
	ErrNotLabel = errors.New("ens: not a single label")
	// ErrChainID is returned for an EVM chain ID that ENSIP-11 cannot
	// express as a coin type: it must be below 2^31.
	ErrChainID = errors.New("ens: chain id has no coin type")
)

// LabelTooLongError reports a label longer than 255 bytes.
type LabelTooLongError struct{ Label string }

func (e *LabelTooLongError) Error() string {
	return "ens: label " + truncateLabel(e.Label) + " exceeds 255 bytes"
}

// Unwrap returns ErrLabelTooLong.
func (e *LabelTooLongError) Unwrap() error { return ErrLabelTooLong }

func truncateLabel(s string) string {
	if len(s) <= 32 {
		return `"` + s + `"`
	}
	return `"` + s[:32] + `..."`
}
