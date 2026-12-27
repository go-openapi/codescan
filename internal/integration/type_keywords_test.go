// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestTypeKeywords verifies that a keyword in the comment of a type applies, whatever annotation it follows.
func TestTypeKeywords(t *testing.T) {
	var codes []grammar.Code
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/type-keywords"},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
		OnDiagnostic: func(d codescan.Diagnostic) {
			if d.Severity != codescan.SeverityHint {
				codes = append(codes, d.Code)
			}
		},
	})
	require.NoError(t, err)

	maxLength := func(name string) int64 {
		t.Helper()
		def := doc.Definitions[name]
		require.NotNil(t, def.MaxLength, name)

		return *def.MaxLength
	}
	assert.EqualT(t, int64(10), maxLength("Day"))
	assert.EqualT(t, int64(8), maxLength("Hour"))
	assert.EqualT(t, int64(3), maxLength("Code"))
	assert.EqualT(t, int64(20), maxLength("Name"))
	assert.EqualT(t, int64(6), maxLength("Twice")) // the last one wins
	assert.Equal(t, []any{"cm", "mm"}, doc.Definitions["Unit"].Enum)

	// maxItems: on a string, and maxLength: ten.
	assert.ElementsMatch(t, []grammar.Code{grammar.CodeShapeMismatch, grammar.CodeInvalidInteger}, codes)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_type_keywords.json")
}
