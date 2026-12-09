// Copyright 2019-2023 Weald Technology Trading.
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
	"bytes"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ipfs/go-cid"
	"github.com/multiformats/go-multibase"
	"github.com/multiformats/go-multihash"
)

// Contenthash namespaces (EIP-1577 / ENSIP-7 and the multicodec table), as
// used by @ensdomains/content-hash.
const (
	codecIPFS       uint64 = 0xe3
	codecSwarm      uint64 = 0xe4
	codecIPNS       uint64 = 0xe5
	codecOnion      uint64 = 0x01bc
	codecOnion3     uint64 = 0x01bd
	codecSkynet     uint64 = 0xb19910
	codecArweave    uint64 = 0xb29910
	codecADNL       uint64 = 0xb69910
	codecTONStorage uint64 = 0xb79910

	codecSwarmManifest uint64 = 0xfa
)

// ErrInvalidContenthash wraps every contenthash encoding and decoding error.
var ErrInvalidContenthash = errors.New("ens: invalid content hash")

func contenthashErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidContenthash, fmt.Sprintf(format, args...))
}

// StringToContenthash encodes the text form of a contenthash into its
// EIP-1577 binary form. It accepts the URI forms the ENS app and ensjs use
// (ipfs://, ipns://, bzz://, onion://, onion3://, sia://, ar://, adnl://,
// tonstorage://) and the legacy path forms /ipfs/<cid> and /ipns/<name>.
// The aliases swarm://, arweave:// and ton-storage:// are accepted too.
//
// IPFS CIDs are stored as CIDv1. IPNS names must be cryptographic
// libp2p-key identifiers (base36 "k51..." or a base58 peer ID) and are
// stored as CIDv1 with the libp2p-key codec, as ENSIP-7 requires; DNSLink
// names are rejected.
func StringToContenthash(text string) ([]byte, error) {
	if text == "" {
		return nil, contenthashErr("empty")
	}
	var proto, data string
	switch {
	case strings.Contains(text, "://"):
		bits := strings.SplitN(text, "://", 2)
		proto, data = bits[0], bits[1]
	case strings.HasPrefix(text, "/"):
		bits := strings.Split(text, "/")
		if len(bits) != 3 {
			return nil, contenthashErr("%q is neither <protocol>://<value> nor /<protocol>/<value>", text)
		}
		proto, data = bits[1], bits[2]
	default:
		return nil, contenthashErr("%q is neither <protocol>://<value> nor /<protocol>/<value>", text)
	}
	if proto == "" {
		return nil, contenthashErr("protocol missing")
	}
	if data == "" {
		return nil, contenthashErr("value missing")
	}

	switch strings.ToLower(proto) {
	case "ipfs":
		c, err := cid.Decode(data)
		if err != nil {
			return nil, contenthashErr("ipfs: %v", err)
		}
		return withCodec(codecIPFS, toV1(c).Bytes()), nil
	case "ipns":
		mh, err := ipnsMultihash(data)
		if err != nil {
			return nil, err
		}
		if !isCryptographicIPNS(mh) {
			return nil, contenthashErr("ipns: only cryptographic libp2p-key names are allowed; DNSLink names are not")
		}
		return withCodec(codecIPNS, cid.NewCidV1(cid.Libp2pKey, mh).Bytes()), nil
	case "bzz", "swarm":
		digest, err := hex.DecodeString(strings.TrimPrefix(data, "0x"))
		if err != nil {
			return nil, contenthashErr("bzz: %v", err)
		}
		mh, err := multihash.Encode(digest, multihash.KECCAK_256)
		if err != nil {
			return nil, contenthashErr("bzz: %v", err)
		}
		return withCodec(codecSwarm, cid.NewCidV1(codecSwarmManifest, mh).Bytes()), nil
	case "onion":
		// Onion addresses are case-insensitive base32; the lower-case form
		// is stored, which is what decoding accepts.
		addr := []byte(strings.ToLower(data))
		if !isOnionAddress(addr, 16) {
			return nil, contenthashErr("onion: address must be 16 base32 characters")
		}
		return withCodec(codecOnion, addr), nil
	case "onion3":
		addr := []byte(strings.ToLower(data))
		if !isOnionAddress(addr, 56) {
			return nil, contenthashErr("onion3: address must be 56 base32 characters")
		}
		return withCodec(codecOnion3, addr), nil
	case "sia":
		var decoded []byte
		var err error
		switch len(data) {
		case 46:
			decoded, err = base64.RawURLEncoding.DecodeString(data)
		case 55:
			decoded, err = base32.HexEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(data))
		default:
			return nil, contenthashErr("skylinks should be either 46 or 55 characters, depending on whether it is base64 or base32 encoded")
		}
		if err != nil {
			return nil, contenthashErr("skylink not correctly encoded")
		}
		return withCodec(codecSkynet, decoded), nil
	case "ar", "arweave":
		decoded, err := base64.RawURLEncoding.DecodeString(data)
		if err != nil {
			return nil, contenthashErr("ar: %v", err)
		}
		return withCodec(codecArweave, decoded), nil
	case "adnl":
		decoded, err := hex32(data)
		if err != nil {
			return nil, contenthashErr("adnl: %v", err)
		}
		return withCodec(codecADNL, decoded), nil
	case "tonstorage", "ton-storage":
		decoded, err := hex32(data)
		if err != nil {
			return nil, contenthashErr("tonstorage: %v", err)
		}
		return withCodec(codecTONStorage, decoded), nil
	default:
		return nil, contenthashErr("unknown protocol %q", proto)
	}
}

