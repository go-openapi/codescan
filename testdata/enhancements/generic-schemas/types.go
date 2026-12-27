// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package generic_schemas builds models from generic types, and from types whose fields are written in another file.
package generic_schemas

// GetterAllOf composes an instantiated interface.
//
// swagger:model
type GetterAllOf interface {
	// swagger:allOf
	Getter[Order]

	Own() string
}

// GetterEmbed embeds an instantiated interface.
//
// swagger:model
type GetterEmbed interface {
	Getter[Order]

	Own() string
}

// ErrorEmbed embeds an interface that has no schema.
//
// swagger:model
type ErrorEmbed interface {
	error

	Own() string
}

// PairEmbed embeds an instantiated struct.
//
// swagger:model
type PairEmbed struct {
	Pair[Order, int32]
}

// PairAllOf composes an instantiated struct.
//
// swagger:model
type PairAllOf struct {
	// swagger:allOf
	Pair[Order, int32]

	Own string `json:"own"`
}

// AnnotatedAllOf composes an instantiated struct whose generic declaration is a model.
//
// swagger:model
type AnnotatedAllOf struct {
	// swagger:allOf
	Annotated[Order]

	Own string `json:"own"`
}

// Derived is declared over Base.
type Derived Base

// DerivedEmbed embeds Derived.
//
// swagger:model
type DerivedEmbed struct {
	Derived
}

// NamedMiddle is declared over Middle, which has an embed of its own.
type NamedMiddle Middle

// MiddleEmbed promotes the fields of Middle and of Inner.
//
// swagger:model
type MiddleEmbed struct {
	NamedMiddle
}
