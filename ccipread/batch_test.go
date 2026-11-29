// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ccipread_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"

	"github.com/ensdomains/go-ens/v5/ccipread"
)

type batchReq struct {
	Sender common.Address `abi:"sender"`
	Urls   []string       `abi:"urls"`
	Data   []byte         `abi:"data"`
}

func batchTypes(t *testing.T) (abi.Arguments, abi.Arguments) {
	t.Helper()
	reqT, err := abi.NewType("tuple[]", "", []abi.ArgumentMarshaling{
		{Name: "sender", Type: "address"},
		{Name: "urls", Type: "string[]"},
		{Name: "data", Type: "bytes"},
	})
	require.NoError(t, err)
	boolsT, _ := abi.NewType("bool[]", "", nil)
	bytesArrT, _ := abi.NewType("bytes[]", "", nil)
	return abi.Arguments{{Type: reqT}}, abi.Arguments{{Type: boolsT}, {Type: bytesArrT}}
}

func encodeBatchQuery(t *testing.T, reqs []batchReq) []byte {
	t.Helper()
	q, _ := batchTypes(t)
	body, err := q.Pack(reqs)
	require.NoError(t, err)
	return append(crypto.Keccak256([]byte("query((address,string[],bytes)[])"))[:4], body...)
}

// callbackResponse returns the response argument of a captured
// callback(bytes response, bytes extraData) call.
func callbackResponse(t *testing.T, callback []byte) []byte {
	t.Helper()
	require.GreaterOrEqual(t, len(callback), 4)
	bytesT, _ := abi.NewType("bytes", "", nil)
	cb, err := abi.Arguments{{Type: bytesT}, {Type: bytesT}}.Unpack(callback[4:])
	require.NoError(t, err)
	require.Len(t, cb, 2)
	resp, ok := cb[0].([]byte)
	require.True(t, ok, "callback response is %T", cb[0])
	return resp
}

// decodeBatchResult decodes an IBatchGateway.query result (bool[], bytes[]).
func decodeBatchResult(t *testing.T, data []byte) ([]bool, [][]byte) {
	t.Helper()
	_, result := batchTypes(t)
	vals, err := result.Unpack(data)
	require.NoError(t, err)
	require.Len(t, vals, 2)
	failures, ok := vals[0].([]bool)
	require.True(t, ok, "failures is %T", vals[0])
	responses, ok := vals[1].([][]byte)
	require.True(t, ok, "responses is %T", vals[1])
	require.Len(t, responses, len(failures))
	return failures, responses
}

func offchainLookupWith(t *testing.T, sender common.Address, urls []string, callData []byte) *mockRevertErr {
	t.Helper()
	addrT, _ := abi.NewType("address", "", nil)
	stringArrT, _ := abi.NewType("string[]", "", nil)
	bytesT, _ := abi.NewType("bytes", "", nil)
	bytes4T, _ := abi.NewType("bytes4", "", nil)
	args := abi.Arguments{{Type: addrT}, {Type: stringArrT}, {Type: bytesT}, {Type: bytes4T}, {Type: bytesT}}
	body, err := args.Pack(sender, urls, callData, [4]byte{0xaa, 0xbb, 0xcc, 0xdd}, []byte{})
	require.NoError(t, err)
	return &mockRevertErr{data: "0x" + hex.EncodeToString(append([]byte{0x55, 0x6f, 0x18, 0x30}, body...))}
}

// callbackCapture reverts once with a lookup, then records the callback.
type callbackCapture struct {
	first    error
	callback []byte
}

func (b *callbackCapture) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	if b.first != nil {
		err := b.first
		b.first = nil
		return nil, err
	}
	b.callback = msg.Data
	return []byte{0x01}, nil
}

func (b *callbackCapture) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	return nil, nil
}

