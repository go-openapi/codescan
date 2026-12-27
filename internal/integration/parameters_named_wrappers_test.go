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

// TestParametersNamedWrappers captures parameters declared over a named, generic, aliased or embedded wrapper.
func TestParametersNamedWrappers(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/parameters-named-wrappers/..."},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_parameters_named_wrappers.json")
}

// TestNamedWrapperSameLine declares two fields with the same name on the same line of two files.
//
// The comment must come from the file that declares the wrapper, not from the file of the annotated declaration.
func TestNamedWrapperSameLine(t *testing.T) {
	const wrapper = `package demo

type Wrapper struct {
	// The right one.
	//
	// in: query
	Filter string
}
`
	const decl = `package demo

type Other struct {
	// The wrong one.
	//
	// in: header
	Filter string
}

// swagger:parameters list
type Params Wrapper

// swagger:route GET /list demo list
// Responses:
//   200: description: ok
`
	doc, err := codescan.Run(&codescan.Options{
		Packages: []string{"."},
		WorkDir:  ".",
		FS: fstest.MapFS{
			"go.mod":     &fstest.MapFile{Data: []byte("module example.com/demo\n\ngo 1.25.0\n")},
			"wrapper.go": &fstest.MapFile{Data: []byte(wrapper)},
			"decl.go":    &fstest.MapFile{Data: []byte(decl)},
		},
	})
	require.NoError(t, err)

	params := doc.Paths.Paths["/list"].Get.Parameters
	require.Len(t, params, 1)
	assert.Equal(t, "The right one.", params[0].Description)
	assert.Equal(t, "query", params[0].In)
}
