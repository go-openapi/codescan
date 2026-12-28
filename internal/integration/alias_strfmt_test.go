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

// TestAliasStrfmt verifies that an alias with swagger:model has the format, the enum and the type that are annotated
// on its right-hand side, in its definition and in parameters and headers.
func TestAliasStrfmt(t *testing.T) {
	for name, set := range map[string]func(*codescan.Options){
		"default":             func(*codescan.Options) {},
		"transparent_aliases": func(o *codescan.Options) { o.TransparentAliases = true },
		"ref_aliases":         func(o *codescan.Options) { o.RefAliases = true },
	} {
		t.Run(name, func(t *testing.T) {
			var codes []grammar.Code
			opts := &codescan.Options{
				Packages:   []string{"./enhancements/alias-strfmt"},
				WorkDir:    scantest.FixturesDir(),
				ScanModels: true,
				OnDiagnostic: func(d codescan.Diagnostic) {
					if d.Severity != codescan.SeverityHint {
						codes = append(codes, d.Code)
					}
				},
			}
			set(opts)
			doc, err := runScan(opts)
			require.NoError(t, err)

			params := doc.Paths.Paths["/list"].Get.Parameters
			formats := make(map[string]string, len(params))
			for _, param := range params {
				formats[param.Name] = param.Type + "/" + param.Format
			}
			assert.EqualT(t, "string/code", formats["code"])
			assert.EqualT(t, "string/hexid", formats["id"])
			assert.EqualT(t, "string/key", formats["key"])
			assert.EqualT(t, "integer/int64", formats["count"])
			assert.EqualT(t, "string/formatted", formats["formattedChain"])
			assert.EqualT(t, "string/own", formats["ownFormat"])

			if !opts.RefAliases {
				for definition, format := range map[string]string{
					"CodeAlias":      "code",
					"PointAlias":     "point",
					"KeyAlias":       "key",
					"ZipAlias":       "zip",
					"Chain":          "code",
					"FormattedChain": "formatted",
					"ModelChain":     "code",
				} {
					assert.EqualT(t, format, doc.Definitions[definition].Format, definition)
				}
				assert.Len(t, doc.Definitions["ColorAlias"].Enum, 2)
			}

			// A query parameter cannot have the shapes of ShapeParams, nor Owner.
			assert.Contains(t, codes, grammar.CodeUnsupportedInSimpleSchema)
			assert.Contains(t, codes, grammar.CodeUnderspecifiedInSimpleSchema)
			for _, param := range doc.Paths.Paths["/shapes"].Get.Parameters {
				if param.Items != nil {
					assert.EqualT(t, "string", param.Items.Type, param.Name)
				}
			}

			scantest.CompareOrDumpJSON(t, doc, "enhancements_alias_strfmt_"+name+".json")
		})
	}
}
