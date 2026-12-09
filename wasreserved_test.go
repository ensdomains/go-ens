// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/stretchr/testify/require"
)

func TestMigrationStateString(t *testing.T) {
	require.Equal(t, "v1-reserved", ens.MigrationStateV1Reserved.String())
	require.Equal(t, "migrated-from-v1", ens.MigrationStateMigratedFromV1.String())
	require.Equal(t, "unknown", ens.MigrationStateUnknown.String())
}
