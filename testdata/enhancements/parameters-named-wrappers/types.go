// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package parameters_named_wrappers declares parameters over types whose fields are written in another file.
package parameters_named_wrappers

// swagger:parameters named
type NamedParams Paging

// swagger:parameters generic
type GenericParams Payload[Order]

// swagger:parameters aliased
type AliasedParams = Payload[Order]

// swagger:parameters embedded
type EmbeddedParams struct {
	Payload[Order]
	NamedPaging
}

// swagger:parameters pair
type PairParams struct {
	// in: body
	Body Pair[Order, int32]
}

// The interface embed adds nothing, and leaves the other parameters alone.
//
// swagger:parameters embedsError
type EmbedsErrorParams struct {
	error

	// The filter.
	//
	// in: query
	Filter string `json:"filter"`
}

// swagger:route POST /named wrappers named
//
// Responses:
//
//	200: description: ok

// swagger:route POST /generic wrappers generic
//
// Responses:
//
//	200: description: ok

// swagger:route POST /aliased wrappers aliased
//
// Responses:
//
//	200: description: ok

// swagger:route POST /embedded wrappers embedded
//
// Responses:
//
//	200: description: ok

// swagger:route POST /pair wrappers pair
//
// Responses:
//
//	200: description: ok

// swagger:route POST /embedsError wrappers embedsError
//
// Responses:
//
//	200: description: ok
