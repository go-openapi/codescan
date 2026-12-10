// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package json_omitzero exercises the go1.24 `,omitzero` json tag option: like `,omitempty`, it lets
// encoding/json drop a nil pointer, so the pointer is not marked x-nullable.
package json_omitzero

// Leaf is embedded by name in Item.
type Leaf struct {
	Note string `json:"note"`
}

// Item mixes pointers with every json omission option.
//
// swagger:model Item
type Item struct {
	// Plain is always written, as null when nil.
	Plain *int `json:"plain"`

	// OmitEmpty is dropped when nil.
	OmitEmpty *int `json:"omitEmpty,omitempty"`

	// OmitZero is dropped when nil.
	OmitZero *int `json:"omitZero,omitzero"`

	// Both is dropped when nil.
	Both *int `json:"both,omitempty,omitzero"`

	// Named is a json-named embed, dropped when nil.
	*Leaf `json:"leaf,omitzero"`

	// Value is not a pointer: never nullable.
	Value int `json:"value,omitzero"`
}
