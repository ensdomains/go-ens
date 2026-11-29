// Copyright 2019 - 2023 Weald Technology Trading.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"

	ens "github.com/ensdomains/go-ens/v5"

	"github.com/ensdomains/go-ens/v5/contracts/v1/baseregistrar"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"golang.org/x/crypto/sha3"
)

// BaseRegistrar is the structure for the registrar.
type BaseRegistrar struct {
	backend      bind.ContractBackend
	domain       string
	Contract     *baseregistrar.Contract
	ContractAddr common.Address
}

// NewBaseRegistrar obtains the registrar contract for a given domain.
func NewBaseRegistrar(backend bind.ContractBackend, domain string) (*BaseRegistrar, error) {
	address, err := RegistrarContractAddress(backend, domain)
	if err != nil {
		return nil, err
	}

	if address == ens.UnknownAddress {
		return nil, fmt.Errorf("no registrar for domain %s", domain)
	}

	return newBaseRegistrarAt(backend, domain, address)
}

// NewBaseRegistrarAt binds the registrar contract at a known address.
func NewBaseRegistrarAt(backend bind.ContractBackend, domain string, address common.Address) (*BaseRegistrar, error) {
	return newBaseRegistrarAt(backend, domain, address)
}

func newBaseRegistrarAt(backend bind.ContractBackend, domain string, address common.Address) (*BaseRegistrar, error) {
	contract, err := baseregistrar.NewContract(address, backend)
	if err != nil {
		return nil, err
	}

	supported, err := contract.SupportsInterface(nil, [4]byte{0x28, 0xed, 0x4f, 0x6c})
	if err != nil {
		return nil, err
	}
	if !supported {
		return nil, fmt.Errorf("purported registrar for domain %s does not support reclaim functionality", domain)
	}

	return &BaseRegistrar{
		backend:      backend,
		domain:       domain,
		Contract:     contract,
		ContractAddr: address,
	}, nil
}

// PriorAuctionContract obtains the previous (auction) registrar contract.
func (r *BaseRegistrar) PriorAuctionContract() (*AuctionRegistrar, error) {
	address, err := r.Contract.PreviousRegistrar(nil)
	if err != nil {
		if revert.IsRevert(err) {
			// The current BaseRegistrar has no previousRegistrar() and
			// reverts: there is no prior registrar.
			return nil, nil
		}
		return nil, fmt.Errorf("previousRegistrar: %w", err)
	}
	auctionContract, err := NewAuctionRegistrarAt(r.backend, r.domain, address)
	if err != nil {
		return nil, fmt.Errorf("failed to instantiate prior auction contract: %w", err)
	}

	// Confirm ths really is an auction contract by trying to create (but not submit) a bid.
	var shaBid [32]byte
	var emptyHash [32]byte
	sha := sha3.NewLegacyKeccak256()
	if _, err := sha.Write(emptyHash[:]); err != nil {
		return nil, err
	}
	if _, err := sha.Write(ens.UnknownAddress.Bytes()); err != nil {
		return nil, err
	}
	var amountBytes [32]byte
	if _, err := sha.Write(amountBytes[:]); err != nil {
		return nil, err
	}
	if _, err := sha.Write(emptyHash[:]); err != nil {
		return nil, err
	}
	sha.Sum(shaBid[:0])

	contractShaBid, err := auctionContract.ShaBid(emptyHash, ens.UnknownAddress, big.NewInt(0), emptyHash)
	if err != nil {
		return nil, fmt.Errorf("failed to confirm auction contract: %w", err)
	}
	if !bytes.Equal(contractShaBid[:], shaBid[:]) {
		return nil, errors.New("failed to confirm auction contract")
	}

	return auctionContract, nil
}

// RegisteredWith returns one of "temporary", "permanent" or "none" for the
// registrar on which this name is registered.
func (r *BaseRegistrar) RegisteredWith(domain string) (string, error) {
	name, err := ens.UnqualifiedName(domain, r.domain)
	if err != nil {
		return "", err
	}
	// See if we're registered at all - fetch the owner to find out.
	registry, err := NewRegistry(r.backend)
	if err != nil {
		return "", err
	}
	owner, err := registry.Owner(domain)
	if err != nil {
		return "", err
	}

	// Fetch the temporary registrar and see if we're registered there.
	auctionRegistrar, err := r.PriorAuctionContract()
	if err != nil {
		return "", err
	}
	if auctionRegistrar != nil {
		state, err := auctionRegistrar.State(name)
		if err != nil {
			return "", err
		}
		if state == "Won" || state == "Owned" {
			return "temporary", nil
		}
	}

	// No temporary registrar or no entry in same.
	if owner == ens.UnknownAddress {
		return "none", nil
	}
	return "permanent", nil
}

// Owner obtains the owner of the underlying token that represents the name.
func (r *BaseRegistrar) Owner(domain string) (common.Address, error) {
	name, err := ens.UnqualifiedName(domain, r.domain)
	if err != nil {
		return ens.UnknownAddress, err
	}
	labelHash, err := ens.LabelHash(name)
	if err != nil {
		return ens.UnknownAddress, err
	}
	owner, err := r.Contract.OwnerOf(nil, new(big.Int).SetBytes(labelHash[:]))
	// Registrar reverts rather than provide a 0 owner, so...
	if err != nil && err.Error() == "execution reverted" {
		return ens.UnknownAddress, nil
	}
	return owner, err
}

// SetOwner sets the owner of the token holding the name.
func (r *BaseRegistrar) SetOwner(opts *bind.TransactOpts, domain string, newOwner common.Address) (*types.Transaction, error) {
	name, err := ens.UnqualifiedName(domain, r.domain)
	if err != nil {
		return nil, err
	}
	owner, err := r.Owner(name)
	if err != nil {
		return nil, err
	}
	labelHash, err := ens.LabelHash(name)
	if err != nil {
		return nil, err
	}
	id := new(big.Int).SetBytes(labelHash[:])
	return r.Contract.TransferFrom(opts, owner, newOwner, id)
}

// Expiry obtains the unix timestamp at which the registration expires.
func (r *BaseRegistrar) Expiry(domain string) (*big.Int, error) {
	name, err := ens.UnqualifiedName(domain, r.domain)
	if err != nil {
		return nil, err
	}
	labelHash, err := ens.LabelHash(name)
	if err != nil {
		return nil, err
	}
	id := new(big.Int).SetBytes(labelHash[:])
	return r.Contract.NameExpires(nil, id)
}

// Reclaim reclaims a domain by the owner.
func (r *BaseRegistrar) Reclaim(opts *bind.TransactOpts, domain string, newOwner common.Address) (*types.Transaction, error) {
	name, err := ens.UnqualifiedName(domain, r.domain)
	if err != nil {
		return nil, err
	}
	labelHash, err := ens.LabelHash(name)
	if err != nil {
		return nil, err
	}
	id := new(big.Int).SetBytes(labelHash[:])
	return r.Contract.Reclaim(opts, id, newOwner)
}
