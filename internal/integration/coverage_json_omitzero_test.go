// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
)

// TestCoverage_JSONOmitZero locks the go1.24 `,omitzero` json tag option: encoding/json drops a nil
// pointer under omitzero as it does under omitempty, so SetXNullableForPointers leaves the pointer
// without x-nullable.
func TestCoverage_JSONOmitZero(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:                []string{"./enhancements/json-omitzero/..."},
		WorkDir:                 scantest.FixturesDir(),
		ScanModels:              true,
		SetXNullableForPointers: true,
	})
	require.NoError(t, err)

	item, ok := doc.Definitions["Item"]
	require.TrueT(t, ok)

	assert.Equal(t, true, item.Properties["plain"].Extensions["x-nullable"])
	for _, name := range []string{"omitEmpty", "omitZero", "both", "leaf", "value"} {
		require.MapContainsT(t, item.Properties, name)
		assert.MapNotContainsT(t, item.Properties[name].Extensions, "x-nullable", name)
	}

	scantest.CompareOrDumpJSON(t, doc, "enhancements_json_omitzero.json")
}
