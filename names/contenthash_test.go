// Copyright 2019-201 Weald Technology Trading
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

package names

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func _hexStr(input string) []byte {
	res, err := hex.DecodeString(input)
	if err != nil {
		panic(err)
	}
	return res
}

// Vectors from @ensdomains/content-hash (src/index.test.ts), so go-ens
// encodes and prints exactly what the ENS app and ensjs do.
const (
	chIPFSv0       = "QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4"
	chIPFSv1       = "bafybeibj6lixxzqtsb45ysdjnupvqkufgdvzqbnvmhw2kf7cfkesy7r7d4"
	chIPFS         = "e3010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f"
	chIPNSv1       = "k2k4r8kgnix5x0snul9112xdpqgiwc5xmvi8ja0szfhntep2d7qv8zz3"
	chIPNSPeerB58  = "e5010172122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f"
	chPeerID       = "12D3KooWG4NvqQVczTrWY1H2tvsJmbQf5bbA3xGYXC4FM3wWCfE4"
	chLibp2pKey    = "k51qzi5uqu5dihst24f3rp2ej4co9berxohfkxaenbq1wjty7nrd5e9xp4afx1"
	chIPNSED25519  = "e50101720024080112205cbd1cc86ac20d6640795809c2a185bb2504538a2de8076da5a6971b8acb4715"
	chSwarm        = "d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162"
	chSwarmHash    = "e40101fa011b20d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162"
	chOnion        = "zqktlwi4fecvo6ri"
	chOnionHash    = "bc037a716b746c776934666563766f367269"
	chOnion3       = "p53lf57qovyuvwsc6xnrppyply3vtqm7l6pcobkmyqsiofyeznfu5uqd"
	chOnion3Hash   = "bd037035336c663537716f7679757677736336786e72707079706c79337674716d376c3670636f626b6d797173696f6679657a6e667535757164"
	chSkylink      = "CABAB_1Dt0FJsxqsu_J4TodNCbCGvtFf1Uys_3EgzOlTcg"
	chSkylinkHash  = "90b2c60508004007fd43b74149b31aacbbf2784e874d09b086bed15fd54cacff7120cce95372"
	chArweave      = "ys32Pt8uC7TrVxHdOLByOspfPEq2LO63wREHQIM9SJQ"
	chArweaveHash  = "90b2ca05cacdf63edf2e0bb4eb5711dd38b0723aca5f3c4ab62ceeb7c1110740833d4894"
	chADNL         = "61bd855da6c07e8d1c807e880c2a9a6272011cfc2b34b2e9de32cd37ff6f4ae5"
	chADNLHash     = "90b2da0561bd855da6c07e8d1c807e880c2a9a6272011cfc2b34b2e9de32cd37ff6f4ae5"
	chTON          = "ffeeddccbbaa00998877665544332211ffeeddccbbaa00998877665544332211"
	chTONHash      = "90b2de05ffeeddccbbaa00998877665544332211ffeeddccbbaa00998877665544332211"
	chDNSLinkHash  = "e5010170000f6170702e756e69737761702e6f7267"
	chSkylinkB32   = "100401vt8erk2idj3ambnsjo9q3kq2dggqvd2nul9imfus90pjkl6sg"
	chShortPeerID  = "12uA8M8Ku8mHUumxHcu7uee"
	chBadHexLength = "deadbeef"
)

func TestContenthashEncode(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"ipfs://" + chIPFSv0, chIPFS},
		{"ipfs://" + chIPFSv1, chIPFS},
		{"/ipfs/" + chIPFSv0, chIPFS},
		{"ipns://" + chIPFSv0, chIPNSPeerB58},
		{"ipns://" + chPeerID, chIPNSED25519},
		{"ipns://" + chLibp2pKey, chIPNSED25519},
		{"/ipns/" + chLibp2pKey, chIPNSED25519},
		{"bzz://" + chSwarm, chSwarmHash},
		{"swarm://" + chSwarm, chSwarmHash},
		{"onion://" + chOnion, chOnionHash},
		{"onion3://" + chOnion3, chOnion3Hash},
		{"sia://" + chSkylink, chSkylinkHash},
		{"sia://" + chSkylinkB32, chSkylinkHash},
		{"ar://" + chArweave, chArweaveHash},
		{"arweave://" + chArweave, chArweaveHash},
		{"adnl://" + chADNL, chADNLHash},
		{"tonstorage://" + chTON, chTONHash},
		{"ton-storage://" + chTON, chTONHash},
	} {
		t.Run(tc.in, func(t *testing.T) {
			got, err := StringToContenthash(tc.in)
			require.NoError(t, err)
			require.Equal(t, tc.want, hex.EncodeToString(got))
		})
	}
}

