// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package infer_required

// Payload is the body of createItem: its schema gets inferred required.
//
// swagger:model Payload
type Payload struct {
	// Name is required.
	Name string `json:"name"`

	// Note is optional.
	Note *string `json:"note"`
}

// CreateItemParams holds the parameters of createItem.
//
// swagger:parameters createItem
type CreateItemParams struct {
	// Verbose is a query parameter: the inference leaves it alone.
	//
	// in: query
	Verbose bool `json:"verbose"`

	// Body is the payload.
	//
	// in: body
	Body Payload `json:"body"`
}

// CreateItem creates an item.
//
// swagger:route POST /items items createItem
//
// Responses:
//
//	201: description: created
func CreateItem() {}
