// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registrar

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethrenewerv1"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var renewerV1Binding = ethrenewerv1.NewETHRenewerV1()

// RenewData describes one renewal: the wire tuple (string,uint64,bytes32).
type RenewData struct {
	Label    string
	Duration time.Duration
	Referrer [32]byte
}

func (rd RenewData) wire() (ethregistrar.RenewData, error) {
	label, err := names.NormalizeLabel(rd.Label)
	if err != nil {
		return ethregistrar.RenewData{}, err
	}
	return ethregistrar.RenewData{Label: label, Duration: durationSeconds(rd.Duration), Referrer: rd.Referrer}, nil
}

// RenewalResult is decoded from a NameRenewed event.
type RenewalResult struct {
	TokenID      *big.Int
	Label        string
	Duration     time.Duration
	NewExpiry    time.Time
	PaymentToken common.Address
	Referrer     [32]byte
	Amount       *big.Int
}

// Renewer is the IETHRenewer interface, implemented by the ETHRegistrar for
// v2-registered names and by ETHRenewerV1 for unmigrated v1 names.
type Renewer interface {
	Address() common.Address
	IsRenewable(ctx context.Context, label string) (bool, error)
	RenewPrice(ctx context.Context, label string, duration time.Duration, token common.Address) (*big.Int, error)
	RemainingGracePeriod(ctx context.Context, label string) (time.Duration, error)
	GracePeriod(ctx context.Context) (time.Duration, error)
	Renew(rd RenewData, token common.Address) (chain.Call, error)
	RenewBatch(rds []RenewData, token common.Address) (chain.Call, error)
	ParseRenewed(receipt *types.Receipt) ([]RenewalResult, error)
}

var (
	_ Renewer = (*Registrar)(nil)
	_ Renewer = (*RenewerV1)(nil)
)

// ethRenewer implements Renewer for both the ETHRegistrar and ETHRenewerV1.
// The two contracts declare IETHRenewer with the same ABI, so the
// ETHRegistrar binding packs and decodes it for either
// (TestRenewerABIsMatch checks that the selectors and event agree).
type ethRenewer struct {
	client *Client
	addr   common.Address
}

// Address returns the contract address.
func (r *ethRenewer) Address() common.Address { return r.addr }

func (r *ethRenewer) call(data []byte) chain.Call { return r.client.call(r.addr, data) }

// IsRenewable reports whether this contract can renew the label. The
// ETHRegistrar renews a name registered on v2 or in its post-registration
// grace period; ETHRenewerV1 renews a name reserved for a v1 name or in the
// reserved grace period.
func (r *ethRenewer) IsRenewable(ctx context.Context, label string) (bool, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, registrarBinding.PackIsRenewable(label), registrarBinding.UnpackIsRenewable)
}

// RenewPrice quotes a renewal in the given token. Renewals carry no premium.
func (r *ethRenewer) RenewPrice(ctx context.Context, label string, duration time.Duration, token common.Address) (*big.Int, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, registrarBinding.PackGetRenewPrice(label, durationSeconds(duration), r.client.paymentToken(token)), registrarBinding.UnpackGetRenewPrice)
}

// RemainingGracePeriod returns how long an expired name stays renewable
// through this contract.
func (r *ethRenewer) RemainingGracePeriod(ctx context.Context, label string) (time.Duration, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return 0, err
	}
	v, err := viewAs(ctx, r.client, r.addr, registrarBinding.PackGetRemainingGracePeriod(label), registrarBinding.UnpackGetRemainingGracePeriod)
	return seconds(v), err
}

// GracePeriod returns the contract's grace period. For ETHRenewerV1 it is
// the v2 grace period plus the migration bonus.
func (r *ethRenewer) GracePeriod(ctx context.Context) (time.Duration, error) {
	v, err := viewAs(ctx, r.client, r.addr, registrarBinding.PackGRACEPERIOD(), registrarBinding.UnpackGRACEPERIOD)
	return seconds(v), err
}

// Renew packs renew((label,duration,referrer), token).
func (r *ethRenewer) Renew(rd RenewData, token common.Address) (chain.Call, error) {
	w, err := rd.wire()
	if err != nil {
		return chain.Call{}, err
	}
	token = r.client.paymentToken(token)
	data, err := registrarBinding.TryPackRenew(w, token)
	if err != nil {
		return chain.Call{}, err
	}
	return r.client.paidCall(r.addr, data, token), nil
}

// RenewBatch packs renewBatch(rds, token).
func (r *ethRenewer) RenewBatch(rds []RenewData, token common.Address) (chain.Call, error) {
	wires := make([]ethregistrar.RenewData, 0, len(rds))
	for _, rd := range rds {
		w, err := rd.wire()
		if err != nil {
			return chain.Call{}, err
		}
		wires = append(wires, w)
	}
	token = r.client.paymentToken(token)
	data, err := registrarBinding.TryPackRenewBatch(wires, token)
	if err != nil {
		return chain.Call{}, err
	}
	return r.client.paidCall(r.addr, data, token), nil
}

