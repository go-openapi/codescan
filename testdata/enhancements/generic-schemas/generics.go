// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generic_schemas

// Order is a type argument.
//
// swagger:model
type Order struct {
	ID string `json:"id"`
}

// Pair is generic.
type Pair[A, B any] struct {
	Left  A `json:"left"`
	Right B `json:"right"`
}

// Getter is a generic interface.
type Getter[T any] interface {
	Got() T
}

// Base is embedded through Derived.
type Base struct {
	// The base value.
	//
	// required: true
	Value string `json:"value"`
}

// Inner is embedded by Middle.
type Inner struct {
	Depth int `json:"depth"`
}

// Middle embeds Inner.
type Middle struct {
	Inner

	Width int `json:"width"`
}

// Annotated is a generic model.
//
// swagger:model
type Annotated[T any] struct {
	Item T `json:"item"`
}
