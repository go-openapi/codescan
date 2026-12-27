// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/require"
)

// TestResponseNamedWrappers captures responses declared over a named, generic, aliased or embedded wrapper.
func TestResponseNamedWrappers(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/response-named-wrappers/..."},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_response_named_wrappers.json")
}
