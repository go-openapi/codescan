// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"
	"testing/fstest"

	"github.com/go-openapi/codescan"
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
