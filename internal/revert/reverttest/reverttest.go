// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package reverttest builds revert payloads for tests.
package reverttest

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

// DataError stands in for the go-ethereum RPC error of a reverted call. It
// implements rpc.DataError, whose ErrorData is a 0x-prefixed hex string from
// a live node or raw bytes from a wrapped or mocked backend.
type DataError struct{ Data any }

func (e *DataError) Error() string  { return "execution reverted" }
func (e *DataError) ErrorData() any { return e.Data }

// Encode returns selector(sig) || abi.encode(args) for a canonical error
// signature such as "HttpError(uint16,string)". Tuple parameters are not
// supported.
func Encode(sig string, args ...any) ([]byte, error) {
	open := strings.IndexByte(sig, '(')
	if open < 0 || !strings.HasSuffix(sig, ")") {
		return nil, errors.New("reverttest: not a canonical signature: " + sig)
	}
	var fields abi.Arguments
	if list := sig[open+1 : len(sig)-1]; list != "" {
		for _, name := range strings.Split(list, ",") {
			typ, err := abi.NewType(strings.TrimSpace(name), "", nil)
			if err != nil {
				return nil, fmt.Errorf("reverttest: %q: %w", sig, err)
			}
			fields = append(fields, abi.Argument{Type: typ})
		}
	}
	body, err := fields.Pack(args...)
	if err != nil {
		return nil, fmt.Errorf("reverttest: %q: %w", sig, err)
	}
	sel := revert.Selector(sig)
	return append(sel[:], body...), nil
}
