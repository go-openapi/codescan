// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package inlined_type_keywords has types with keywords in their comment, that the spec inlines.
//
// The keywords of the type apply where it is inlined. The keywords of the field win over them.
package inlined_type_keywords

// Code is a string with a format.
//
// swagger:strfmt code
// minLength: 2
// maxLength: 10
// example: abc
// Extensions:
//   x-origin: iso
type Code string

// Port is an integer, by swagger:type.
//
// swagger:type integer
// minimum: 1
// maximum: 65535
// default: 8080
type Port string

// Unit has its values in a keyword.
//
// swagger:type string
// enum: cm, mm
type Unit int

// Level is an enum with a maximum.
//
// swagger:enum
// maximum: 2
// default: 1
type Level int

const (
	// LevelLow is the first value.
	LevelLow Level = 1

	// LevelHigh is the second value.
	LevelHigh Level = 2
)

// Size is an enum with a keyword that has a bad value, before swagger:enum.
//
// enum: one
//
// swagger:enum
type Size int

// SizeOne is the only value.
const SizeOne Size = 1

// Emails is a list with a format on its items.
//
// swagger:strfmt email
// maxItems: 5
type Emails []string

// Limit has no annotation.
//
// maximum: 100
type Limit int

// Misfit has a keyword that does not fit its type.
//
// swagger:strfmt code
// maxItems: 3
type Misfit string

// Pair is generic: its instances are inlined.
//
// maxProperties: 2
type Pair[T any] struct {
	Left  T `json:"left"`
	Right T `json:"right"`
}

// Alias is an alias with a format.
//
// swagger:strfmt code
// maxLength: 7
type Alias = string

// Text is a struct that marshals to text.
//
// swagger:strfmt text
// maxLength: 9
type Text struct{ value string }

// MarshalText implements encoding.TextMarshaler.
func (t Text) MarshalText() ([]byte, error) { return []byte(t.value), nil }

// Derived is a definition written over an inlined type: its own keyword wins.
//
// swagger:model
// maxLength: 3
type Derived Code

// Item uses the types in its properties.
//
// swagger:model
type Item struct {
	Code Code `json:"code"`

	// OwnLength has its own maximum length.
	//
	// maxLength: 4
	OwnLength Code `json:"ownLength"`

	// OwnFormat replaces the format of the type, so the keywords of the type are left out.
	//
	// swagger:strfmt date
	OwnFormat Port `json:"ownFormat"`

	// OwnType replaces the type.
	//
	// swagger:type boolean
	OwnType Port `json:"ownType"`

	Quoted  Level           `json:"quoted,string"`
	Port    Port            `json:"port"`
	Unit    Unit            `json:"unit"`
	Level   Level           `json:"level"`
	Size    Size            `json:"size"`
	Emails  Emails          `json:"emails"`
	Limit   Limit           `json:"limit"`
	Misfit  Misfit          `json:"misfit"`
	Pair    Pair[int]       `json:"pair"`
	Alias   Alias           `json:"alias"`
	Pointer *Code           `json:"pointer"`
	Text    Text            `json:"text"`
	Codes   []Code          `json:"codes"`
	ByName  map[string]Code `json:"byName"`

	// Limited has a keyword for its items.
	//
	// items.maxLength: 3
	Limited []Code `json:"limited"`
}

// Params uses the types in parameters.
//
// swagger:parameters getItem
type Params struct {
	// in: query
	Code Code `json:"code"`

	// in: query
	// maxLength: 4
	OwnLength Code `json:"ownLength"`

	// in: query
	// swagger:strfmt date
	OwnFormat Port `json:"ownFormat"`

	// in: query
	Port Port `json:"port"`

	// in: query
	Unit Unit `json:"unit"`

	// in: query
	Level Level `json:"level"`

	// in: query
	Limit Limit `json:"limit"`

	// in: query
	Alias Alias `json:"alias"`

	// in: query
	Codes []Code `json:"codes"`

	// in: query
	Emails Emails `json:"emails"`

	// in: body
	Body []Code `json:"body"`
}

// Response uses the types in headers.
//
// swagger:response item
type Response struct {
	Code Code `json:"X-Code"`

	// maxLength: 4
	OwnLength Code `json:"X-Own-Length"`

	// swagger:strfmt date
	OwnFormat Port `json:"X-Own-Format"`

	Level Level  `json:"X-Level"`
	Limit Limit  `json:"X-Limit"`
	Codes []Code `json:"X-Codes"`

	// in: body
	Body Code
}

// swagger:route GET /item getItem
//
// Responses:
//
//	200: item
func GetItem() {}
