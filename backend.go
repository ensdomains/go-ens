// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import "github.com/ensdomains/go-ens/v5/internal/chain"

// Backend is the node connection a Client works through: contract calls and
// transactions, plus the chain ID, raw storage and receipts.
// *ethclient.Client and simulated.Client implement it.
//
// A type that wraps one of them must embed the concrete client or this
// interface. Embedding bind.ContractBackend drops the extra methods and no
// longer compiles here.
type Backend = chain.Backend
