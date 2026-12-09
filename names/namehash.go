// Copyright 2017 - 2023 Weald Technology Trading.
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
	"fmt"
	"strings"

	"github.com/adraffy/go-ens-normalize/ensip15"
	"golang.org/x/crypto/sha3"
)

// Normalize normalizes a name according to ENSIP-15. Empty labels, disallowed
// codepoints, mixed-script confusables, and other ENSIP-15 violations return
// an error. The implementation delegates to github.com/adraffy/go-ens-normalize,
// the canonical Go port (Unicode 17.0.0, passes the full ENSIP-15 validation
// suite).
func Normalize(input string) (string, error) {
	output, err := ensip15.Shared().Normalize(input)
	if err != nil {
		return "", fmt.Errorf("ens: normalise %q: %w", input, err)
	}
	return output, nil
}

// LabelHash returns the keccak256 hash of one normalised label. A label
// holds no dot: use NameHash for a name.
func LabelHash(label string) ([32]byte, error) {
	normal, err := NormalizeLabel(label)
	if err != nil {
		return [32]byte{}, err
	}
	return keccak(([]byte)(normal)), nil
}

// NormalizeLabel normalises one label and refuses a name: "vitalik", not
// "vitalik.eth". The contracts hash whatever label they are given, so a
// name passed as a label would silently address a different one.
func NormalizeLabel(label string) (string, error) {
	normal, err := Normalize(label)
	if err != nil {
		return "", err
	}
	if strings.Contains(normal, ".") {
		return "", fmt.Errorf("%w: %q", ErrNotLabel, label)
	}
	return normal, nil
}

// NameHash returns the ENS namehash of a name, which identifies it in the
// v1 registry and in resolvers. The empty name hashes to zero. A single
// trailing dot is ignored, as in DNSEncode.
func NameHash(name string) ([32]byte, error) {
	var node [32]byte
	name = strings.TrimSuffix(name, ".")
	if name == "" {
		return node, nil
	}
	normal, err := Normalize(name)
	if err != nil {
		return [32]byte{}, err
	}
	labels := strings.Split(normal, ".")
	for i := len(labels) - 1; i >= 0; i-- {
		label := keccak([]byte(labels[i]))
		node = keccak(node[:], label[:])
	}
	return node, nil
}

func keccak(data ...[]byte) [32]byte {
	var out [32]byte
	h := sha3.NewLegacyKeccak256()
	for _, d := range data {
		h.Write(d)
	}
	h.Sum(out[:0])
	return out
}
