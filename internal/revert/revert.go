// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package revert extracts EVM revert payloads from go-ethereum RPC errors and
// decodes them into typed Go errors through a selector-keyed table built
// from the generated bindings' typed error decoders.
package revert

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ensdomains/go-ens/v5/internal/abiutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Data extracts the raw revert payload from an error returned by
// ContractBackend.CallContract or by gas estimation. go-ethereum surfaces the
// JSON-RPC "data" field through the rpc.DataError interface, as a 0x-prefixed
// hex string for live backends or as raw bytes for wrapped and mocked ones.
func Data(err error) ([]byte, bool) {
	if err == nil {
		return nil, false
	}
	type dataError interface{ ErrorData() any } // audit:any go-ethereum rpc.DataError
	var de dataError
	if !errors.As(err, &de) {
		return nil, false
	}
	return normalize(de.ErrorData())
}

// IsRevert reports whether err is a contract revert rather than a transport
// or node failure: it carries revert data, is one of this package's generic
// decoded revert errors, or is a node's data-less "execution reverted"
// message. A custom error that a Decoder has already translated into a
// typed error no longer carries the revert data and is not recognised, so
// call IsRevert on the backend's error before decoding it.
func IsRevert(err error) bool {
	if err == nil {
		return false
	}
	if _, ok := Data(err); ok {
		return true
	}
	var (
		empty   *EmptyRevertError
		str     *StringRevertError
		pan     *PanicError
		unknown *UnknownRevertError
	)
	if errors.As(err, &empty) || errors.As(err, &str) || errors.As(err, &pan) || errors.As(err, &unknown) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "execution reverted")
}

func normalize(v any) ([]byte, bool) { // audit:any the JSON-RPC error data field
	switch d := v.(type) {
	case string:
		raw, err := hex.DecodeString(strings.TrimPrefix(d, "0x"))
		if err != nil {
			return nil, false
		}
		return raw, true
	case []byte:
		return d, true
	default:
		return nil, false
	}
}

// Selector returns the first four bytes of keccak256(sig).
func Selector(sig string) [4]byte {
	var s [4]byte
	copy(s[:], crypto.Keccak256([]byte(sig))[:4])
	return s
}

// Decoder maps custom-error selectors to functions that decode the
// ABI-encoded arguments into a Go error.
type Decoder struct {
	entries map[[4]byte]decodeFunc
}

// decodeFunc turns a custom error's ABI-encoded arguments into the Go error
// it stands for. err is set when the arguments do not decode.
type decodeFunc func(args []byte) (reverted error, err error)

// NewDecoder returns a decoder that knows only Error(string), Panic(uint256)
// and the empty revert.
func NewDecoder() *Decoder {
	return &Decoder{entries: map[[4]byte]decodeFunc{}}
}

// Add registers a custom error from a generated binding: id is its ErrorID,
// unpack its Unpack…Error method and build maps the decoded struct to the
// error callers see.
func Add[T any](d *Decoder, id common.Hash, unpack func(args []byte) (*T, error), build func(*T) error) {
	d.entries[[4]byte(id[:4])] = func(args []byte) (error, error) {
		decoded, err := unpack(args)
		if err != nil {
			return nil, err
		}
		return build(decoded), nil
	}
}

// AddNamed registers a custom error by canonical signature, for example
// "ERC1967NonPayable()", without decoding its arguments: build receives them
// ABI-encoded. It is for errors that are only reported by name.
func (d *Decoder) AddNamed(sig string, build func(args []byte) error) {
	d.entries[Selector(sig)] = func(args []byte) (error, error) { return build(args), nil }
}

// Translate decodes err if it carries a revert payload the decoder
// recognises, otherwise it returns err unchanged. Error(string) and
// Panic(uint256) reverts are decoded into *StringRevertError and
// *PanicError; an empty payload becomes *EmptyRevertError.
func (d *Decoder) Translate(err error) error {
	if err == nil {
		return nil
	}
	data, ok := Data(err)
	if !ok {
		return err
	}
	if decoded, ok := d.TranslateData(data); ok {
		return decoded
	}
	return err
}

// TranslateData decodes a raw revert payload. The boolean is false when the
// selector is unknown or its arguments do not decode; the returned error is
// then an *UnknownRevertError the caller may still use.
func (d *Decoder) TranslateData(data []byte) (error, bool) {
	if len(data) == 0 {
		return &EmptyRevertError{}, true
	}
	if len(data) < 4 {
		return &UnknownRevertError{Data: data}, false
	}
	sel := [4]byte(data[:4])
	body := data[4:]
	switch sel {
	case selError:
		if vals, err := argsString.Unpack(body); err == nil && len(vals) == 1 {
			if s, ok := vals[0].(string); ok {
				return &StringRevertError{Reason: s}, true
			}
		}
	case selPanic:
		if vals, err := argsUint256.Unpack(body); err == nil && len(vals) == 1 {
			if c, ok := vals[0].(*big.Int); ok {
				return &PanicError{Code: c.Uint64()}, true
			}
		}
	}
	if decode, ok := d.entries[sel]; ok {
		if reverted, err := decode(body); err == nil {
			return reverted, true
		}
	}
	return &UnknownRevertError{Data: data, Selector: sel}, false
}

var (
	selError    = Selector("Error(string)")
	selPanic    = Selector("Panic(uint256)")
	argsString  = abiutil.Args("string")
	argsUint256 = abiutil.Args("uint256")
)

// StringRevertError is a revert carrying Error(string).
type StringRevertError struct{ Reason string }

func (e *StringRevertError) Error() string { return "ens: reverted: " + e.Reason }

// PanicError is a revert carrying Panic(uint256).
type PanicError struct{ Code uint64 }

func (e *PanicError) Error() string {
	name := panicNames[e.Code]
	if name == "ens: " {
		name = "unknown"
	}
	return fmt.Sprintf("panic 0x%02x (%s)", e.Code, name)
}

var panicNames = map[uint64]string{
	0x00: "generic compiler panic",
	0x01: "assertion failed",
	0x11: "arithmetic overflow or underflow",
	0x12: "division or modulo by zero",
	0x21: "invalid enum conversion",
	0x22: "invalid storage byte array access",
	0x31: "pop on empty array",
	0x32: "array index out of bounds",
	0x41: "out of memory",
	0x51: "uninitialised function pointer call",
}

// EmptyRevertError is a revert with no payload.
type EmptyRevertError struct{}

func (e *EmptyRevertError) Error() string { return "ens: reverted without data" }

// UnknownRevertError is a revert whose selector is not registered.
type UnknownRevertError struct {
	Selector [4]byte
	Data     []byte
}

func (e *UnknownRevertError) Error() string {
	return fmt.Sprintf("ens: reverted with unknown error 0x%s", hex.EncodeToString(e.Data))
}
