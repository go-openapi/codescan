// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestEnumKeyword verifies that an enum: keyword in the comment of a swagger:enum type wins over its constants, in
// definitions, properties, items, parameters and headers.
func TestEnumKeyword(t *testing.T) {
	var warnings []string
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/enum-keyword"},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
		OnDiagnostic: func(d codescan.Diagnostic) {
			if d.Severity == codescan.SeverityWarning {
				warnings = append(warnings, d.Message)
			}
		},
	})
	require.NoError(t, err)

	color := doc.Definitions["Color"]
	assert.Equal(t, []any{"red", "green"}, color.Enum)
	assert.NotContains(t, color.Extensions, "x-go-enum-varnames")
	assert.NotContains(t, color.Extensions, "x-go-enum-desc")

	item := doc.Definitions["Item"].Properties
	assert.Equal(t, []any{1, 2}, item["size"].Enum)
	assert.Equal(t, []any{7}, item["ownSize"].Enum)
	assert.Equal(t, []any{1, 3}, item["rank"].Enum)
	assert.Equal(t, []any{int64(1)}, item["step"].Enum) // from the constant

	// "two" and "one" are not integers.
	assert.Len(t, warnings, 2)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_enum_keyword.json")
}
