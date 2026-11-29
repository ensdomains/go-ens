// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ccipread

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// LocalBatchGatewayURL is the gateway URL with which a contract asks the
// client to run the batch gateway itself (ENS CCIPBatcher, as used by
// UniversalResolverV2): the call data is IBatchGateway.query(Request[]) and
// the client answers it by running each inner request as its own CCIP-Read
// request. viem and ethers handle the same URL.
const LocalBatchGatewayURL = "x-batch-gateway:true"

// maxBatchDepth bounds nested local batch requests (a batch request whose
// inner request is itself a local batch). The UniversalResolver never nests
// more than once; anything deeper is hostile.
const maxBatchDepth = 2

// maxBatchConcurrency bounds the inner requests of one batch run at a time.
const maxBatchConcurrency = 8

var (
	batchQuerySelector = selectorOf("query((address,string[],bytes)[])")
	batchQueryArgs     abi.Arguments
	batchResultArgs    abi.Arguments
	httpErrorSelector  = selectorOf("HttpError(uint16,string)")
	errorSelector      = selectorOf("Error(string)")
	httpErrorArgs      abi.Arguments
	errorArgs          abi.Arguments
)

// selectorOf returns keccak256(sig)[:4], the 4-byte function or error selector.
func selectorOf(sig string) [4]byte {
	return [4]byte(crypto.Keccak256([]byte(sig)))
}

func init() {
	reqT, err := abi.NewType("tuple[]", "", []abi.ArgumentMarshaling{
		{Name: "sender", Type: "address"},
		{Name: "urls", Type: "string[]"},
		{Name: "data", Type: "bytes"},
	})
	if err != nil {
		panic(err)
	}
	boolsT, _ := abi.NewType("bool[]", "", nil)
	bytesArrT, _ := abi.NewType("bytes[]", "", nil)
	uint16T, _ := abi.NewType("uint16", "", nil)
	stringT, _ := abi.NewType("string", "", nil)
	batchQueryArgs = abi.Arguments{{Name: "requests", Type: reqT}}
	batchResultArgs = abi.Arguments{{Name: "failures", Type: boolsT}, {Name: "responses", Type: bytesArrT}}
	httpErrorArgs = abi.Arguments{{Name: "status", Type: uint16T}, {Name: "message", Type: stringT}}
	errorArgs = abi.Arguments{{Name: "message", Type: stringT}}
}

type batchRequest struct {
	Sender common.Address `abi:"sender"`
	Urls   []string       `abi:"urls"`
	Data   []byte         `abi:"data"`
}

// hasLocalBatchGateway reports whether urls asks for the local batch gateway.
func hasLocalBatchGateway(urls []string) bool {
	for _, u := range urls {
		if u == LocalBatchGatewayURL {
			return true
		}
	}
	return false
}

// localBatch answers an IBatchGateway.query call locally.
func localBatch(ctx context.Context, client *http.Client, data []byte, depth int) ([]byte, error) {
	if depth >= maxBatchDepth {
		return nil, fmt.Errorf("ccipread: local batch gateway nested more than %d deep", maxBatchDepth)
	}
	if len(data) < 4 || [4]byte(data[:4]) != batchQuerySelector {
		return nil, errors.New("ccipread: local batch gateway: call data is not query((address,string[],bytes)[])")
	}
	values, err := batchQueryArgs.Unpack(data[4:])
	if err != nil || len(values) != 1 {
		return nil, fmt.Errorf("ccipread: local batch gateway: decode query: %w", err)
	}
	reqs, ok := abi.ConvertType(values[0], new([]batchRequest)).(*[]batchRequest)
	if !ok {
		return nil, errors.New("ccipread: local batch gateway: unexpected query type")
	}
	failures := make([]bool, len(*reqs))
	responses := make([][]byte, len(*reqs))
	sem := make(chan struct{}, maxBatchConcurrency)
	var wg sync.WaitGroup
	for i, r := range *reqs {
		wg.Add(1)
		go func(i int, r batchRequest) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				failures[i], responses[i] = true, encodeBatchError(ctx.Err())
				return
			}
			defer func() { <-sem }()
			out, err := queryGatewaysDepth(ctx, client, r.Urls, r.Sender, r.Data, depth+1)
			if err != nil {
				failures[i], responses[i] = true, encodeBatchError(err)
				return
			}
			responses[i] = out
		}(i, r)
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return batchResultArgs.Pack(failures, responses)
}

// encodeBatchError encodes a failed inner request the way the batch gateway
// protocol expects: HttpError(uint16,string) for an HTTP status, else
// Error(string).
func encodeBatchError(err error) []byte {
	var he *GatewayHTTPError
	if errors.As(err, &he) && he.Status > 0 && he.Status <= 0xffff {
		body, perr := httpErrorArgs.Pack(uint16(he.Status), truncate(he.Body, 256))
		if perr == nil {
			return append(append([]byte{}, httpErrorSelector[:]...), body...)
		}
	}
	body, perr := errorArgs.Pack(err.Error())
	if perr != nil {
		return nil
	}
	return append(append([]byte{}, errorSelector[:]...), body...)
}