// TestCall_LocalBatchGateway checks that an OffchainLookup naming
// x-batch-gateway:true is answered locally: each inner request goes to its
// own gateway, failures are flagged and encoded, and order is preserved.
func TestCall_LocalBatchGateway(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Data string }
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":"` + req.Data + `ff"}`)) // echo + 0xff
	}))
	defer ok.Close()
	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer fail.Close()

	ur := common.HexToAddress("0x00000000000000000000000000000000000000e1")
	inner := common.HexToAddress("0x00000000000000000000000000000000000000e2")
	query := encodeBatchQuery(t, []batchReq{
		{Sender: inner, Urls: []string{ok.URL}, Data: []byte{0x01}},
		{Sender: inner, Urls: []string{fail.URL}, Data: []byte{0x02}},
		{Sender: inner, Urls: []string{ok.URL}, Data: []byte{0x03}},
	})
	backend := &callbackCapture{first: offchainLookupWith(t, ur, []string{ccipread.LocalBatchGatewayURL, "https://unused.example"}, query)}
	_, err := ccipread.Call(context.Background(), backend, ur, []byte{0x00}, &ccipread.Options{HTTPClient: ok.Client()})
	require.NoError(t, err)

	// Callback is cb(bytes response, bytes extraData); response is (bool[], bytes[]).
	failures, responses := decodeBatchResult(t, callbackResponse(t, backend.callback))
	require.Equal(t, []bool{false, true, false}, failures)
	require.Equal(t, []byte{0x01, 0xff}, responses[0])
	require.Equal(t, []byte{0x03, 0xff}, responses[2])
	require.Equal(t, crypto.Keccak256([]byte("HttpError(uint16,string)"))[:4], responses[1][:4])
}

// TestCall_LocalBatchGatewayRejectsDeepNesting checks the nesting bound.
func TestCall_LocalBatchGatewayRejectsDeepNesting(t *testing.T) {
	ur := common.HexToAddress("0x00000000000000000000000000000000000000e1")
	innermost := encodeBatchQuery(t, []batchReq{{Sender: ur, Urls: []string{"https://x.example"}, Data: []byte{0x01}}})
	// Three local levels: the UR's batch, a resolver's own batch inside it
	// (allowed), and one more (refused).
	third := encodeBatchQuery(t, []batchReq{{Sender: ur, Urls: []string{ccipread.LocalBatchGatewayURL}, Data: innermost}})
	mid := encodeBatchQuery(t, []batchReq{{Sender: ur, Urls: []string{ccipread.LocalBatchGatewayURL}, Data: third}})
	outer := encodeBatchQuery(t, []batchReq{{Sender: ur, Urls: []string{ccipread.LocalBatchGatewayURL}, Data: mid}})
	backend := &callbackCapture{first: offchainLookupWith(t, ur, []string{ccipread.LocalBatchGatewayURL}, outer)}
	_, err := ccipread.Call(context.Background(), backend, ur, []byte{0x00}, nil)
	require.NoError(t, err) // inner failures are reported in the batch, not as a call error
	failures, responses := decodeBatchResult(t, callbackResponse(t, backend.callback))
	require.Equal(t, []bool{false}, failures) // the second level ran
	failures, responses = decodeBatchResult(t, responses[0])
	require.Equal(t, []bool{true}, failures) // the third was refused
	require.Contains(t, string(responses[0]), "nested")
}

// TestCall_LocalBatchGatewayRejectsWrongSelector checks that only
// IBatchGateway.query call data is accepted.
func TestCall_LocalBatchGatewayRejectsWrongSelector(t *testing.T) {
	ur := common.HexToAddress("0x00000000000000000000000000000000000000e1")
	backend := &callbackCapture{first: offchainLookupWith(t, ur, []string{ccipread.LocalBatchGatewayURL}, []byte{0xde, 0xad, 0xbe, 0xef})}
	_, err := ccipread.Call(context.Background(), backend, ur, []byte{0x00}, nil)
	require.ErrorContains(t, err, "not query")
}
