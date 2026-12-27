// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package blank_identifier

// swagger:route GET /items/{code} items getItem
//
// Get an item.
//
// Responses:
//
//	200: item
//	404: missing

// swagger:route POST /orders orders createOrder
//
// Create an order.
//
// Responses:
//
//	201: orderWithHeader

// Missing is the body of a not-found response.
//
// swagger:model
type Missing struct {
	Reason string `json:"reason"`
}

// Declared in another file than the other blank types.
//
// swagger:response missing
type _ Missing
