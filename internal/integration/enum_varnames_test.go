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
