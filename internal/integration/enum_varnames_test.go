// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func enumVarnamesOptions() *codescan.Options {
	return &codescan.Options{
		Packages:   []string{"./enhancements/enum-varnames"},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	}
}

// TestEnumVarnames captures what a swagger:enum type contributes to properties, parameters, headers and items.
func TestEnumVarnames(t *testing.T) {
	doc, err := runScan(enumVarnamesOptions())
	require.NoError(t, err)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_enum_varnames.json")
}

// TestEnumVarnames_SkipExtensions verifies that SkipExtensions drops the enum extensions from every target.
func TestEnumVarnames_SkipExtensions(t *testing.T) {
	opts := enumVarnamesOptions()
	opts.SkipExtensions = true
	doc, err := runScan(opts)
	require.NoError(t, err)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_enum_varnames_skip_extensions.json")
}

// TestEnumVarnames_DuplicateValue verifies that the enum keeps the first of two constants with the same value, with one
// warning for the enum type, at the position of the second constant.
func TestEnumVarnames_DuplicateValue(t *testing.T) {
	opts := enumVarnamesOptions()
	var warnings []codescan.Diagnostic
	opts.OnDiagnostic = func(d codescan.Diagnostic) {
		if d.Code == grammar.CodeDuplicateEnumValue {
			warnings = append(warnings, d)
		}
	}
	doc, err := runScan(opts)
	require.NoError(t, err)

	grade := doc.Definitions["Exam"].Properties["grade"]
	assert.Equal(t, []any{"z-top", "mid", "a-low", "trailing", "both", "alone", "absent"}, grade.Enum)

	require.Len(t, warnings, 1)
	assert.EqualT(t, codescan.SeverityWarning, warnings[0].Severity)
	assert.EqualT(t, "api.go", filepath.Base(warnings[0].Pos.Filename))
	assert.EqualT(t,
		"swagger:enum Grade: GradeBest has the same value as GradeTop (z-top); member dropped",
		warnings[0].Message)
}

// TestEnumVarnames_OnlyOnDefinitions verifies that only the definition of an enum lists the names of its constants.
//
// go-swagger declares one constant per name, so a second list with the same names would generate code that does not
// compile.
func TestEnumVarnames_OnlyOnDefinitions(t *testing.T) {
	doc, err := runScan(enumVarnamesOptions())
	require.NoError(t, err)

	const names = "x-go-enum-varnames"
	assert.Equal(t, []any{"SessionSpring", "SessionAutumn"}, doc.Definitions["Session"].Extensions[names])

	plan := doc.Definitions["SessionPlan"].Properties
	for _, name := range []string{"first", "second"} {
		ref := plan[name].Ref
		assert.EqualT(t, "#/definitions/Session", ref.String())
		assert.NotContains(t, plan[name].Extensions, names)
	}

	grade := doc.Definitions["Exam"].Properties["grade"]
	assert.NotEmpty(t, grade.Enum)
	assert.NotContains(t, grade.Extensions, names)
}
