// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package alias_strfmt

// Code is a string with a format.
//
// swagger:strfmt code
// maxLength: 10
type Code string

// Point is a struct with a format.
//
// swagger:strfmt point
type Point struct{ X, Y int }

// Emails is a list: the format is on the items.
//
// swagger:strfmt email
type Emails []string

// ID is an array: the format is on the whole value.
//
// swagger:strfmt hexid
type ID [16]byte

// Token marshals to text, with a format.
//
// swagger:strfmt token
type Token struct{ value string }

// MarshalText implements encoding.TextMarshaler.
func (t Token) MarshalText() ([]byte, error) { return []byte(t.value), nil }

// Plain marshals to text, without a format.
type Plain struct{ value string }

// MarshalText implements encoding.TextMarshaler.
func (p Plain) MarshalText() ([]byte, error) { return []byte(p.value), nil }

// Color is an enum.
//
// swagger:enum Color
type Color string

const (
	// Red is red.
	Red Color = "red"
	// Blue is blue.
	Blue Color = "blue"
)

// Number is a string in the API.
//
// swagger:type string
type Number int

// Zip is a definition with a format.
//
// swagger:model
// swagger:strfmt zip
type Zip string

// Key is a generic type with a format.
//
// swagger:strfmt key
type Key[T any] string

// Count has no annotation.
type Count int

// Owner has no annotation.
type Owner struct {
	Code  Code  `json:"code"`
	Color Color `json:"color"`
	Zip   Zip   `json:"zip"`
}

// CodeAlias is an alias of Code.
//
// swagger:model
type CodeAlias = Code

// PointAlias is an alias of Point.
//
// swagger:model
type PointAlias = Point

// EmailsAlias is an alias of Emails.
//
// swagger:model
type EmailsAlias = Emails

// IDAlias is an alias of ID.
//
// swagger:model
type IDAlias = ID

// TokenAlias is an alias of Token.
//
// swagger:model
type TokenAlias = Token

// PlainAlias is an alias of Plain.
//
// swagger:model
type PlainAlias = Plain

// ColorAlias is an alias of Color.
//
// swagger:model
type ColorAlias = Color

// NumberAlias is an alias of Number.
//
// swagger:model
type NumberAlias = Number

// ZipAlias is an alias of Zip.
//
// swagger:model
type ZipAlias = Zip

// KeyAlias is an alias of an instance of Key.
//
// swagger:model
type KeyAlias = Key[int]

// CountAlias is an alias of Count.
//
// swagger:model
type CountAlias = Count

// OwnerAlias is an alias of Owner.
//
// swagger:model
type OwnerAlias = Owner

// Codes is an alias of a list of Code.
//
// swagger:model
type Codes = []Code

// CodePointer is an alias of a pointer.
//
// swagger:model
type CodePointer = *Code

// Middle has no annotation.
type Middle = Code

// Chain goes through Middle to Code.
//
// swagger:model
type Chain = Middle

// Formatted has the format, on an alias.
//
// swagger:strfmt formatted
// maxLength: 7
type Formatted = string

// FormattedChain goes through Formatted.
//
// swagger:model
type FormattedChain = Formatted

// ModelChain goes through another definition.
//
// swagger:model
type ModelChain = CodeAlias

// OwnFormat replaces the format of Code.
//
// swagger:model
// swagger:strfmt own
type OwnFormat = Code

// Item uses the aliases in its properties.
//
// swagger:model
type Item struct {
	Code   CodeAlias  `json:"code"`
	Point  PointAlias `json:"point"`
	Key    Key[int]   `json:"key"`
	KeyRef KeyAlias   `json:"keyRef"`
	Chain  Chain      `json:"chain"`
}

// ListParams uses the aliases in parameters.
//
// swagger:parameters list
type ListParams struct {
	// in: query
	Code CodeAlias `json:"code"`
	// in: query
	Point PointAlias `json:"point"`
	// in: query
	Emails EmailsAlias `json:"emails"`
	// in: query
	ID IDAlias `json:"id"`
	// in: query
	Token TokenAlias `json:"token"`
	// in: query
	Color ColorAlias `json:"color"`
	// in: query
	Number NumberAlias `json:"number"`
	// in: query
	Zip ZipAlias `json:"zip"`
	// in: query
	Key KeyAlias `json:"key"`
	// in: query
	Count CountAlias `json:"count"`
	// in: query
	Codes Codes `json:"codes"`
	// in: query
	Chain Chain `json:"chain"`
	// in: query
	FormattedChain FormattedChain `json:"formattedChain"`
	// in: query
	ModelChain ModelChain `json:"modelChain"`
	// in: query
	OwnFormat OwnFormat `json:"ownFormat"`
	// in: query
	Pointer *CodeAlias `json:"pointer"`
	// in: query
	List []CodeAlias `json:"list"`
	// Owner is a struct: a query parameter cannot have it.
	//
	// in: query
	Owner OwnerAlias `json:"owner"`
}

// ListResponse uses the aliases in headers.
//
// swagger:response list
type ListResponse struct {
	Code  CodeAlias   `json:"X-Code"`
	Point PointAlias  `json:"X-Point"`
	Color ColorAlias  `json:"X-Color"`
	Count CountAlias  `json:"X-Count"`
	Chain ModelChain  `json:"X-Chain"`
	List  []CodeAlias `json:"X-List"`

	// in: body
	Body Item
}

// swagger:route GET /list list
//
// Responses:
//
//	200: list
func List() {}
