// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package chain

import (
	"errors"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
)

// IsOtherEvent reports whether err, from a binding's Unpack…Event, means
// the log is not the event asked for: it has no signature topic or another
// event's. Any other error is a log of that event that does not decode.
func IsOtherEvent(err error) bool {
	return errors.Is(err, bind.ErrEventSignatureMismatch) || errors.Is(err, bind.ErrNoEventSignature)
}
