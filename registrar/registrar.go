// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registrar

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/abiutil"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var registrarBinding = ethregistrar.NewETHRegistrar()

// Secret is the commit-reveal secret of a registration.
type Secret [32]byte

// NewSecret returns a cryptographically random secret.
func NewSecret() (Secret, error) {
	var s Secret
	if _, err := rand.Read(s[:]); err != nil {
		return Secret{}, err
	}
	return s, nil
}

// Commitment holds every input of the registrar's commitment hash. The
// payment token is deliberately absent: it is chosen at registration time.
type Commitment struct {
	Label       string         // unqualified label, normalised by Hash
	Owner       common.Address // must be non-zero
	Secret      Secret
	Subregistry common.Address // zero for none
	Resolver    common.Address // zero for none
	Duration    time.Duration  // at least the registrar minimum (28 days on mainnet)
	Referrer    [32]byte
}

var commitmentArgs = abiutil.Args("string", "address", "bytes32", "address", "address", "uint64", "bytes32")

func durationSeconds(d time.Duration) uint64 {
	if d <= 0 {
		return 0
	}
	return uint64(d / time.Second)
}

// Hash computes the commitment exactly as ETHRegistrar.makeCommitment does:
// keccak256(abi.encode(label, owner, secret, subregistry, resolver,
// duration, referrer)).
func (c Commitment) Hash() (common.Hash, error) {
	label, err := names.NormalizeLabel(c.Label)
	if err != nil {
		return common.Hash{}, err
	}
	packed, err := commitmentArgs.Pack(label, c.Owner, [32]byte(c.Secret), c.Subregistry, c.Resolver, durationSeconds(c.Duration), c.Referrer)
	if err != nil {
		return common.Hash{}, err
	}
	return crypto.Keccak256Hash(packed), nil
}

// MakeCommitment is Commitment.Hash as a function.
func MakeCommitment(c Commitment) (common.Hash, error) { return c.Hash() }

// RegistrationParams are the inputs of a registration.
type RegistrationParams struct {
	Commitment

	// PaymentToken is the ERC-20 to pay with; zero selects the chain's
	// default (USDC).
	PaymentToken common.Address
}

// Price is a registration or renewal quote in token base units.
type Price struct {
	Token   common.Address
	Base    *big.Int
	Premium *big.Int
}

// Total returns Base plus Premium.
func (p Price) Total() *big.Int {
	t := new(big.Int)
	if p.Base != nil {
		t.Add(t, p.Base)
	}
	if p.Premium != nil {
		t.Add(t, p.Premium)
	}
	return t
}

// Constants are the registrar's immutable parameters. The price oracle is
// not one, since the registrar's owner can replace it: read it with
// OracleAddress.
type Constants struct {
	MinCommitmentAge    time.Duration
	MaxCommitmentAge    time.Duration
	MinRegisterDuration time.Duration
	MinRenewDuration    time.Duration
	GracePeriod         time.Duration
	Beneficiary         common.Address
	ETHRegistry         common.Address
}

// Registrar is the ETHRegistrar: v2 registration and renewal of .eth names,
// paid in ERC-20.
type Registrar struct {
	ethRenewer

	constMu sync.Mutex
	consts  *Constants // nil until read successfully
}

func newRegistrar(c *Client, addr common.Address) *Registrar {
	return &Registrar{ethRenewer: ethRenewer{client: c, addr: addr}}
}

// Constants reads the registrar parameters and caches them in this
// Registrar after the first complete read; keep the Registrar to reuse
// them. A failed read is not cached: the next call retries. The
// lock only guards the cached value, never the RPCs, so concurrent callers
// each honour their own context.
func (r *Registrar) Constants(ctx context.Context) (Constants, error) {
	r.constMu.Lock()
	cached := r.consts
	r.constMu.Unlock()
	if cached != nil {
		return *cached, nil
	}
	var err error
	c := Constants{
		MinCommitmentAge:    seconds(constant(ctx, r, &err, registrarBinding.PackMINCOMMITMENTAGE(), registrarBinding.UnpackMINCOMMITMENTAGE)),
		MaxCommitmentAge:    seconds(constant(ctx, r, &err, registrarBinding.PackMAXCOMMITMENTAGE(), registrarBinding.UnpackMAXCOMMITMENTAGE)),
		MinRegisterDuration: seconds(constant(ctx, r, &err, registrarBinding.PackMINREGISTERDURATION(), registrarBinding.UnpackMINREGISTERDURATION)),
		MinRenewDuration:    seconds(constant(ctx, r, &err, registrarBinding.PackMINRENEWDURATION(), registrarBinding.UnpackMINRENEWDURATION)),
		GracePeriod:         seconds(constant(ctx, r, &err, registrarBinding.PackGRACEPERIOD(), registrarBinding.UnpackGRACEPERIOD)),
		Beneficiary:         constant(ctx, r, &err, registrarBinding.PackBENEFICIARY(), registrarBinding.UnpackBENEFICIARY),
		ETHRegistry:         constant(ctx, r, &err, registrarBinding.PackETHREGISTRY(), registrarBinding.UnpackETHREGISTRY),
	}
	if err != nil {
		return Constants{}, err
	}
	r.constMu.Lock()
	r.consts = &c
	r.constMu.Unlock()
	return c, nil
}

