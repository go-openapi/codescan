// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package inlined_type_keywords

// Old is deprecated: the mark, the title and the description stay on the type.
//
// swagger:strfmt code
// deprecated: true
// maxLength: 8
type Old string

// Plain marshals to text, without a format.
//
// maxLength: 12
type Plain struct{ value string }

// MarshalText implements encoding.TextMarshaler.
func (p Plain) MarshalText() ([]byte, error) { return []byte(p.value), nil }

// Zip is a definition, inlined in parameters and headers only.
//
// swagger:model
// swagger:strfmt zip
// maxLength: 5
type Zip string

// Label is an alias with a definition.
//
// swagger:model
// maxLength: 14
type Label = Code

// Bare is an alias without an annotation.
//
// maxLength: 15
type Bare = string

// Grid is a list of lists.
//
// swagger:type [][]integer
// maxItems: 6
type Grid string

// Hidden has a keyword for full schemas only.
//
// swagger:strfmt code
// readOnly: true
// maxLength: 11
type Hidden string

// Base is an allOf member with a format.
//
// swagger:strfmt base
// maxLength: 13
type Base struct{ value string }

// Composed has an inlined allOf member.
//
// swagger:model
type Composed struct {
	// swagger:allOf
	Base

	ID int `json:"id"`
}

// Lookup has the types as interface methods.
//
// swagger:model
type Lookup interface {
	// Code is the code.
	Code() Code

	// Short has its own maximum length.
	//
	// maxLength: 4
	Short() Code
}

// More uses the types in its properties.
//
// swagger:model
type More struct {
	Old    Old      `json:"old"`
	Plain  Plain    `json:"plain"`
	Zip    Zip      `json:"zip"`
	Label  Label    `json:"label"`
	Bare   Bare     `json:"bare"`
	Grid   Grid     `json:"grid"`
	Hidden Hidden   `json:"hidden"`
	Nested [][]Code `json:"nested"`
	Tagged Code     `binding:"max=6" json:"tagged"`

	// Both has a tag and a keyword: the keyword wins.
	//
	// maxLength: 3
	Both Code `binding:"max=6" json:"both"`

	// Inner is anonymous.
	Inner struct {
		Code Code `json:"code"`
	} `json:"inner"`

	Embedded
}

// Embedded promotes its field.
type Embedded struct {
	Promoted Code `json:"promoted"`
}

// MoreParams uses the types in parameters.
//
// swagger:parameters getMore
type MoreParams struct {
	// in: path
	Zip Zip `json:"zip"`

	// in: query
	Label Label `json:"label"`

	// in: query
	Bare Bare `json:"bare"`

	// in: query
	Old Old `json:"old"`

	// in: query
	Plain Plain `json:"plain"`

	// in: query
	Hidden Hidden `json:"hidden"`

	// in: query
	Nested [][]Code `json:"nested"`

	// in: query
	Tagged Code `binding:"max=6" json:"tagged"`

	// in: header
	Pointer *Code `json:"X-Pointer"`

	// in: body
	Body map[string]Code `json:"body"`
}

// MoreResponse uses the types in headers.
//
// swagger:response more
type MoreResponse struct {
	Zip    Zip      `json:"X-Zip"`
	Label  Label    `json:"X-Label"`
	Old    Old      `json:"X-Old"`
	Nested [][]Code `json:"X-Nested"`

	// in: body
	Body struct {
		Code Code `json:"code"`
	}
}

// swagger:route GET /more/{zip} getMore
//
// Responses:
//
//	200: more
func GetMore() {}
