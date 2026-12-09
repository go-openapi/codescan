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

	m := scanner.NewMangler(false)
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
		{"GetACME", "getACME"},
		{"ACMEChallenge", "acmeChallenge"}, // swag gave aCMEChallenge
	} {
		assert.Equal(t, c.want, m.JSONName(c.in), c.in)
	}
}

func TestNewManglerSplitsOnInnerSymbols(t *testing.T) {
	t.Parallel()

	m := scanner.NewMangler(false)
	assert.Equal(t, "NetHTTPRequest", m.IdentExported("net/http request"))
	assert.Equal(t, "FooBarBaz", m.IdentExported("foo.bar baz"))
}

// A word in upper case keeps its case unless titleCaseCapsRuns is set (go-openapi/codescan#199).
func TestNewManglerCapsRuns(t *testing.T) {
	t.Parallel()

	keep := scanner.NewMangler(false)
	assert.Equal(t, "APIACMEChallengeType", keep.IdentExported("api ACMEChallengeType"))
	assert.Equal(t, "SystemACMEHTTPClient", keep.IdentExported("system ACMEHTTPClient"))
	assert.Equal(t, "getACME", keep.JSONName("GetACME"))

	title := scanner.NewMangler(true)
	assert.Equal(t, "APIAcmeChallengeType", title.IdentExported("api ACMEChallengeType"))
	assert.Equal(t, "SystemAcmehttpClient", title.IdentExported("system ACMEHTTPClient"))
	assert.Equal(t, "getAcme", title.JSONName("GetACME"))
}