// constant reads one registrar constant unless an earlier read failed,
// keeping the first error in *errp.
func constant[T any](ctx context.Context, r *Registrar, errp *error, data []byte, unpack func([]byte) (T, error)) T {
	var v T
	if *errp == nil {
		v, *errp = viewAs(ctx, r.client, r.addr, data, unpack)
	}
	return v
}

// OracleAddress returns the oracle the registrar currently prices with.
func (r *Registrar) OracleAddress(ctx context.Context) (common.Address, error) {
	return viewAs(ctx, r.client, r.addr, registrarBinding.PackRentPriceOracle(), registrarBinding.UnpackRentPriceOracle)
}

// IsAvailable reports whether a label can be registered: it is neither
// registered, reserved for a v1 name, nor within the grace period.
func (r *Registrar) IsAvailable(ctx context.Context, label string) (bool, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, registrarBinding.PackIsAvailable(label), registrarBinding.UnpackIsAvailable)
}

// IsValid reports whether the oracle accepts the label (length and
// characters) and the label is ENSIP-15 normalised.
func (r *Registrar) IsValid(ctx context.Context, label string) (bool, error) {
	normalised, err := names.NormalizeLabel(label)
	if err != nil {
		return false, err
	}
	if normalised != label {
		return false, nil // the registrar accepts only the normal form
	}
	o, err := r.client.Oracle(ctx)
	if err != nil {
		return false, err
	}
	return o.IsValid(ctx, label)
}

// RegisterPrice quotes a registration in the given token. It reverts (as a
// typed error) when the name is not available or the duration too short.
func (r *Registrar) RegisterPrice(ctx context.Context, label string, duration time.Duration, token common.Address) (Price, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return Price{}, err
	}
	token = r.client.paymentToken(token)
	p, err := viewAs(ctx, r.client, r.addr, registrarBinding.PackGetRegisterPrice(label, durationSeconds(duration), token), registrarBinding.UnpackGetRegisterPrice)
	if err != nil {
		return Price{}, err
	}
	return Price{Token: token, Base: p.Base, Premium: p.Premium}, nil
}

// MakeCommitmentOnChain asks the registrar for the commitment hash; it is a
// pure function and exists mainly to verify Commitment.Hash.
func (r *Registrar) MakeCommitmentOnChain(ctx context.Context, c Commitment) (common.Hash, error) {
	label, err := names.NormalizeLabel(c.Label)
	if err != nil {
		return common.Hash{}, err
	}
	data, err := registrarBinding.TryPackMakeCommitment(label, c.Owner, c.Secret, c.Subregistry, c.Resolver, durationSeconds(c.Duration), c.Referrer)
	if err != nil {
		return common.Hash{}, err
	}
	h, err := viewAs(ctx, r.client, r.addr, data, registrarBinding.UnpackMakeCommitment)
	return common.Hash(h), err
}

// CommitmentAt returns when a commitment was made, or the zero time.
func (r *Registrar) CommitmentAt(ctx context.Context, commitment common.Hash) (time.Time, error) {
	v, err := viewAs(ctx, r.client, r.addr, registrarBinding.PackCommitmentAt(commitment), registrarBinding.UnpackCommitmentAt)
	if err != nil || v == 0 {
		return time.Time{}, err
	}
	return unixTime(v), nil
}

// CommitmentWindow returns the interval during which register() accepts
// the commitment. Both times are zero when there is no commitment.
func (r *Registrar) CommitmentWindow(ctx context.Context, commitment common.Hash) (time.Time, time.Time, error) {
	at, err := r.CommitmentAt(ctx, commitment)
	if err != nil || at.IsZero() {
		return time.Time{}, time.Time{}, err
	}
	c, err := r.Constants(ctx)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return at.Add(c.MinCommitmentAge), at.Add(c.MaxCommitmentAge), nil
}

// isNoCommitment reports a missing commitment, which a node that has not
// yet seen the commit transaction also reports.
func isNoCommitment(err error) bool { return errors.Is(err, ErrNoCommitment) }

// commitmentWindow is CommitmentWindow that returns ErrNoCommitment for a
// commitment that does not exist.
func (r *Registrar) commitmentWindow(ctx context.Context, commitment common.Hash) (time.Time, time.Time, error) {
	from, to, err := r.CommitmentWindow(ctx, commitment)
	if err == nil && from.IsZero() {
		err = ErrNoCommitment
	}
	return from, to, err
}

