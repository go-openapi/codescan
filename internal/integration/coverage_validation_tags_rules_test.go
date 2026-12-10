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

// TestCoverage_ValidationTagsRules locks the Swagger validations Options.ValidationTags maps from
// validator rules: sizes by Go kind, oneof, unique, formats, dive, on schema properties, parameters
// and response headers. An annotation wins over a tag; a tag wins over an inferred format; a rule
// that cannot be placed raises a Hint, a bad parameter a Warning.
func TestCoverage_ValidationTagsRules(t *testing.T) {
	var diags []codescan.Diagnostic
	doc, err := runScan(&codescan.Options{
		Packages:       []string{"./enhancements/validation-tags-rules/..."},
		WorkDir:        scantest.FixturesDir(),
		ScanModels:     true,
		ValidationTags: []string{"binding", "validate"},
		OnDiagnostic:   func(d codescan.Diagnostic) { diags = append(diags, d) },
	})
	require.NoError(t, err)

	props := doc.Definitions["Product"].Properties

	// Sizes follow the Go kind.
	assert.Equal(t, new(int64(2)), props["name"].MinLength)
	assert.Equal(t, new(int64(40)), props["name"].MaxLength)
	assert.Equal(t, new(int64(4)), props["sku"].MinLength, "gt=3 on a length is minLength 4")
	assert.Equal(t, new(int64(11)), props["sku"].MaxLength, "lt=12 on a length is maxLength 11")
	assert.True(t, props["price"].ExclusiveMinimum, "gt=0 on a number is an exclusive minimum")
	assert.Equal(t, new(int64(8)), props["attributes"].MaxProperties)
	assert.Equal(t, new(int64(64)), props["attributes"].AdditionalProperties.Schema.MaxLength, "map values after dive")
	assert.Equal(t, new(int64(10)), props["labels"].Items.Schema.MaxLength, "list elements after dive")
	assert.True(t, props["labels"].UniqueItems)
	assert.Equal(t, []any{"red", "green", "light blue"}, props["color"].Enum)
	assert.Equal(t, []any{36, 38, 40}, props["size"].Enum)

	// Formats, and who wins.
	assert.EqualT(t, "uri", props["site"].Format)
	assert.EqualT(t, "date", props["released"].Format)
	assert.EqualT(t, "isbn", props["code"].Format, "the declaration's swagger:strfmt wins")
	assert.EqualT(t, "ssn", props["barcode"].Format, "the field's swagger:strfmt wins")

	// Annotations win over tags; a later key over an earlier one.
	assert.Equal(t, new(int64(5)), props["title"].MinLength, "the comment wins")
	assert.Equal(t, new(int64(80)), props["title"].MaxLength, "the tag fills what the comment leaves")
	assert.Equal(t, new(int64(8)), props["note"].MaxLength, "validate is listed after binding")

	// Not placed.
	assert.Nil(t, props["digest"].MinLength, "a [16]byte emitted as a string keeps no length rule")
	assert.Nil(t, props["bad"].MinLength, "min=abc is skipped")
	assert.Equal(t, new(int64(3)), props["bad"].MaxLength, "the rest of the tag applies")

	// Parameters and response headers.
	params := map[string]spec.Parameter{}
	for _, p := range doc.Paths.Paths["/products"].Get.Parameters {
		params[p.Name] = p
	}
	assert.Equal(t, new(500.0), params["page"].Maximum)
	assert.Equal(t, []any{"name", "price"}, params["sort"].Enum)
	assert.Equal(t, new(int64(20)), params["ids"].MaxItems)
	assert.EqualT(t, "uuid", params["ids"].Items.Format)
	assert.EqualT(t, "uuid4", params["X-Trace"].Format)

	headers := doc.Responses["searchResponse"].Headers
	assert.Equal(t, new(0.0), headers["X-Total"].Minimum)
	assert.Equal(t, new(1.0), headers["X-Pages"].Items.Minimum)

	byCode := map[string][]string{}
	for _, d := range diags {
		byCode[string(d.Code)] = append(byCode[string(d.Code)], d.Message)
	}
	assert.Len(t, byCode["scan.unapplied-validation-tag"], 2, "digest (kind mismatch) and tags ($ref)")
	assert.Len(t, byCode["scan.invalid-validation-tag"], 1, "min=abc on bad")
	for code, msgs := range byCode {
		for _, m := range msgs {
			t.Logf("%s: %s", code, m)
		}
	}

	scantest.CompareOrDumpJSON(t, doc, "enhancements_validation_tags_rules.json")
}
