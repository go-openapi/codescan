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

// TestCoverage_InferRequired locks the InferRequired option (go-swagger#3275). With it on, a struct
// field's property is required unless the field is a pointer, its json tag has omitempty or
// omitzero, or its comment sets x-nullable, x-isnullable, readOnly, default or required.
func TestCoverage_InferRequired(t *testing.T) {
	scan := func(t *testing.T, opts codescan.Options) map[string][]string {
		t.Helper()
		opts.Packages = []string{"./enhancements/infer-required/..."}
		opts.WorkDir = scantest.FixturesDir()
		opts.ScanModels = true
		doc, err := runScan(&opts)
		require.NoError(t, err)

		required := make(map[string][]string, len(doc.Definitions))
		for name, def := range doc.Definitions {
			required[name] = def.Required
		}
		return required
	}

	t.Run("off: only explicit required", func(t *testing.T) {
		got := scan(t, codescan.Options{})
		assert.ElementsMatch(t, []string{"explicitRequired"}, got["Item"])
		assert.ElementsMatch(t, []string{"maybe"}, got["Embedding"])
		assert.Empty(t, got["Payload"])

		doc, err := runScan(&codescan.Options{
			Packages: []string{"./enhancements/infer-required/..."}, WorkDir: scantest.FixturesDir(), ScanModels: true,
		})
		require.NoError(t, err)
		scantest.CompareOrDumpJSON(t, doc, "enhancements_infer_required_off.json")
	})

	itemRequired := []string{
		"scalar", "struct", "slice", "map", "any", "NoTag", "notNullable", "explicitRequired", "inline",
	}

	t.Run("on: required from field shape", func(t *testing.T) {
		got := scan(t, codescan.Options{InferRequired: true})
		assert.ElementsMatch(t, itemRequired, got["Item"])
		// id: promoted, plain; maybe: inherited from the required embed (go-swagger#2701), which wins
		// over its omitempty; other: json-named embed; holder: pointer embed, optional.
		assert.ElementsMatch(t, []string{"id", "maybe", "other", "own"}, got["Embedding"])
		assert.ElementsMatch(t, []string{"name"}, got["Payload"])
		assert.ElementsMatch(t, []string{"note"}, got["Leaf"])
		assert.Empty(t, got["Shape"], "interface methods are not inferred")

		doc, err := runScan(&codescan.Options{
			Packages: []string{"./enhancements/infer-required/..."}, WorkDir: scantest.FixturesDir(), ScanModels: true,
			InferRequired: true,
		})
		require.NoError(t, err)

		inline := doc.Definitions["Item"].Properties["inline"]
		assert.ElementsMatch(t, []string{"a"}, inline.Required, "an inline struct gets its own required list")

		params := doc.Paths.Paths["/items"].Post.Parameters
		require.Len(t, params, 2)
		for _, p := range params {
			assert.FalseT(t, p.Required, "parameter %q: the inference leaves parameters alone", p.Name)
		}

		scantest.CompareOrDumpJSON(t, doc, "enhancements_infer_required_on.json")
	})

	t.Run("on with SkipExtensions: x-nullable in the comment still counts", func(t *testing.T) {
		got := scan(t, codescan.Options{InferRequired: true, SkipExtensions: true})
		assert.ElementsMatch(t, itemRequired, got["Item"])
	})

	t.Run("on with DefaultAllOfForEmbeds: required lands in the owning member", func(t *testing.T) {
		doc, err := runScan(&codescan.Options{
			Packages: []string{"./enhancements/infer-required/..."}, WorkDir: scantest.FixturesDir(), ScanModels: true,
			InferRequired: true, DefaultAllOfForEmbeds: true,
		})
		require.NoError(t, err)
		scantest.CompareOrDumpJSON(t, doc, "enhancements_infer_required_allof.json")
	})
}