// WaitForCommitment blocks until the commitment is old enough to register
// against, polling the chain's head timestamp. It returns ErrNoCommitment
// for a commitment that was never made or was already consumed by register,
// and ErrCommitmentExpired once the window has passed.
func (r *Registrar) WaitForCommitment(ctx context.Context, commitment common.Hash) error {
	var from, to time.Time
	err := r.client.conn.Lag.Retry(ctx, func() error {
		var err error
		from, to, err = r.commitmentWindow(ctx, commitment)
		return err
	}, isNoCommitment)
	if err != nil {
		return err
	}
	// The wait is for the chain to advance, so it reads the head even on a
	// client pinned to a block.
	head := *r.client.conn
	head.Block = nil
	for {
		now, err := head.ChainTime(ctx)
		if err != nil {
			return err
		}
		if !now.Before(to) {
			return ErrCommitmentExpired
		}
		if !now.Before(from) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(from.Sub(now), 5*time.Second)):
		}
	}
}

// Commit packs commit(hash) and returns the hash.
func (r *Registrar) Commit(c Commitment) (chain.Call, common.Hash, error) {
	h, err := c.Hash()
	if err != nil {
		return chain.Call{}, common.Hash{}, err
	}
	return r.call(registrarBinding.PackCommit(h)), h, nil
}

// Register packs register(...). CheckRegister is its pre-flight.
func (r *Registrar) Register(p RegistrationParams) (chain.Call, error) {
	label, err := names.NormalizeLabel(p.Label)
	if err != nil {
		return chain.Call{}, err
	}
	token := r.client.paymentToken(p.PaymentToken)
	data, err := registrarBinding.TryPackRegister(label, p.Owner, p.Secret, p.Subregistry, p.Resolver, durationSeconds(p.Duration), token, p.Referrer)
	if err != nil {
		return chain.Call{}, err
	}
	return r.client.paidCall(r.addr, data, token), nil
}

// CheckRegister checks what register will: the owner, the duration, the
// commitment window, availability, and payer's ERC-20 balance and allowance
// for the price. It returns the typed error the registrar would revert
// with, carrying details the revert does not, such as when a commitment
// becomes valid.
func (r *Registrar) CheckRegister(ctx context.Context, payer common.Address, p RegistrationParams) error {
	if p.Owner == (common.Address{}) {
		return &registry.InvalidOwnerError{}
	}
	consts, err := r.Constants(ctx)
	if err != nil {
		return err
	}
	if p.Duration < consts.MinRegisterDuration {
		return &DurationTooShortError{Duration: p.Duration, Min: consts.MinRegisterDuration}
	}
	h, err := p.Hash()
	if err != nil {
		return err
	}
	return r.client.conn.Lag.Retry(ctx, func() error { return r.checkRegister(ctx, payer, p, h) }, func(err error) bool {
		return isNoCommitment(err) || errors.Is(err, ErrCommitmentTooNew) || isPaymentShortfall(err)
	})
}

// checkRegister is the part of CheckRegister that depends on chain state.
func (r *Registrar) checkRegister(ctx context.Context, payer common.Address, p RegistrationParams, commitment common.Hash) error {
	from, to, err := r.commitmentWindow(ctx, commitment)
	if err != nil {
		return err
	}
	now, err := r.client.conn.ChainTime(ctx)
	if err != nil {
		return err
	}
	if now.Before(from) {
		return &CommitmentTooNewError{Commitment: commitment, ValidFrom: from, BlockTime: now}
	}
	if !now.Before(to) {
		return &CommitmentTooOldError{Commitment: commitment, ValidTo: to, BlockTime: now}
	}
	available, err := r.IsAvailable(ctx, p.Label)
	if err != nil {
		return err
	}
	if !available {
		return &NameNotAvailableError{Label: p.Label}
	}
	price, err := r.RegisterPrice(ctx, p.Label, p.Duration, p.PaymentToken)
	if err != nil {
		return err
	}
	return r.client.checkPayment(ctx, price.Token, payer, r.addr, price.Total())
}

// RegistrationResult is decoded from the NameRegistered event.
type RegistrationResult struct {
	TokenID      *big.Int
	Label        string
	Owner        common.Address
	Subregistry  common.Address
	Resolver     common.Address
	Duration     time.Duration
	PaymentToken common.Address
	Referrer     [32]byte
	Base         *big.Int
	Premium      *big.Int
}

// ParseRegistered finds the registrar's NameRegistered event in a receipt.
func (r *Registrar) ParseRegistered(receipt *types.Receipt) (*RegistrationResult, error) {
	for _, log := range receipt.Logs {
		if log.Address != r.addr {
			continue
		}
		ev, err := registrarBinding.UnpackNameRegisteredEvent(log)
		if chain.IsOtherEvent(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ens: decode NameRegistered event: %w", err)
		}
		return &RegistrationResult{
			TokenID: ev.TokenId, Label: ev.Label, Owner: ev.Owner, Subregistry: ev.Subregistry, Resolver: ev.Resolver,
			Duration: seconds(ev.Duration), PaymentToken: ev.PaymentToken, Referrer: ev.Referrer,
			Base: ev.Base, Premium: ev.Premium,
		}, nil
	}
	return nil, errors.New("ens: no NameRegistered event in receipt")
}
