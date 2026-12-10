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

type renewWire struct {
	Label    string
	Duration uint64
	Referrer [32]byte
}

func (rd RenewData) wire() (renewWire, error) {
	label, err := names.NormalizeLabel(rd.Label)
	if err != nil {
		return renewWire{}, err
	}
	return renewWire{Label: label, Duration: durationSeconds(rd.Duration), Referrer: rd.Referrer}, nil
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

// RenewerV1 is ETHRenewerV1: it renews names that are still held in the v1
// registrar (reserved on v2), keeping the v1 expiry and NameWrapper in sync.
type RenewerV1 struct {
	client *Client
	addr   common.Address
}

func newRenewerV1(c *Client, addr common.Address) *RenewerV1 {
	return &RenewerV1{client: c, addr: addr}
}

// Address returns the renewer contract address.
func (r *RenewerV1) Address() common.Address { return r.addr }

func (r *RenewerV1) view(ctx context.Context, data []byte) ([]byte, error) {
	return r.client.view(ctx, r.addr, data)
}

func (r *RenewerV1) call(data []byte) chain.Call { return r.client.call(r.addr, data) }

// IsRenewable reports whether the label is reserved for a v1 name or in the
// reserved grace period.
func (r *RenewerV1) IsRenewable(ctx context.Context, label string) (bool, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, renewerV1Binding.PackIsRenewable(label), renewerV1Binding.UnpackIsRenewable)
}

// RenewPrice quotes a renewal in the given token.
func (r *RenewerV1) RenewPrice(ctx context.Context, label string, duration time.Duration, token common.Address) (*big.Int, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, renewerV1Binding.PackGetRenewPrice(label, durationSeconds(duration), r.client.paymentToken(token)), renewerV1Binding.UnpackGetRenewPrice)
}

// RemainingGracePeriod returns how long the v1 name stays renewable.
func (r *RenewerV1) RemainingGracePeriod(ctx context.Context, label string) (time.Duration, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return 0, err
	}
	out, err := r.view(ctx, renewerV1Binding.PackGetRemainingGracePeriod(label))
	if err != nil {
		return 0, err
	}
	v, err := renewerV1Binding.UnpackGetRemainingGracePeriod(out)
	return time.Duration(v) * time.Second, err
}

// GracePeriod returns the renewer's grace period (the v2 grace plus the
// migration bonus).
func (r *RenewerV1) GracePeriod(ctx context.Context) (time.Duration, error) {
	out, err := r.view(ctx, renewerV1Binding.PackGRACEPERIOD())
	if err != nil {
		return 0, err
	}
	v, err := renewerV1Binding.UnpackGRACEPERIOD(out)
	return time.Duration(v) * time.Second, err
}

// Renew packs renew((label,duration,referrer), token).
func (r *RenewerV1) Renew(rd RenewData, token common.Address) (chain.Call, error) {
	w, err := rd.wire()
	if err != nil {
		return chain.Call{}, err
	}
	token = r.client.paymentToken(token)
	data, err := renewerV1Binding.TryPackRenew(ethrenewerv1.RenewData(w), token)
	if err != nil {
		return chain.Call{}, err
	}
	return r.client.paidCall(r.addr, data, token), nil
}

// RenewBatch packs renewBatch(rds, token).
func (r *RenewerV1) RenewBatch(rds []RenewData, token common.Address) (chain.Call, error) {
	wires := make([]ethrenewerv1.RenewData, 0, len(rds))
	for _, rd := range rds {
		w, err := rd.wire()
		if err != nil {
			return chain.Call{}, err
		}
		wires = append(wires, ethrenewerv1.RenewData(w))
	}
	token = r.client.paymentToken(token)
	data, err := renewerV1Binding.TryPackRenewBatch(wires, token)
	if err != nil {
		return chain.Call{}, err
	}
	return r.client.paidCall(r.addr, data, token), nil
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

// ParseRenewed finds every NameRenewed event of the renewer in a receipt.
func (r *RenewerV1) ParseRenewed(receipt *types.Receipt) ([]RenewalResult, error) {
	var out []RenewalResult
	for _, log := range receipt.Logs {
		if log.Address != r.addr {
			continue
		}
		ev, err := renewerV1Binding.UnpackNameRenewedEvent(log)
		if chain.IsOtherEvent(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ens: decode NameRenewed event: %w", err)
		}
		out = append(out, RenewalResult{
			TokenID: ev.TokenId, Label: ev.Label, Duration: seconds(ev.Duration),
			NewExpiry: time.Unix(int64(ev.NewExpiry), 0).UTC(), PaymentToken: ev.PaymentToken, Referrer: ev.Referrer, Amount: ev.Amount,
		})
	}
	if len(out) == 0 {
		return nil, errors.New("ens: no NameRenewed event in receipt")
	}
	return out, nil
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
