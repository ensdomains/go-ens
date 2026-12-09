// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"encoding/hex"
	"errors"
	"math/big"
	"reflect"
	"strings"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/permissionedregistry"
	"github.com/ensdomains/go-ens/v5/internal/revert/reverttest"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// rpcErr is a stand-in for a go-ethereum RPC error carrying revert data, as
// rpc.DataError surfaces it: a 0x-prefixed hex string from a live node or
// raw bytes from a wrapped or mocked backend.
type rpcErr struct{ data any }

func (e *rpcErr) Error() string  { return "execution reverted" }
func (e *rpcErr) ErrorData() any { return e.data }

func bigFromString(s string) *big.Int {
	b, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(s)
	}
	return b
}

// revertOf packs selector(sig) + abi.encode(args) using the ABI types in sig.
func revertOf(t *testing.T, sig string, args ...any) error {
	t.Helper()
	data, err := reverttest.Encode(sig, args...)
	require.NoError(t, err)
	return &rpcErr{data: "0x" + hex.EncodeToString(data)}
}

func TestDecodeRevert_RegistrarErrors(t *testing.T) {
	var c [32]byte
	c[0] = 1
	err := ens.DecodeRevert(revertOf(t, "CommitmentTooNew(bytes32,uint64,uint64)", c, uint64(1_700_000_060), uint64(1_700_000_000)))
	var tooNew *registrar.CommitmentTooNewError
	require.ErrorAs(t, err, &tooNew)
	require.Equal(t, c, tooNew.Commitment)
	require.Equal(t, time.Unix(1_700_000_060, 0).UTC(), tooNew.ValidFrom)
	require.True(t, errors.Is(err, ens.ErrCommitmentTooNew))

	err = ens.DecodeRevert(revertOf(t, "NameNotAvailable(string)", "vitalik"))
	require.True(t, errors.Is(err, ens.ErrNameNotAvailable))
	var na *registrar.NameNotAvailableError
	require.ErrorAs(t, err, &na)
	require.Equal(t, "vitalik", na.Label)

	err = ens.DecodeRevert(revertOf(t, "DurationTooShort(uint64,uint64)", uint64(60), uint64(2419200)))
	var short *registrar.DurationTooShortError
	require.ErrorAs(t, err, &short)
	require.Equal(t, 28*24*time.Hour, short.Min)
	require.True(t, errors.Is(err, ens.ErrDurationTooShort))

	err = ens.DecodeRevert(revertOf(t, "PaymentTokenNotSupported(address)", common.HexToAddress("0x01")))
	require.True(t, errors.Is(err, registrar.ErrPaymentTokenNotSupported))

	err = ens.DecodeRevert(revertOf(t, "UnexpiredCommitmentExists(bytes32)", c))
	require.True(t, errors.Is(err, ens.ErrUnexpiredCommitment))
}

// TestDecodeRevert_UsesGeneratedSelectors builds payloads with the abigen
// error ids so the hand-registered signatures cannot drift from the ABIs.
func TestDecodeRevert_UsesGeneratedSelectors(t *testing.T) {
	regABI := ethregistrar.NewETHRegistrar().GetABI()
	e := regABI.Errors["NameNotRenewable"]
	body, err := e.Inputs.Pack("foo")
	require.NoError(t, err)
	payload := append(append([]byte{}, e.ID.Bytes()[:4]...), body...)
	got := ens.DecodeRevert(&rpcErr{data: "0x" + hex.EncodeToString(payload)})
	require.True(t, errors.Is(got, ens.ErrNameNotRenewable), "%v", got)

	pr := permissionedregistry.NewPermissionedRegistry().GetABI()
	for name := range pr.Errors {
		e := pr.Errors[name]
		args := make([]any, len(e.Inputs))
		for i, in := range e.Inputs {
			switch in.Type.T {
			case abi.UintTy:
				switch {
				case in.Type.Size <= 8:
					args[i] = uint8(1)
				case in.Type.Size <= 16:
					args[i] = uint16(1)
				case in.Type.Size <= 32:
					args[i] = uint32(1)
				case in.Type.Size <= 64:
					args[i] = uint64(1)
				default:
					args[i] = big.NewInt(1)
				}
			case abi.AddressTy:
				args[i] = common.HexToAddress("0x02")
			case abi.StringTy:
				args[i] = "x"
			case abi.FixedBytesTy:
				args[i] = [32]byte{}
			default:
				t.Fatalf("unhandled input type %s in %s", in.Type, name)
			}
		}
		body, err := e.Inputs.Pack(args...)
		require.NoError(t, err)
		payload := append(append([]byte{}, e.ID.Bytes()[:4]...), body...)
		got := ens.DecodeRevert(&rpcErr{data: "0x" + hex.EncodeToString(payload)})
		var unknown *ens.UnknownRevertError
		require.False(t, errors.As(got, &unknown), "registry error %s is not decoded", name)
	}
}

