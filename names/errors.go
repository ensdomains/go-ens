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
	ErrLabelTooLong = errors.New("label exceeds 255 bytes")
	// ErrEmptyLabel is returned when a name contains an empty label.
	ErrEmptyLabel = errors.New("empty label")
)

// LabelTooLongError reports a label longer than 255 bytes.
type LabelTooLongError struct{ Label string }

func (e *LabelTooLongError) Error() string {
	return "label " + truncateLabel(e.Label) + " exceeds 255 bytes"
}

// Unwrap returns ErrLabelTooLong.
func (e *LabelTooLongError) Unwrap() error { return ErrLabelTooLong }

func truncateLabel(s string) string {
	if len(s) <= 32 {
		return `"` + s + `"`
	}
	return `"` + s[:32] + `..."`
}
