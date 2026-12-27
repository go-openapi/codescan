// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package type_keywords has type declarations with several annotations and keywords after each of them.
//
// A keyword applies to the type, whatever annotation it follows.
package type_keywords

// Day has its keywords after swagger:strfmt.
//
// swagger:model
// swagger:strfmt date
// maxLength: 10
// example: 2020-01-01
type Day string

// Hour has its keywords after swagger:model.
//
// swagger:strfmt time
// swagger:model
// maxLength: 8
// example: 12:00:00
type Hour string

// Code has keywords after each annotation.
//
// minLength: 2
// swagger:model
// pattern: ^[A-Z]+$
// swagger:type string
// maxLength: 3
// Extensions:
//   x-origin: iso
type Code struct {
	value string
}

// Level is an enum with a maximum, after swagger:enum.
//
// swagger:model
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

// Unit has an enum: keyword after swagger:type.
//
// swagger:model
// swagger:type string
// enum: cm, mm
type Unit int

// Name has a keyword after swagger:title.
//
// swagger:model
// swagger:title The name
// maxLength: 20
type Name string

// Twice repeats a keyword: the last one wins.
//
// swagger:model
// maxLength: 5
// swagger:strfmt hostname
// maxLength: 6
type Twice string

// Old is deprecated by a keyword after swagger:strfmt.
//
// swagger:model
// swagger:strfmt date
// deprecated: true
type Old string

// Misfit has a keyword that does not fit its type.
//
// swagger:model
// swagger:strfmt date
// maxItems: 3
type Misfit string

// Broken has a keyword with a bad value.
//
// swagger:model
// swagger:strfmt date
// maxLength: ten
type Broken string

// Struct has a keyword after swagger:additionalProperties.
//
// swagger:model
// swagger:additionalProperties false
// maxProperties: 4
type Struct struct {
	ID int `json:"id"`
}

// Tags is a response with keywords after a second annotation.
//
// swagger:response tags
// swagger:type []string
// maxItems: 5
// example: ["a", "b"]
type Tags []string

// swagger:route GET /tags getTags
//
// Responses:
//
//	200: tags
func GetTags() {}
