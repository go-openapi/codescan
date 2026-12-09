// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func runCapsRuns(t *testing.T, titleCase bool) *spec.Swagger {
	t.Helper()
	doc, err := runScan(&codescan.Options{
		Packages:          []string{"./enhancements/caps-runs/..."},
		WorkDir:           scantest.FixturesDir(),
		ScanModels:        true,
		TitleCaseCapsRuns: titleCase,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	return doc
}

// TestCoverage_CapsRuns_Default pins the names swag/mangling produced: a word in upper case that is not a known
// initialism keeps its case in a collision-prefixed definition name and in an interface method's JSON name
// (go-openapi/codescan#199).
func TestCoverage_CapsRuns_Default(t *testing.T) {
	doc := runCapsRuns(t, false)

	for _, name := range []string{"APIACMEChallengeType", "SystemACMEChallengeType", "APIACMEHTTPClient", "SystemACMEHTTPClient"} {
		assert.Contains(t, doc.Definitions, name)
	}

	require.Contains(t, doc.Definitions, "Account")
	props := doc.Definitions["Account"].Properties
	assert.Contains(t, props, "getACME")
	assert.Contains(t, props, "acmeChallenge")
	assert.Contains(t, props, "getHttpStatus")

	scantest.CompareOrDumpJSON(t, doc, "enhancements_caps_runs.json")
}

// TestCoverage_CapsRuns_TitleCase exercises Options.TitleCaseCapsRuns: the same words are title-cased.
func TestCoverage_CapsRuns_TitleCase(t *testing.T) {
	doc := runCapsRuns(t, true)

	for _, name := range []string{"APIAcmeChallengeType", "SystemAcmeChallengeType", "APIAcmehttpClient", "SystemAcmehttpClient"} {
		assert.Contains(t, doc.Definitions, name)
	}

	require.Contains(t, doc.Definitions, "Account")
	props := doc.Definitions["Account"].Properties
	assert.Contains(t, props, "getAcme")
	assert.Contains(t, props, "acmeChallenge")
	assert.Contains(t, props, "getHttpStatus")

	scantest.CompareOrDumpJSON(t, doc, "enhancements_caps_runs_title_case.json")
}