// ContenthashToString decodes an EIP-1577 binary contenthash into the text
// form the ENS app and ensjs display: ipfs://<CIDv1 base32>,
// ipns://<CIDv1 base36>, bzz://<hex>, onion://, onion3://, sia://<base64url>,
// ar://<base64url>, adnl://<hex> or tonstorage://<hex>. A legacy
// non-cryptographic IPNS record (an inlined DNSLink name) decodes to
// ipns://<name>, as in ensjs; StringToContenthash refuses to encode that
// form, so it does not round-trip.
func ContenthashToString(b []byte) (string, error) {
	code, n := binary.Uvarint(b)
	if n <= 0 {
		return "", contenthashErr("bad namespace varint")
	}
	data := b[n:]
	switch code {
	case codecIPFS:
		c, err := cid.Cast(data)
		if err != nil {
			return "", contenthashErr("ipfs: %v", err)
		}
		c = toV1(c)
		var base multibase.Encoding = multibase.Base32
		if c.Type() == cid.Libp2pKey {
			base = multibase.Base36
		}
		s, err := c.StringOfBase(base)
		if err != nil {
			return "", contenthashErr("ipfs: %v", err)
		}
		return "ipfs://" + s, nil
	case codecIPNS:
		c, err := cid.Cast(data)
		if err != nil {
			return "", contenthashErr("ipns: %v", err)
		}
		c = toV1(c)
		if !isCryptographicIPNS(c.Hash()) {
			dec, err := multihash.Decode(c.Hash())
			if err != nil || !utf8.Valid(dec.Digest) {
				return "", contenthashErr("ipns: undecodable non-cryptographic name")
			}
			return "ipns://" + string(dec.Digest), nil
		}
		s, err := c.StringOfBase(multibase.Base36)
		if err != nil {
			return "", contenthashErr("ipns: %v", err)
		}
		return "ipns://" + s, nil
	case codecSwarm:
		c, err := cid.Cast(data)
		if err != nil {
			return "", contenthashErr("bzz: %v", err)
		}
		dec, err := multihash.Decode(c.Hash())
		if err != nil {
			return "", contenthashErr("bzz: %v", err)
		}
		return "bzz://" + hex.EncodeToString(dec.Digest), nil
	case codecOnion:
		// Onion addresses are case-insensitive and earlier releases stored
		// them as given, so a record may hold upper case.
		addr := bytes.ToLower(data)
		if !isOnionAddress(addr, 16) {
			return "", contenthashErr("onion: address must be 16 base32 characters")
		}
		return "onion://" + string(addr), nil
	case codecOnion3:
		addr := bytes.ToLower(data)
		if !isOnionAddress(addr, 56) {
			return "", contenthashErr("onion3: address must be 56 base32 characters")
		}
		return "onion3://" + string(addr), nil
	case codecSkynet:
		return "sia://" + base64.RawURLEncoding.EncodeToString(data), nil
	case codecArweave:
		return "ar://" + base64.RawURLEncoding.EncodeToString(data), nil
	case codecADNL:
		if len(data) != 32 {
			return "", contenthashErr("adnl: address must be 32 bytes, got %d", len(data))
		}
		return "adnl://" + hex.EncodeToString(data), nil
	case codecTONStorage:
		if len(data) != 32 {
			return "", contenthashErr("tonstorage: bag id must be 32 bytes, got %d", len(data))
		}
		return "tonstorage://" + hex.EncodeToString(data), nil
	default:
		return "", contenthashErr("unknown namespace 0x%x", code)
	}
}

func withCodec(code uint64, data []byte) []byte {
	out := binary.AppendUvarint(nil, code)
	return append(out, data...)
}

// toV1 converts a CIDv0 to the equivalent CIDv1 (dag-pb).
func toV1(c cid.Cid) cid.Cid {
	if c.Version() == 0 {
		return cid.NewCidV1(cid.DagProtobuf, c.Hash())
	}
	return c
}

// ipnsMultihash parses an IPNS name given as a CID (base36 "k51...", or any
// multibase) or as a legacy base58 peer ID ("Qm...", "12D3...").
func ipnsMultihash(data string) (multihash.Multihash, error) {
	if c, err := cid.Decode(data); err == nil {
		return c.Hash(), nil
	}
	if strings.Contains(data, ".") {
		return nil, contenthashErr("ipns: %q looks like a DNSLink name; only cryptographic libp2p-key names are allowed", data)
	}
	_, raw, err := multibase.Decode("z" + data)
	if err != nil {
		return nil, contenthashErr("ipns: %q is not a CID or peer ID", data)
	}
	mh, err := multihash.Cast(raw)
	if err != nil {
		return nil, contenthashErr("ipns: %q is not a CID or peer ID", data)
	}
	return mh, nil
}

// isCryptographicIPNS mirrors @ensdomains/content-hash: an identity
// multihash shorter than an inlined ED25519 key is an inlined string (a
// DNSLink name), not a key.
func isCryptographicIPNS(mh multihash.Multihash) bool {
	dec, err := multihash.Decode(mh)
	if err != nil {
		return false
	}
	return dec.Code != multihash.IDENTITY || len(dec.Digest) >= 36
}

func hex32(s string) ([]byte, error) {
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil {
		return nil, err
	}
	if len(b) != 32 {
		return nil, fmt.Errorf("must be 32 bytes, got %d", len(b))
	}
	return b, nil
}

// isOnionAddress reports whether data is an onion address of n lower-case
// base32 characters. The bytes come from a resolver and end up in a URI, so
// anything else, control bytes included, is refused.
func isOnionAddress(data []byte, n int) bool {
	if len(data) != n {
		return false
	}
	for _, c := range data {
		if (c < 'a' || c > 'z') && (c < '2' || c > '7') {
			return false
		}
	}
	return true
}
