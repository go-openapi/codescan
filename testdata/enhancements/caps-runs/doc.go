// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package caps_runs exercises Options.TitleCaseCapsRuns, the casing of a word written in upper case that is not a known
// initialism ("ACME").
//
// Packages api and system declare the same types, so the definition names collide and codescan prefixes them with the
// package name. By default "ACME" keeps its case (APIACMEChallengeType); with TitleCaseCapsRuns it is title-cased
// (APIAcmeChallengeType). Account covers the JSON names of interface methods.
//
// See go-openapi/codescan#199.
package caps_runs

// Account is a model whose interface methods hold words in upper case.
//
// swagger:model Account
type Account interface {
	// GetACME gives "getACME" by default, "getAcme" with TitleCaseCapsRuns.
	GetACME() string

	// ACMEChallenge gives "acmeChallenge" either way: a leading word is lower-cased whole.
	ACMEChallenge() string

	// GetHTTPStatus gives "getHttpStatus" either way: a known initialism is cased as a word.
	GetHTTPStatus() string
}
