// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Resolve a name, read a record and look up a primary name.
func ExampleClient_Address() {
	ctx := context.Background()
	backend, err := ethclient.Dial("https://ethereum.example/rpc")
	if err != nil {
		panic(err)
	}
	c, err := ens.NewClient(ctx, backend)
	if err != nil {
		panic(err)
	}

	addr, err := c.Address(ctx, "vitalik.eth")
	if err != nil {
		panic(err)
	}
	url, err := c.Text(ctx, "vitalik.eth", "url")
	if errors.Is(err, ens.ErrNotSet) {
		url = "(no url record)"
	} else if err != nil {
		panic(err)
	}
	primary, err := c.PrimaryName(ctx, addr)
	if err != nil {
		panic(err)
	}
	fmt.Println(addr, url, primary)
}

// Fetch several records in one round trip.
func ExampleClient_Records() {
	ctx := context.Background()
	var c *ens.Client // from ens.NewClient

	optimism, err := names.EVMCoinType(10)
	if err != nil {
		panic(err)
	}
	recs, err := c.Records(ctx, "vitalik.eth", ens.RecordsRequest{
		Texts: []string{"url", "com.twitter"},
		Coins: []uint64{names.CoinTypeETH, optimism},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(recs.Texts["url"], common.BytesToAddress(recs.Coins[names.CoinTypeETH]))
}

// Change a record without knowing whether the name has migrated to ENS v2:
// Name builds the call for the resolver that holds the name's records.
func ExampleName_SetText() {
	ctx := context.Background()
	var (
		c       *ens.Client       // from ens.NewClient
		key     *ecdsa.PrivateKey // the name's manager
		chainID = big.NewInt(1)
	)
	signer := ens.NewKeySigner(chainID, key)

	n, err := c.Name(ctx, "example.eth")
	if err != nil {
		panic(err)
	}
	fmt.Println(n.State(), n.Owner(), n.Manager(), n.Expiry())

	call, err := n.SetText("url", "https://example.org")
	if errors.Is(err, ens.ErrUnsupportedInState) {
		return // nobody holds the name, or it is in its grace period
	} else if err != nil {
		panic(err)
	}
	tx, err := c.Send(ctx, signer, call)
	if err != nil {
		panic(err)
	}
	if _, err := ens.WaitMinedOK(ctx, c.Backend(), tx); err != nil {
		panic(err)
	}
}

// Renew a .eth name for a year, paid in the chain's default payment token.
// The plan approves the price first when the payer's allowance is short,
// and goes to the right renewer for the name's state.
func ExampleName_Renew() {
	ctx := context.Background()
	var (
		c      *ens.Client // from ens.NewClient
		signer ens.Signer  // from ens.NewKeySigner
	)

	n, err := c.Name(ctx, "example.eth")
	if err != nil {
		panic(err)
	}
	plan, err := n.Renew(ctx, signer.Address, 365*24*time.Hour, common.Address{})
	var short *registrar.InsufficientBalanceError
	if errors.As(err, &short) {
		fmt.Println("the payer needs", short.Required, "of", short.Token)
		return
	} else if err != nil {
		panic(err)
	}
	for _, step := range plan.Steps {
		fmt.Println(step.Kind, "->", step.Call.To)
	}
	if _, err := c.Execute(ctx, signer, plan); err != nil {
		panic(err)
	}
}

// Register a .eth name on ENS v2: commit, wait, approve the price, register.
func ExampleClient_Registrars() {
	ctx := context.Background()
	var (
		backend ens.Backend // the one given to ens.NewClient
		c       *ens.Client // from ens.NewClient
		signer  ens.Signer  // from ens.NewKeySigner
	)
	reg := c.Registrars().ETHRegistrar()

	secret, err := registrar.NewSecret()
	if err != nil {
		panic(err)
	}
	params := registrar.RegistrationParams{Commitment: registrar.Commitment{
		Label: "example", Owner: signer.Address, Secret: secret, Duration: 365 * 24 * time.Hour,
	}}
	commit, hash, err := reg.Commit(params.Commitment)
	if err != nil {
		panic(err)
	}
	tx, err := c.Send(ctx, signer, commit)
	if err != nil {
		panic(err)
	}
	if _, err := ens.WaitMinedOK(ctx, backend, tx); err != nil {
		panic(err)
	}
	if err := reg.WaitForCommitment(ctx, hash); err != nil {
		panic(err)
	}

	price, err := reg.RegisterPrice(ctx, params.Label, params.Duration, common.Address{})
	if err != nil {
		panic(err)
	}
	approval, err := c.Registrars().PlanApproval(ctx, price.Token, signer.Address, reg.Address(), price.Total())
	if err != nil {
		panic(err)
	}
	if _, err := c.Execute(ctx, signer, approval); err != nil {
		panic(err)
	}

	// The pre-flight returns the typed error the registrar would revert
	// with, before any gas is spent.
	if err := reg.CheckRegister(ctx, signer.Address, params); err != nil {
		panic(err)
	}
	register, err := reg.Register(params)
	if err != nil {
		panic(err)
	}
	if _, err := c.Send(ctx, signer, register); err != nil {
		panic(err)
	}
}
