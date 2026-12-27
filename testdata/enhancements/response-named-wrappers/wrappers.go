// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package response_named_wrappers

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

// Direct takes the type parameter as its body.
type Direct[T any] struct {
	// in: body
	Body T
}

// Outer is a generic declared over another generic.
type Outer[T any] Direct[T]

// AliasDirect is a generic alias.
type AliasDirect[T any] = Direct[T]

// HeaderOnly has an annotated header and no body.
type HeaderOnly[H any] struct {
	// The marker value.
	//
	// in: header
	Marker H `json:"X-Marker"`
}

// Plain is not generic.
type Plain struct {
	// in: body
	Body Order

	// The request identifier.
	RequestID string `json:"X-Request-Id"`
}

// Chained is declared over Plain.
type Chained Plain

// EmbedsPlain has its annotated fields one level down.
type EmbedsPlain struct {
	Plain
}

// Headers has no annotated field.
type Headers struct {
	// The remaining quota.
	Quota int `json:"X-Quota"`
}

// NamedHeaders is declared over Headers.
type NamedHeaders Headers

// HiddenBody has an annotated field that is ignored.
type HiddenBody struct {
	// swagger:ignore
	//
	// in: body
	Body Order

	Value int `json:"value"`
}
