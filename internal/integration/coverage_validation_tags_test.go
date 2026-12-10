// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
)

// TestCoverage_ValidationTags locks Options.ValidationTags: `required` in a `binding:` (gin) or
// `validate:` (go-playground) tag makes a schema property or a parameter required. A `required:`
// comment wins over the tag, the tag wins over InferRequired, and a malformed tag warns.
func TestCoverage_ValidationTags(t *testing.T) {
	scan := func(t *testing.T, opts codescan.Options) (*spec.Swagger, []codescan.Diagnostic) {
		t.Helper()
		var diags []codescan.Diagnostic
		opts.Packages = []string{"./enhancements/validation-tags/..."}
		opts.WorkDir = scantest.FixturesDir()
		opts.ScanModels = true
		opts.OnDiagnostic = func(d codescan.Diagnostic) { diags = append(diags, d) }
		doc, err := runScan(&opts)
		require.NoError(t, err)

		return doc, diags
	}

	requiredParams := func(doc *spec.Swagger, method string) []string {
		item := doc.Paths.Paths["/signups"]
		op := item.Get
		if method == "POST" {
			op = item.Post
		}
		var names []string
		for _, p := range op.Parameters {
			if p.Required {
				names = append(names, p.Name)
			}
		}
		return names
	}

	invalidTags := func(diags []codescan.Diagnostic) int {
		n := 0
		for _, d := range diags {
			if d.Code == "scan.invalid-validation-tag" {
				n++
			}
		}
		return n
	}

	t.Run("off: tags are not read", func(t *testing.T) {
		doc, diags := scan(t, codescan.Options{})
		assert.Empty(t, doc.Definitions["Signup"].Required)
		assert.Empty(t, requiredParams(doc, "GET"))
		assert.Empty(t, requiredParams(doc, "POST"))
		assert.Zero(t, invalidTags(diags))
		scantest.CompareOrDumpJSON(t, doc, "enhancements_validation_tags_off.json")
	})

	t.Run("binding", func(t *testing.T) {
		doc, diags := scan(t, codescan.Options{ValidationTags: []string{"binding"}})
		assert.ElementsMatch(t, []string{"email", "name", "nick"}, doc.Definitions["Signup"].Required)
		assert.ElementsMatch(t, []string{"page", "X-Token"}, requiredParams(doc, "GET"))
		assert.ElementsMatch(t, []string{"body"}, requiredParams(doc, "POST"))
		assert.EqualT(t, 1, invalidTags(diags), "the malformed tag on Bad warns once")
	})

	t.Run("binding and validate", func(t *testing.T) {
		doc, _ := scan(t, codescan.Options{ValidationTags: []string{"binding", "validate"}})
		assert.ElementsMatch(t, []string{"email", "name", "nick", "other"}, doc.Definitions["Signup"].Required)
		scantest.CompareOrDumpJSON(t, doc, "enhancements_validation_tags_on.json")
	})

	t.Run("with InferRequired: the tag adds what inference leaves out", func(t *testing.T) {
		doc, _ := scan(t, codescan.Options{ValidationTags: []string{"binding"}, InferRequired: true})
		// name (pointer) and nick (omitempty) come from the tag; age, tags, color, other, bad and skip
		// come from inference; override stays optional because its comment says so.
		assert.ElementsMatch(t,
			[]string{"email", "name", "nick", "age", "tags", "color", "other", "bad", "skip"},
			doc.Definitions["Signup"].Required)
	})
}
