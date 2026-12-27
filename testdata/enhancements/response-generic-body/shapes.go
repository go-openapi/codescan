// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package response_generic_body

import "github.com/go-openapi/codescan/testdata/enhancements/response-generic-body/shared"

// Direct uses the type parameter itself as the body.
type Direct[T any] struct {
	// in: body
	Body T
}

// Tagged takes one type argument for the body and one for a header.
type Tagged[T any, H any] struct {
	// in: body
	Body T `json:"body"`

	// The tag value.
	//
	// in: header
	Tag H `json:"X-Tag"`
}

// DirectModel is an order.
//
// swagger:response directModel
type DirectModel Direct[Order]

// DirectPointer is an order, by reference.
//
// swagger:response directPointer
type DirectPointer Direct[*Order]

// DirectSlice is a list of orders.
//
// swagger:response directSlice
type DirectSlice Direct[[]Order]

// DirectMap is a set of orders by key.
//
// swagger:response directMap
type DirectMap Direct[map[string]Order]

// DirectString is a plain string.
//
// swagger:response directString
type DirectString Direct[string]

// TaggedInt sends an integer header.
//
// swagger:response taggedInt
type TaggedInt Tagged[Order, int64]

// TaggedStrings sends an array header.
//
// swagger:response taggedStrings
type TaggedStrings Tagged[Order, []string]

// OrderPage instantiates a wrapper declared in another package.
//
// swagger:response orderPage
type OrderPage shared.Page[Order]
