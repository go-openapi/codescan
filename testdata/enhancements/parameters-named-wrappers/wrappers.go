// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package parameters_named_wrappers

// Order is the payload.
//
// swagger:model
type Order struct {
	ID string `json:"id"`
}

// Pair is a generic payload.
type Pair[A, B any] struct {
	Left  A `json:"left"`
	Right B `json:"right"`
}

// Paging is not generic.
type Paging struct {
	// The page number.
	//
	// in: query
	// minimum: 1
	Page int `json:"page"`
}

// Payload is generic.
type Payload[T any] struct {
	// The payload.
	//
	// in: body
	// required: true
	Body T

	// Validate only.
	//
	// in: query
	DryRun bool `json:"dryRun"`
}

// NamedPaging is declared over Paging.
type NamedPaging Paging
