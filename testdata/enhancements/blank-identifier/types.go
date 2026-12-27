// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package blank_identifier declares several swagger types named _ in one package.
package blank_identifier

// swagger:model
type Item struct {
	Code int `json:"code"`
}

// swagger:model
type Order struct {
	ID string `json:"id"`
}

// Wrapper is a generic response wrapper.
type Wrapper[T any] struct {
	// in: body
	Body T
}

// An item.
//
// swagger:response item
type _ Item

// An order.
//
// swagger:response order
type _ Order

// A list of items.
//
// swagger:response items
type _ []Item

// An order with a header.
//
// swagger:response orderWithHeader
type _ struct {
	// in: body
	Body Order

	// The request identifier.
	RequestID string `json:"X-Request-Id"`
}

// A wrapped item.
//
// swagger:response wrappedItem
type _ Wrapper[Item]

// An aliased order.
//
// swagger:response aliasedOrder
type _ = Order

// swagger:parameters getItem
type _ struct {
	// The item code.
	//
	// in: path
	// required: true
	Code int64 `json:"code"`
}

// swagger:parameters createOrder
type _ struct {
	// The order to create.
	//
	// in: body
	// required: true
	Body Order
}
