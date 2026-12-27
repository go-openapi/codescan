// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package response_named_wrappers declares responses over types whose fields are written in another file.
package response_named_wrappers

// The body is an order, through a non-generic wrapper.
//
// swagger:response plain
type PlainResponse Plain

// The body is an order, two declarations away.
//
// swagger:response chained
type ChainedResponse Chained

// The body is an order, from a field promoted by the wrapper.
//
// swagger:response embedsPlain
type EmbedsPlainResponse EmbedsPlain

// The body is an order, through a generic declared over a generic.
//
// swagger:response outer
type OuterResponse Outer[Order]

// The body is an order, through an alias of an instantiation.
//
// swagger:response aliased
type AliasedResponse = Direct[Order]

// The body is an order, through a generic alias.
//
// swagger:response genericAlias
type GenericAliasResponse AliasDirect[Order]

// The body is an order, from an embedded instantiation.
//
// swagger:response embedded
type EmbeddedResponse struct {
	Direct[Order]
}

// The body is an instantiated generic.
//
// swagger:response pair
type PairResponse Direct[Pair[Order, int32]]

// There is a header and no body.
//
// swagger:response headerOnly
type HeaderOnlyResponse HeaderOnly[int64]

// The embedded struct adds a header, and leaves the body alone.
//
// swagger:response embedsNamedHeaders
type EmbedsNamedHeadersResponse struct {
	// in: body
	Body Order

	NamedHeaders
}

// The interface embed adds nothing, and leaves the body alone.
//
// swagger:response embedsError
type EmbedsErrorResponse struct {
	error

	// in: body
	Body Order
}

// A response with an unannotated header.
//
// swagger:response quota
type QuotaResponse struct {
	// The remaining quota.
	Quota int `json:"X-Quota"`
}

// A response declared over another response keeps its header.
//
// swagger:response ofResponse
type OfResponse QuotaResponse

// The model is the body.
//
// swagger:response model
type ModelResponse Order

// The wrapper is the body, since its annotated field is ignored.
//
// swagger:response hiddenBody
type HiddenBodyResponse HiddenBody

// A generic declaration has no type for its body.
//
// swagger:response genericDeclaration
type GenericResponse[T any] struct {
	// in: body
	Body T

	// The request identifier.
	RequestID string `json:"X-Request-Id"`
}
