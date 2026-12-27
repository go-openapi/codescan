// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/require"
)

// TestGenericSchemas captures models that embed or compose generic types, and structs declared in another file.
func TestGenericSchemas(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/generic-schemas/..."},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_generic_schemas.json")
}
