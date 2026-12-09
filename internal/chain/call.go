// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package chain

import (
	"math/big"

	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// Call is an unsigned contract call: a target, calldata and an optional
// value. It can be sent, simulated, or handed to a multisig, batcher or
// offline signer.
type Call struct {
	To    common.Address
	Data  []byte
	Value *big.Int // nil means zero

	decode func(error) error
}

// NewCall builds a Call whose reverts are translated by decode.
func NewCall(to common.Address, data []byte, value *big.Int, decode func(error) error) Call {
	return Call{To: to, Data: data, Value: value, decode: decode}
}

// generic decodes the reverts every contract can raise.
var generic = revert.NewDecoder()

// Decode translates a revert error from this call into a typed error,
// returning err unchanged when it carries no recognised payload. A Call
// built as a struct literal decodes only Error(string), Panic(uint256) and
// the empty revert.
func (c Call) Decode(err error) error {
	if c.decode == nil {
		return generic.Translate(err)
	}
	return c.decode(err)
}

// CallMsg converts the call into an ethereum.CallMsg from the given sender.
func (c Call) CallMsg(from common.Address) ethereum.CallMsg {
	to := c.To
	return ethereum.CallMsg{From: from, To: &to, Data: c.Data, Value: c.Value}
}