func TestDecodeRevert_EACAndTransfer(t *testing.T) {
	roles := registry.NewRoles(registry.RoleSetResolver).Big()
	err := ens.DecodeRevert(revertOf(t, "EACUnauthorizedAccountRoles(uint256,uint256,address)", big.NewInt(0), roles, common.HexToAddress("0x03")))
	var unauth *registry.UnauthorizedRolesError
	require.ErrorAs(t, err, &unauth)
	require.True(t, unauth.Roles.Has(registry.RoleSetResolver))
	require.True(t, errors.Is(err, registry.ErrUnauthorized))
	require.Contains(t, err.Error(), "SET_RESOLVER")

	err = ens.DecodeRevert(revertOf(t, "TransferUnsafeWithMultipleAssignees(uint256,address)", big.NewInt(9), common.HexToAddress("0x04")))
	var unsafe *registry.TransferUnsafeError
	require.ErrorAs(t, err, &unsafe)
	require.Equal(t, registry.TransferUnsafeMultipleAssignees, unsafe.Reason)
	require.True(t, errors.Is(err, registry.ErrTransferUnsafe))

	err = ens.DecodeRevert(revertOf(t, "TransferDisallowed(uint256,address)", big.NewInt(9), common.HexToAddress("0x04")))
	require.True(t, errors.Is(err, registry.ErrTransferDisallowed))

	err = ens.DecodeRevert(revertOf(t, "InitializationFailed()"))
	require.ErrorIs(t, err, registry.ErrInitializationFailed)
}

func TestDecodeRevert_TokensAndStrings(t *testing.T) {
	// Only the registrar's decoder reads a token's Error(string): from any
	// other contract a reason that mentions a balance is just a reason.
	err := registrar.DecodeRevert(revertOf(t, "Error(string)", "ERC20: transfer amount exceeds allowance"))
	require.True(t, errors.Is(err, registrar.ErrInsufficientAllowance), "%v", err)
	err = registrar.DecodeRevert(revertOf(t, "Error(string)", "Dai/insufficient-balance"))
	require.True(t, errors.Is(err, registrar.ErrInsufficientBalance))
	err = ens.DecodeRevert(revertOf(t, "Error(string)", "balance of power"))
	require.False(t, errors.Is(err, registrar.ErrInsufficientBalance))
	err = ens.DecodeRevert(revertOf(t, "Error(string)", "something else"))
	var s *ens.StringRevertError
	require.ErrorAs(t, err, &s)

	err = ens.DecodeRevert(revertOf(t, "ERC20InsufficientAllowance(address,uint256,uint256)", common.HexToAddress("0x05"), big.NewInt(1), big.NewInt(2)))
	var ia *registrar.InsufficientAllowanceError
	require.ErrorAs(t, err, &ia)
	require.Equal(t, "2", ia.Required.String())
	require.True(t, errors.Is(err, registrar.ErrInsufficientAllowance))

	// Universal Resolver errors are merged into the v2 decoder.
	err = ens.DecodeRevert(revertOf(t, "ResolverNotFound(bytes)", []byte{0}))
	require.True(t, errors.Is(err, ens.ErrUnregistered))

	// Unknown payloads pass through unchanged.
	plain := errors.New("dial error")
	require.Same(t, plain, ens.DecodeRevert(plain))
	require.NoError(t, ens.DecodeRevert(nil))
}

