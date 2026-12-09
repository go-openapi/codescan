// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package system declares the same types as its sibling package, so their definition names collide.
package system

// ACMEChallengeType is a challenge type.
//
// swagger:model
type ACMEChallengeType string

// ACMEHTTPClient puts an unknown word in upper case next to a known initialism.
//
// swagger:model
type ACMEHTTPClient struct {
	// Challenge is the challenge type.
	Challenge ACMEChallengeType `json:"challenge"`
}