// ParseRenewed finds every NameRenewed event of this contract in a receipt.
func (r *ethRenewer) ParseRenewed(receipt *types.Receipt) ([]RenewalResult, error) {
	var out []RenewalResult
	for _, log := range receipt.Logs {
		if log.Address != r.addr {
			continue
		}
		ev, err := registrarBinding.UnpackNameRenewedEvent(log)
		if chain.IsOtherEvent(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ens: decode NameRenewed event: %w", err)
		}
		out = append(out, RenewalResult{
			TokenID: ev.TokenId, Label: ev.Label, Duration: seconds(ev.Duration),
			NewExpiry: unixTime(ev.NewExpiry), PaymentToken: ev.PaymentToken, Referrer: ev.Referrer, Amount: ev.Amount,
		})
	}
	if len(out) == 0 {
		return nil, errors.New("ens: no NameRenewed event in receipt")
	}
	return out, nil
}

// RenewerV1 is ETHRenewerV1: it renews names that are still held in the v1
// registrar (reserved on v2), keeping the v1 expiry and NameWrapper in sync.
type RenewerV1 struct {
	ethRenewer
}

func newRenewerV1(c *Client, addr common.Address) *RenewerV1 {
	return &RenewerV1{ethRenewer{client: c, addr: addr}}
}

// SyncWrapper packs syncWrapper(labels), which refreshes NameWrapper
// expiries of wrapped v1 names after a renewal.
func (r *RenewerV1) SyncWrapper(labels []string) (chain.Call, error) {
	norm := make([]string, 0, len(labels))
	for _, l := range labels {
		n, err := names.NormalizeLabel(l)
		if err != nil {
			return chain.Call{}, err
		}
		norm = append(norm, n)
	}
	data, err := renewerV1Binding.TryPackSyncWrapper(norm)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// Routing.

// ChooseRenewer picks the renewer for a .eth label from the .eth registry's
// state and confirms the choice with the renewer's own isRenewable:
//
//	REGISTERED, or AVAILABLE with a previous owner inside the grace period: ETHRegistrar
//	RESERVED, or AVAILABLE with no owner inside the grace period:           ETHRenewerV1
//	anything else:                                                           ErrNameNotRenewable
func (c *Client) ChooseRenewer(ctx context.Context, label string) (Renewer, *registry.State, error) {
	st, err := c.registries.ETHRegistry().State(ctx, label)
	if err != nil {
		return nil, nil, err
	}
	var candidate Renewer
	switch st.Status {
	case registry.StatusRegistered:
		candidate = c.ETHRegistrar()
	case registry.StatusReserved:
		candidate = c.RenewerV1()
	case registry.StatusAvailable:
		fallthrough
	default:
		if st.Expiry.IsZero() {
			return nil, st, &NameNotRenewableError{Label: label}
		}
		grace, err := c.ETHRegistrar().GracePeriod(ctx)
		if err != nil {
			return nil, st, err
		}
		now, err := c.conn.ChainTime(ctx)
		if err != nil {
			return nil, st, err
		}
		if now.After(st.Expiry.Add(grace)) {
			return nil, st, &NameNotRenewableError{Label: label}
		}
		if st.LatestOwner != (common.Address{}) {
			candidate = c.ETHRegistrar()
		} else {
			candidate = c.RenewerV1()
		}
	}
	ok, err := candidate.IsRenewable(ctx, label)
	if err != nil {
		return nil, st, err
	}
	if !ok {
		return nil, st, &NameNotRenewableError{Label: label}
	}
	return candidate, st, nil
}

// Renew plans a renewal paid by payer: it routes to the right renewer and
// returns the approval of the price, when payer's allowance does not cover
// it, followed by the renewal. It returns *InsufficientBalanceError when
// payer cannot pay.
func (c *Client) Renew(ctx context.Context, payer common.Address, rd RenewData, token common.Address) (chain.Plan, error) {
	return c.RenewBatch(ctx, payer, []RenewData{rd}, token)
}

// RenewBatch is Renew for several labels in one transaction. The labels
// must all route to the same renewer; it returns ErrMixedRenewers when they
// do not.
func (c *Client) RenewBatch(ctx context.Context, payer common.Address, rds []RenewData, token common.Address) (chain.Plan, error) {
	if len(rds) == 0 {
		return chain.Plan{}, &NameNotRenewableError{}
	}
	var renewer Renewer
	token = c.paymentToken(token)
	total := new(big.Int)
	for _, rd := range rds {
		r, _, err := c.ChooseRenewer(ctx, rd.Label)
		if err != nil {
			return chain.Plan{}, err
		}
		if renewer != nil && r.Address() != renewer.Address() {
			return chain.Plan{}, ErrMixedRenewers
		}
		renewer = r
		amount, err := r.RenewPrice(ctx, rd.Label, rd.Duration, token)
		if err != nil {
			return chain.Plan{}, err
		}
		total.Add(total, amount)
	}
	var plan chain.Plan
	if err := c.planPayment(ctx, &plan, token, payer, renewer.Address(), total); err != nil {
		return chain.Plan{}, err
	}
	var call chain.Call
	var err error
	if len(rds) == 1 {
		call, err = renewer.Renew(rds[0], token)
	} else {
		call, err = renewer.RenewBatch(rds, token)
	}
	if err != nil {
		return chain.Plan{}, err
	}
	plan.Add(chain.StepRenew, call)
	return plan, nil
}