// zeroRevert builds the revert payload of sig with every argument zero.
func zeroRevert(t *testing.T, sig string) []byte {
	t.Helper()
	var args []any
	if list := sig[strings.IndexByte(sig, '(')+1 : len(sig)-1]; list != "" {
		for _, name := range strings.Split(list, ",") {
			typ, err := abi.NewType(name, "", nil)
			require.NoError(t, err)
			goType := typ.GetType()
			if goType.Kind() == reflect.Pointer {
				args = append(args, reflect.New(goType.Elem()).Interface())
				continue
			}
			args = append(args, reflect.Zero(goType).Interface())
		}
	}
	data, err := reverttest.Encode(sig, args...)
	require.NoError(t, err)
	return data
}

// TestDecodeRevertKnowsEveryV2Error checks that each custom error the v2
// contracts raise decodes to a typed error, so a signature change in a
// regenerated binding cannot silently drop one.
func TestDecodeRevertKnowsEveryV2Error(t *testing.T) {
	for _, sig := range []string{
		"UnexpiredCommitmentExists(bytes32)", "CommitmentTooNew(bytes32,uint64,uint64)",
		"CommitmentTooOld(bytes32,uint64,uint64)", "NameNotAvailable(string)", "DurationTooShort(uint64,uint64)",
		"NameNotRenewable(string)", "NotValid(string)", "PaymentTokenNotSupported(address)",
		"SafeERC20FailedOperation(address)", "ERC20InsufficientAllowance(address,uint256,uint256)",
		"ERC20InsufficientBalance(address,uint256,uint256)", "InvalidOwner()", "MaxCommitmentAgeTooLow()",
		"UnauthorizedCaller(address)", "LabelAlreadyRegistered(string)", "LabelAlreadyReserved(string)",
		"LabelExpired(uint256)", "CannotReduceExpiry(uint64,uint64)", "CannotSetPastExpiry(uint64)",
		"TransferDisallowed(uint256,address)", "TransferUnsafeUntilRegistryIsEmancipated()",
		"TransferUnsafeWithMultipleAssignees(uint256,address)",
		"ERC1155InsufficientBalance(address,uint256,uint256,uint256)", "ERC1155InvalidSender(address)",
		"ERC1155InvalidReceiver(address)", "ERC1155MissingApprovalForAll(address,address)",
		"ERC1155InvalidApprover(address)", "ERC1155InvalidOperator(address)", "ERC1155InvalidArrayLength(uint256,uint256)",
		"EACUnauthorizedAccountRoles(uint256,uint256,address)", "EACCannotGrantRoles(uint256,uint256,address)",
		"EACCannotRevokeRoles(uint256,uint256,address)", "EACRootResourceNotAllowed()", "EACMaxAssignees(uint256,uint256)",
		"EACMinAssignees(uint256,uint256)", "EACInvalidRoleBitmap(uint256)", "EACInvalidAccount()",
		"InvalidRecord()", "InvalidContentType(uint256)", "InvalidEVMAddress(bytes)",
		"VerificationFailed(address)", "InitializationFailed()",
		"InvalidInitialization()", "NotInitializing()", "FailedCall()", "FailedDeployment()", "AddressEmptyCode(address)",
		"ERC1967InvalidImplementation(address)", "ERC1967NonPayable()", "UUPSUnauthorizedCallContext()",
		"UUPSUnsupportedProxiableUUID(bytes32)",
		"UnauthorizedNamer(address)", "OwnableUnauthorizedAccount(address)", "OwnableInvalidOwner(address)",
		// Universal Resolver errors reach v2 callers through the same path.
		"ResolverNotFound(bytes)", "ResolutionError(address,bytes)",
	} {
		got := ens.DecodeRevert(&rpcErr{data: "0x" + hex.EncodeToString(zeroRevert(t, sig))})
		var unknown *ens.UnknownRevertError
		require.False(t, errors.As(got, &unknown), "%s decoded as unknown", sig)
		var rpc *rpcErr
		require.False(t, errors.As(got, &rpc), "%s was not decoded", sig)
	}
}
