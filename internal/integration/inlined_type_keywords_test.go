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

// TestInlinedTypeKeywords verifies that the keywords of a type apply where the type is inlined.
func TestInlinedTypeKeywords(t *testing.T) {
	var codes []grammar.Code
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/inlined-type-keywords"},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
		OnDiagnostic: func(d codescan.Diagnostic) {
			if d.Severity != codescan.SeverityHint {
				codes = append(codes, d.Code)
			}
		},
	})
	require.NoError(t, err)

	item := doc.Definitions["Item"].Properties
	maxLength := func(name string, value *int64, expected int64) {
		t.Helper()
		require.NotNil(t, value, name)
		assert.EqualT(t, expected, *value, name)
	}
	maxLength("code", item["code"].MaxLength, 10)
	maxLength("ownLength", item["ownLength"].MaxLength, 4) // the field wins
	maxLength("codes", item["codes"].Items.Schema.MaxLength, 10)
	maxLength("limited", item["limited"].Items.Schema.MaxLength, 3) // the field wins
	maxLength("text", item["text"].MaxLength, 9)
	maxLength("Derived", doc.Definitions["Derived"].MaxLength, 3) // the outer type wins

	// The field replaces the type, and so its keywords.
	assert.Nil(t, item["ownFormat"].Maximum)
	assert.Nil(t, item["ownFormat"].Default)
	assert.Nil(t, item["ownType"].Maximum)

	header := doc.Responses["item"].Headers["X-Limit"]
	require.NotNil(t, header.Maximum)
	assert.InDelta(t, 100, *header.Maximum, 0)

	assert.ElementsMatch(t, []grammar.Code{
		grammar.CodeShapeMismatch,             // enum: one, on Size
		grammar.CodeShapeMismatch,             // maxItems: on Misfit
		grammar.CodeUnsupportedInSimpleSchema, // Label is a definition, used in a parameter
		grammar.CodeUnsupportedInSimpleSchema, // and in a header
	}, codes)

	scantest.CompareOrDumpJSON(t, doc, "enhancements_inlined_type_keywords.json")
}

// TestInlinedTypeKeywordsOptions captures the options that change how a type or its keywords are inlined.
func TestInlinedTypeKeywordsOptions(t *testing.T) {
	for name, set := range map[string]func(*codescan.Options){
		"transparent_aliases": func(o *codescan.Options) { o.TransparentAliases = true },
		"ref_aliases":         func(o *codescan.Options) { o.RefAliases = true },
		"validation_tags":     func(o *codescan.Options) { o.ValidationTags = []string{"binding"} },
		"skip_extensions":     func(o *codescan.Options) { o.SkipExtensions = true },
	} {
		t.Run(name, func(t *testing.T) {
			opts := &codescan.Options{
				Packages:   []string{"./enhancements/inlined-type-keywords"},
				WorkDir:    scantest.FixturesDir(),
				ScanModels: true,
			}
			set(opts)
			doc, err := runScan(opts)
			require.NoError(t, err)

			scantest.CompareOrDumpJSON(t, doc, "enhancements_inlined_type_keywords_"+name+".json")
		})
	}
}