func TestContenthashDecode(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{chIPFS, "ipfs://" + chIPFSv1},
		{chIPNSPeerB58, "ipns://" + chIPNSv1},
		{chIPNSED25519, "ipns://" + chLibp2pKey},
		{chDNSLinkHash, "ipns://app.uniswap.org"},
		{chSwarmHash, "bzz://" + chSwarm},
		{chOnionHash, "onion://" + chOnion},
		{chOnion3Hash, "onion3://" + chOnion3},
		{chSkylinkHash, "sia://" + chSkylink},
		{chArweaveHash, "ar://" + chArweave},
		{chADNLHash, "adnl://" + chADNL},
		{chTONHash, "tonstorage://" + chTON},
		// ipns written by go-ens v3/v4 for a "Qm" peer ID (dag-pb codec).
		{"e5010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f", "ipns://k2jmtxseqz46solsx2rmxavgbzp6ij1t1kiq1or8a00c2g9bx1for0gv"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			got, err := ContenthashToString(_hexStr(tc.in))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			// Every decoded form encodes again (DNSLink is decode-only).
			if tc.in == chDNSLinkHash {
				return
			}
			_, err = StringToContenthash(got)
			require.NoError(t, err)
		})
	}
}

func TestContenthashErrors(t *testing.T) {
	for _, in := range []string{
		"",
		"://" + chIPFSv0,
		"//" + chIPFSv0,
		"/bad/" + chIPFSv0,
		"/ipfs/",
		"ipfs://invalid",
		"ipns://" + chShortPeerID, // inlined DNSLink-style name
		"ipns://app.uniswap.org",
		"bzz://invalid",
		"onion://short",
		"sia://AAAACABAB_1Dt0FJsxqsu_J4TodNCbCGvtFf1Uys_3EgzOlTcg",
		"sia://%CABAB_1Dt0FJsxqsu_J4TodNCbCGvtFf1Uys_3EgzOlTc",
		"adnl://" + chBadHexLength,
		"tonstorage://" + chBadHexLength,
		"unknown://x",
		chIPFSv0,
	} {
		t.Run(in, func(t *testing.T) {
			_, err := StringToContenthash(in)
			require.ErrorIs(t, err, ErrInvalidContenthash)
		})
	}
	for _, in := range []string{"", "ff", "90b2da05dead"} {
		_, err := ContenthashToString(_hexStr(in))
		require.ErrorIs(t, err, ErrInvalidContenthash, in)
	}
}

func TestContenthashDNSLinkMessage(t *testing.T) {
	_, err := StringToContenthash("ipns://app.uniswap.org")
	require.ErrorIs(t, err, ErrInvalidContenthash)
	require.ErrorContains(t, err, "DNSLink")
}

// Onion addresses are case-insensitive and earlier releases stored them as
// given: a record holding upper case decodes to the lower-case address.
func TestContenthashDecode_UppercaseOnion(t *testing.T) {
	for _, addr := range []string{chOnion, chOnion3} {
		scheme := "onion://"
		if len(addr) == 56 {
			scheme = "onion3://"
		}
		stored, err := StringToContenthash(scheme + addr)
		require.NoError(t, err)
		upper := append([]byte{}, stored...)
		copy(upper[len(upper)-len(addr):], strings.ToUpper(addr))
		got, err := ContenthashToString(upper)
		require.NoError(t, err)
		require.Equal(t, scheme+addr, got)
	}
}
