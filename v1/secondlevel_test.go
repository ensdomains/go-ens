// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v1

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCheckSecondLevel pins the guard that stops a v1 Name binding the
// label of a deeper name to its parent's registrar token.
func TestCheckSecondLevel(t *testing.T) {
	require.NoError(t, checkSecondLevel("example.eth", "eth"))
	require.NoError(t, checkSecondLevel("example.xyz", ""))
	for _, bad := range []string{"foo.bar.eth", "eth", ".eth", "example.", "example.xyz"} {
		require.ErrorIs(t, checkSecondLevel(bad, "eth"), ErrNotSecondLevel, bad)
	}
}
