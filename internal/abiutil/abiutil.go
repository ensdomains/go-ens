// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package abiutil builds go-ethereum ABI types and argument lists from
// Solidity type names. It is meant for package-level variables and init
// functions, where a bad type name is a programming error.
package abiutil

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

// Type returns the ABI type for a Solidity type name such as "bytes32" or
// "string[]". It panics if the name is not a valid elementary type.
func Type(name string) abi.Type {
	t, err := abi.NewType(name, "", nil)
	if err != nil {
		panic(fmt.Sprintf("abiutil: type %q: %v", name, err))
	}
	return t
}

// Args returns unnamed arguments of the given Solidity type names, in order.
// It panics on an invalid type name.
func Args(names ...string) abi.Arguments {
	args := make(abi.Arguments, len(names))
	for i, n := range names {
		args[i] = abi.Argument{Type: Type(n)}
	}
	return args
}
