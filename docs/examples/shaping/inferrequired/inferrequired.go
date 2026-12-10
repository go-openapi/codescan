// SPDX-License-Identifier: Apache-2.0

// Package inferrequired holds the annotated declarations used by the
// "Inferring required fields" how-to. inferrequired_test.go scans it twice —
// with InferRequired off and on — and writes the before/after golden fragments
// the guide renders.
package inferrequired

// snippet:model

// Order is a purchase order.
//
// swagger:model
type Order struct {
	// ID identifies the order.
	ID int64 `json:"id"`

	// Lines lists what was ordered.
	Lines []string `json:"lines"`

	// Coupon is optional: a pointer.
	Coupon *string `json:"coupon"`

	// Note is optional: omitempty.
	Note string `json:"note,omitempty"`

	// Status is optional: it has a default.
	//
	// default: pending
	Status string `json:"status"`

	// Total is optional: the server computes it.
	//
	// read only: true
	Total float64 `json:"total"`

	// Tags is optional: it may be null.
	//
	// Extensions:
	// ---
	// x-nullable: true
	Tags []string `json:"tags"`

	// Version is optional: the comment wins.
	//
	// required: false
	Version int `json:"version"`
}

// endsnippet:model
