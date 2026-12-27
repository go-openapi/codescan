// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package resolvers

import (
	"testing"

	"github.com/go-openapi/codescan/internal/ifaces"
	oaispec "github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
)

func testEnumDocs() ifaces.EnumDocs {
	return ifaces.EnumDocs{
		Values:   []any{int64(1), int64(2), int64(3)},
		Names:    []string{"A", "B", "C"},
		Comments: []string{"A is first.\n\nOn two lines.", "", "The last one."},
	}
}

func TestAddEnumNamesAndComments(t *testing.T) {
	t.Run("a constant without a comment has an empty entry", func(t *testing.T) {
		var ve oaispec.VendorExtensible
		AddEnumNames(&ve, testEnumDocs(), false)
		AddEnumComments(&ve, testEnumDocs(), false)
		assert.Equal(t, oaispec.Extensions{
			ExtEnumVarNames: []any{"A", "B", "C"},
			ExtEnumDesc:     []any{"A is first.\n\nOn two lines.", "", "The last one."},
		}, ve.Extensions)
	})

	t.Run("without any comment, x-go-enum-desc is left out", func(t *testing.T) {
		docs := testEnumDocs()
		docs.Comments = []string{"", "", ""}
		var ve oaispec.VendorExtensible
		AddEnumComments(&ve, docs, false)
		assert.Empty(t, ve.Extensions)
	})

	t.Run("skip adds nothing", func(t *testing.T) {
		var ve oaispec.VendorExtensible
		AddEnumNames(&ve, testEnumDocs(), true)
		AddEnumComments(&ve, testEnumDocs(), true)
		assert.Empty(t, ve.Extensions)
	})
}

func TestAppendEnumDocs(t *testing.T) {
	docs := testEnumDocs()
	const lines = "1 A is first. On two lines.\n2 B\n3 C The last one."

	assert.EqualT(t, "Prose.\n"+lines, AppendEnumDocs("Prose.", docs.Values, docs))
	assert.EqualT(t, lines, AppendEnumDocs("", docs.Values, docs))

	t.Run("replaced values are not described", func(t *testing.T) {
		assert.EqualT(t, "Prose.", AppendEnumDocs("Prose.", []any{int64(1), int64(2)}, docs))
	})

	t.Run("a type that is not an enum has no lines", func(t *testing.T) {
		assert.EqualT(t, "Prose.", AppendEnumDocs("Prose.", nil, ifaces.EnumDocs{}))
	})
}
