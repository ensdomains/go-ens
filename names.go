// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import "github.com/ensdomains/go-ens/v5/names"

// The functions, constants and errors below forward to package names, which
// holds the chain-independent parts of ENS. They stay here so existing
// callers compile; new code should import names directly.

// Coin types; see package names.
const (
	CoinTypeETH     = names.CoinTypeETH
	CoinTypeDefault = names.CoinTypeDefault
)

// Errors defined in package names.
var (
	ErrLabelTooLong       = names.ErrLabelTooLong
	ErrEmptyLabel         = names.ErrEmptyLabel
	ErrInvalidContenthash = names.ErrInvalidContenthash
)

// LabelTooLongError is names.LabelTooLongError.
type LabelTooLongError = names.LabelTooLongError

// Normalize is names.Normalize.
func Normalize(input string) (string, error) { return names.Normalize(input) }

// LabelHash is names.LabelHash.
func LabelHash(label string) ([32]byte, error) { return names.LabelHash(label) }

// NameHash is names.NameHash.
func NameHash(name string) ([32]byte, error) { return names.NameHash(name) }

// DNSEncode is names.DNSEncode.
func DNSEncode(name string) ([]byte, error) { return names.DNSEncode(name) }

// DNSDecode is names.DNSDecode.
func DNSDecode(dnsName []byte) (string, error) { return names.DNSDecode(dnsName) }

// EVMCoinType is names.EVMCoinType.
func EVMCoinType(chainID uint64) uint64 { return names.EVMCoinType(chainID) }

// IsEVMCoinType is names.IsEVMCoinType.
func IsEVMCoinType(coinType uint64) bool { return names.IsEVMCoinType(coinType) }

// ChainIDFromCoinType is names.ChainIDFromCoinType.
func ChainIDFromCoinType(coinType uint64) (uint64, bool) { return names.ChainIDFromCoinType(coinType) }

// ReverseName is names.ReverseName.
func ReverseName(address []byte, coinType uint64) string { return names.ReverseName(address, coinType) }

// StringToContenthash is names.StringToContenthash.
func StringToContenthash(text string) ([]byte, error) { return names.StringToContenthash(text) }

// ContenthashToString is names.ContenthashToString.
func ContenthashToString(b []byte) (string, error) { return names.ContenthashToString(b) }
