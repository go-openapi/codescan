// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package infer_required exercises the InferRequired option (go-swagger#3275): with it on, a struct
// field's property is required unless the field is a pointer, its json tag has omitempty or
// omitzero, or its comment sets x-nullable, x-isnullable, readOnly, default or required.
package infer_required

// Leaf is referenced by several fields.
//
// swagger:model Leaf
type Leaf struct {
	Note string `json:"note"`
}

// Item has one field per row of the rule.
//
// swagger:model Item
type Item struct {
	// Scalar is required.
	Scalar int `json:"scalar"`

	// Struct is required: omitempty never omits a struct anyway.
	Struct Leaf `json:"struct"`

	// Slice is required: a nil slice is written as null, but the key is there.
	Slice []string `json:"slice"`

	// Map is required.
	Map map[string]int `json:"map"`

	// Any is required.
	Any any `json:"any"`

	// NoTag is required, under its Go name.
	NoTag int

	// Pointer is optional.
	Pointer *int `json:"pointer"`

	// OmitEmpty is optional.
	OmitEmpty int `json:"omitEmpty,omitempty"`

	// OmitZero is optional.
	OmitZero Leaf `json:"omitZero,omitzero"`

	// Nullable is optional.
	//
	// Extensions:
	// ---
	// x-nullable: true
	Nullable []string `json:"nullable"`

	// IsNullable is optional.
	//
	// Extensions:
	// ---
	// x-isnullable: true
	IsNullable []string `json:"isNullable"`

	// NotNullable is required: x-nullable is false.
	//
	// Extensions:
	// ---
	// x-nullable: false
	NotNullable []string `json:"notNullable"`

	// ReadOnly is optional.
	//
	// read only: true
	ReadOnly int `json:"readOnly"`

	// RefReadOnly is optional: readOnly moves into an allOf wrapper around the $ref.
	//
	// read only: true
	RefReadOnly Leaf `json:"refReadOnly"`

	// Default is optional.
	//
	// default: 3
	Default int `json:"default"`

	// ExplicitOptional is optional: the comment wins.
	//
	// required: false
	ExplicitOptional int `json:"explicitOptional"`

	// ExplicitRequired is required: the comment wins over the pointer.
	//
	// required: true
	ExplicitRequired *int `json:"explicitRequired"`

	// Inline is required, and so is its field A.
	Inline struct {
		A string  `json:"a"`
		B *string `json:"b"`
	} `json:"inline"`

	// Ignored is not a property.
	Ignored int `json:"-"`
}

// Base is embedded without a name: its fields are promoted and keep their own tags.
type Base struct {
	// ID is required.
	ID int64 `json:"id"`

	// Label is optional.
	Label string `json:"label,omitempty"`
}

// Extra is embedded with required: true, which makes every promoted field required.
type Extra struct {
	// Maybe would be optional, but the embed is required.
	Maybe string `json:"maybe,omitempty"`
}

// Other is embedded under a json name.
type Other struct {
	Value string `json:"value"`
}

// Holder is embedded as a pointer under a json name.
type Holder struct {
	Value string `json:"value"`
}

// Embedding mixes the embed shapes.
//
// swagger:model Embedding
type Embedding struct {
	Base

	// required: true
	Extra

	// Other is required: a json-named embed is one property.
	Other `json:"other"`

	// Holder is optional: a pointer.
	*Holder `json:"holder"`

	// Own is required.
	Own string `json:"own"`
}

// Shape is an interface model: its methods get no inferred required.
//
// swagger:model Shape
type Shape interface {
	Name() string
	Sides() int
}
