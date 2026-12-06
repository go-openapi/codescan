// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package scanner_test

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"

	"github.com/go-openapi/codescan/internal/scanner"
)

// The scan's mangler gives the JSON names github.com/go-openapi/swag/mangling's ToJSONName gave, except where noted.
func TestJSONName(t *testing.T) {
	t.Parallel()

	m := scanner.NewMangler()
	for _, c := range []struct{ in, want string }{
		{"ID", "id"},
		{"CreatedAt", "createdAt"},
		{"ExternalID", "externalId"},
		{"HTTPServer", "httpServer"},
		{"GetURLs", "getUrls"},
		{"XMLHTTPRequest", "xmlHttpRequest"},
		{"A1B2", "a1B2"},
		{"Résumé", "résumé"}, // no ASCII folding
		{"IsOK", "isOk"},     // swag gave isOK
	} {
		assert.Equal(t, c.want, m.JSONName(c.in), c.in)
	}
}

func TestNewManglerSplitsOnInnerSymbols(t *testing.T) {
	t.Parallel()

	m := scanner.NewMangler()
	assert.Equal(t, "NetHTTPRequest", m.IdentExported("net/http request"))
	assert.Equal(t, "FooBarBaz", m.IdentExported("foo.bar baz"))
}
