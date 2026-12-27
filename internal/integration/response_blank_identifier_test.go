// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"
	"testing/fstest"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestResponseBlankIdentifier(t *testing.T) {
	const models = `package demo

// swagger:model
type Item struct { Code int }

// swagger:model
type Order struct { ID string }
`
	const first = `
// swagger:response First
type _ Item
`
	const second = `
// swagger:response Second
type _ Order
`

	for _, tt := range []struct{ name, responses string }{
		{"Item before Order", first + second},
		{"Order before Item", second + first},
	} {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := codescan.Run(&codescan.Options{
				Packages:   []string{"."},
				WorkDir:    ".",
				ScanModels: true,
				FS: fstest.MapFS{
					"go.mod":  &fstest.MapFile{Data: []byte("module example.com/demo\n\ngo 1.25.0\n")},
					"demo.go": &fstest.MapFile{Data: []byte(models + tt.responses)},
				},
			})
			require.NoError(t, err)
			require.NotNil(t, doc)

			require.NotNil(t, doc.Responses["First"].Schema)
			require.NotNil(t, doc.Responses["Second"].Schema)
			assertIsRef(t, doc.Responses["First"].Schema, "#/definitions/Item")
			assertIsRef(t, doc.Responses["Second"].Schema, "#/definitions/Order")
		})
	}
}

// TestBlankIdentifier captures the whole document for a package that declares its responses and
// parameters on types named _, in several shapes and across two files.
func TestBlankIdentifier(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/blank-identifier/..."},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_blank_identifier.json")
}

// TestBlankIdentifierUnnamed checks that models and responses on types named _ are not merged under the name "_".
func TestBlankIdentifierUnnamed(t *testing.T) {
	const source = `package demo

// swagger:model
type _ struct { A int }

// swagger:model
type _ struct { B int }

// swagger:response
type _ struct { C int }

// swagger:response *
type _ struct { D int }
`
	var diags []codescan.Diagnostic
	doc, err := codescan.Run(&codescan.Options{
		Packages:     []string{"."},
		WorkDir:      ".",
		ScanModels:   true,
		OnDiagnostic: func(d codescan.Diagnostic) { diags = append(diags, d) },
		FS:           demoFS(source),
	})
	require.NoError(t, err)

	assert.Empty(t, doc.Definitions)
	assert.Empty(t, doc.Responses)
	require.Len(t, diags, 4)
	for _, d := range diags {
		assert.Contains(t, d.Message, "needs an explicit name")
	}
}

// TestFunctionScopedResponse declares responses inside functions, under names that other declarations also use.
func TestFunctionScopedResponse(t *testing.T) {
	const source = `package demo

// swagger:model
type Item struct { Code int }

// swagger:model
type Order struct { ID string }

// A package-level type.
type resp struct { Count int }

func first() {
	// swagger:response First
	type resp Item
}

func second() {
	// swagger:response Second
	type resp Order
}
`
	doc, err := codescan.Run(&codescan.Options{
		Packages:   []string{"."},
		WorkDir:    ".",
		ScanModels: true,
		FS:         demoFS(source),
	})
	require.NoError(t, err)

	require.NotNil(t, doc.Responses["First"].Schema)
	require.NotNil(t, doc.Responses["Second"].Schema)
	assertIsRef(t, doc.Responses["First"].Schema, "#/definitions/Item")
	assertIsRef(t, doc.Responses["Second"].Schema, "#/definitions/Order")
}

func demoFS(source string) fstest.MapFS {
	return fstest.MapFS{
		"go.mod":  &fstest.MapFile{Data: []byte("module example.com/demo\n\ngo 1.25.0\n")},
		"demo.go": &fstest.MapFile{Data: []byte(source)},
	}
}
