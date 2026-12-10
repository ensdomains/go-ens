// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registrar

import (
	"context"
	"math/big"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/rentpriceoracle"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
)

var oracleBinding = rentpriceoracle.NewStandardRentPriceOracle()

// PriceDecimals is the number of decimals of the oracle's standard unit:
// prices are quoted in USD times 1e12 before conversion to a token.
const PriceDecimals = 12

// Oracle is the StandardRentPriceOracle: label validity, base rates by
// label length, multi-year discounts, the post-expiry premium and the
// conversion of standard units to payment tokens.
type Oracle struct {
	client *Client
	addr   common.Address
}

func newOracle(c *Client, addr common.Address) *Oracle { return &Oracle{client: c, addr: addr} }

// Address returns the oracle contract address.
func (o *Oracle) Address() common.Address { return o.addr }

// IsValid reports whether the oracle prices the label at all (it rejects
// labels of fewer than three codepoints on mainnet).
func (o *Oracle) IsValid(ctx context.Context, label string) (bool, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackIsValid(label), oracleBinding.UnpackIsValid)
}

// IsPaymentToken reports whether the oracle accepts a token.
func (o *Oracle) IsPaymentToken(ctx context.Context, token common.Address) (bool, error) {
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackIsPaymentToken(token), oracleBinding.UnpackIsPaymentToken)
}

// PaymentTokenRatio returns the numerator and denominator that convert
// standard units to the token: amount = ceil(value * numer / denom).
func (o *Oracle) PaymentTokenRatio(ctx context.Context, token common.Address) (*big.Int, *big.Int, error) {
	r, err := viewAs(ctx, o.client, o.addr, oracleBinding.PackGetPaymentTokenRatio(token), oracleBinding.UnpackGetPaymentTokenRatio)
	if err != nil {
		return nil, nil, err
	}
	return r.Numer, r.Denom, nil
}

// BaseRates returns the per-second price in standard units indexed by
// label length in codepoints (index 0 is unused; the last entry applies to
// every longer label).
func (o *Oracle) BaseRates(ctx context.Context) ([]*big.Int, error) {
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackGetBaseRates(), oracleBinding.UnpackGetBaseRates)
}

// DiscountPoint is a multi-year discount: durations of at least Duration
// pay Numer / DiscountDenominator of the base price.
type DiscountPoint struct {
	Duration time.Duration
	Numer    *big.Int
}

// DiscountPoints returns the discount schedule.
func (o *Oracle) DiscountPoints(ctx context.Context) ([]DiscountPoint, error) {
	pts, err := viewAs(ctx, o.client, o.addr, oracleBinding.PackGetDiscountPoints(), oracleBinding.UnpackGetDiscountPoints)
	if err != nil {
		return nil, err
	}
	res := make([]DiscountPoint, len(pts))
	for i, p := range pts {
		res[i] = DiscountPoint{Duration: seconds(p.Duration), Numer: p.Numer}
	}
	return res, nil
}

// DiscountDenominator returns the denominator of the discount numerators.
func (o *Oracle) DiscountDenominator(ctx context.Context) (*big.Int, error) {
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackDISCOUNTDENOMINATOR(), oracleBinding.UnpackDISCOUNTDENOMINATOR)
}

// ApplyDiscount applies the duration discount to a standard-unit amount.
func (o *Oracle) ApplyDiscount(ctx context.Context, amount *big.Int, duration time.Duration) (*big.Int, error) {
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackApplyDiscount(amount, durationSeconds(duration)), oracleBinding.UnpackApplyDiscount)
}

// BasePrice returns the discounted base price of a label for a duration,
// in standard units.
func (o *Oracle) BasePrice(ctx context.Context, label string, duration time.Duration) (*big.Int, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackGetBasePrice(label, durationSeconds(duration)), oracleBinding.UnpackGetBasePrice)
}

// PremiumPriceAfter returns the premium, in standard units, at a given
// time after a name became available.
func (o *Oracle) PremiumPriceAfter(ctx context.Context, since time.Duration) (*big.Int, error) {
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackGetPremiumPriceAfter(durationSeconds(since)), oracleBinding.UnpackGetPremiumPriceAfter)
}

// PremiumParameters returns the initial premium (standard units), its
// halving period and the period after which it reaches zero.
func (o *Oracle) PremiumParameters(ctx context.Context) (*big.Int, time.Duration, time.Duration, error) {
	initial, err := viewAs(ctx, o.client, o.addr, oracleBinding.PackPREMIUMPRICEINITIAL(), oracleBinding.UnpackPREMIUMPRICEINITIAL)
	if err != nil {
		return nil, 0, 0, err
	}
	h, err := viewAs(ctx, o.client, o.addr, oracleBinding.PackPREMIUMHALVINGPERIOD(), oracleBinding.UnpackPREMIUMHALVINGPERIOD)
	if err != nil {
		return nil, 0, 0, err
	}
	p, err := viewAs(ctx, o.client, o.addr, oracleBinding.PackPREMIUMPERIOD(), oracleBinding.UnpackPREMIUMPERIOD)
	if err != nil {
		return nil, 0, 0, err
	}
	return initial, seconds(h), seconds(p), nil
}

// ConvertUnits converts a standard-unit amount to token units.
func (o *Oracle) ConvertUnits(ctx context.Context, amount *big.Int, token common.Address) (*big.Int, error) {
	return viewAs(ctx, o.client, o.addr, oracleBinding.PackConvertUnits(amount, token), oracleBinding.UnpackConvertUnits)
}

// Length returns the label length the oracle prices on (codepoints).
func (o *Oracle) Length(ctx context.Context, label string) (uint64, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return 0, err
	}
	n, err := viewAs(ctx, o.client, o.addr, oracleBinding.PackGetLength(label), oracleBinding.UnpackGetLength)
	if err != nil {
		return 0, err
	}
	return n.Uint64(), nil
}
