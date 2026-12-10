// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package validation_tags_rules exercises the Swagger validations Options.ValidationTags maps from
// gin `binding:` / go-playground `validate:` rules, on schema properties, parameters and response
// headers.
package validation_tags_rules

import "github.com/go-openapi/strfmt"

// Code is a string with a format chosen by its declaration.
//
// swagger:strfmt isbn
type Code string

// Tags is a model, so a field of this type is a $ref.
//
// swagger:model Tags
type Tags []string

// Product has one field per mapping row.
//
// swagger:model Product
type Product struct {
	// Name -- string lengths.
	Name string `json:"name" binding:"min=2,max=40"`

	// SKU -- strict lengths move by one; len sets both.
	SKU string `json:"sku" binding:"gt=3,lt=12"`

	// Ref -- len on a string.
	Ref string `json:"ref" binding:"len=8"`

	// Price -- number bounds, the strict one exclusive.
	Price float64 `json:"price" binding:"gt=0,lte=10000"`

	// Stock -- integer bounds.
	Stock int `json:"stock" binding:"gte=0"`

	// Color -- oneof on a string, quoted values keep their spaces.
	Color string `json:"color" binding:"oneof=red green 'light blue'"`

	// Size -- oneof on an integer.
	Size int `json:"size" binding:"oneof=36 38 40"`

	// Labels -- list counts, unique, and rules for each element after dive.
	Labels []string `json:"labels" binding:"min=1,max=5,unique,dive,min=2,max=10"`

	// Grid -- nested dive.
	Grid [][]int `json:"grid" binding:"dive,dive,gte=0,lt=10"`

	// Attributes -- map size, and map values on additionalProperties after dive.
	Attributes map[string]string `json:"attributes" binding:"max=8,dive,keys,min=1,endkeys,max=64"`

	// Contact -- a format.
	Contact string `json:"contact" binding:"email"`

	// Site -- url maps to uri.
	Site string `json:"site" binding:"http_url"`

	// Released -- a datetime layout picks a format.
	Released string `json:"released" binding:"datetime=2006-01-02"`

	// ID -- a tag format replaces the format codescan inferred for strfmt.UUID.
	ID strfmt.UUID `json:"id" binding:"uuid4"`

	// Code -- the declaration's swagger:strfmt wins over the tag.
	Code Code `json:"code" binding:"email"`

	// Barcode -- the field's swagger:strfmt wins over the tag.
	//
	// swagger:strfmt ssn
	Barcode string `json:"barcode" binding:"email"`

	// Digest -- a [16]byte is emitted as a string, so len=16 has nowhere to go: hint.
	//
	// swagger:strfmt uuid
	Digest [16]byte `json:"digest" binding:"len=16"`

	// Tags -- a $ref field takes no tag validation: hint.
	Tags Tags `json:"tags" binding:"min=1"`

	// Title -- the comment wins over the tag.
	//
	// min length: 5
	Title string `json:"title" binding:"min=2,max=80"`

	// Note -- two keys apply in the order ValidationTags lists them; the later one wins.
	Note string `json:"note" binding:"max=5" validate:"max=8"`

	// Bad -- min=abc is skipped with a warning, max=3 still applies.
	Bad string `json:"bad" binding:"min=abc,max=3"`
}

// SearchParams holds the parameters of searchProducts.
//
// swagger:parameters searchProducts
type SearchParams struct {
	// Page -- integer bounds on a query parameter.
	//
	// in: query
	Page int `json:"page" binding:"gte=1,lte=500"`

	// Sort -- oneof on a query parameter.
	//
	// in: query
	Sort string `json:"sort" binding:"oneof=name price"`

	// IDs -- list counts, and items rules after dive.
	//
	// in: query
	IDs []string `json:"ids" binding:"max=20,dive,uuid"`

	// Trace -- a header parameter with a format.
	//
	// in: header
	Trace string `json:"X-Trace" binding:"uuid4"`
}

// SearchResponse has headers carrying rules.
//
// swagger:response searchResponse
type SearchResponse struct {
	// Total -- number bounds on a header.
	Total int `json:"X-Total" binding:"gte=0"`

	// Pages -- items rules after dive on a header.
	Pages []int `json:"X-Pages" binding:"max=3,dive,gte=1"`

	// in: body
	Body []Product `json:"body"`
}

// SearchProducts searches products.
//
// swagger:route GET /products products searchProducts
//
// Responses:
//
//	200: searchResponse
func SearchProducts() {}
