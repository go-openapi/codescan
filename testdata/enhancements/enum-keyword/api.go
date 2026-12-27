// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package enum_keyword has swagger:enum types with an enum: keyword in their comment.
//
// The keyword wins over the constants, wherever it is in the comment.
package enum_keyword

// Color is a definition, with the keyword after swagger:enum.
//
// swagger:model
// swagger:enum
// enum: red,green
type Color string

const (
	// ColorRed is a value of the keyword too.
	ColorRed Color = "red"

	// ColorBlue is not a value of the keyword.
	ColorBlue Color = "blue"
)

// Shade is a definition, with the keyword before swagger:enum.
//
// swagger:model
// enum: dark
// maxLength: 5
//
// swagger:enum
type Shade string

const (
	// ShadeLight is not a value of the keyword.
	ShadeLight Shade = "light"
)

// Size is inlined.
//
// swagger:enum
// enum: 1, 2
type Size int8

const (
	// SizeHuge is not a value of the keyword.
	SizeHuge Size = 100
)

// Rank has a value that is not an integer.
//
// enum: 1, two, 3
//
// swagger:enum
type Rank int

const (
	// RankTop is not a value of the keyword.
	RankTop Rank = 10
)

// Step has no value that is an integer, so its constants are used.
//
// swagger:enum
// enum: one
type Step int

const (
	// StepFirst is the first step.
	StepFirst Step = 1
)

// Open has no constants.
//
// swagger:enum
// enum: ["a, b", "c"]
type Open string

// Named has names and comments from the author.
//
// swagger:model
// Extensions:
//
//	x-go-enum-varnames: [First, Second]
//	x-go-enum-desc: [The first., The second.]
//
// swagger:enum
type Named string

const (
	// NamedOne is one.
	NamedOne Named = "one"

	// NamedTwo is two.
	NamedTwo Named = "two"
)

// Item uses all the enum types.
//
// swagger:model
type Item struct {
	// The color.
	Color Color `json:"color"`

	// The shade.
	Shade Shade `json:"shade"`

	// The size.
	Size Size `json:"size"`

	// The sizes.
	Sizes []Size `json:"sizes"`

	// The size, from the keyword of the field.
	//
	// enum: 7
	OwnSize Size `json:"ownSize"`

	// The rank.
	Rank Rank `json:"rank"`

	// The step.
	Step Step `json:"step"`

	// The open value.
	Open Open `json:"open"`

	// The named value.
	Named Named `json:"named"`
}

// swagger:route GET /items items listItems
//
// Responses:
//   200: itemsResponse

// ItemParams inlines the enum types.
//
// swagger:parameters listItems
type ItemParams struct {
	// The color.
	//
	// in: query
	Color Color `json:"color"`

	// The sizes.
	//
	// in: query
	Sizes []Size `json:"sizes"`
}

// ItemsResponse has an enum header.
//
// swagger:response itemsResponse
type ItemsResponse struct {
	// The size.
	Size Size `json:"X-Size"`
}
