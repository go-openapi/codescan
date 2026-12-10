// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package validation_tags exercises Options.ValidationTags: `required` in a gin `binding:` or a
// go-playground `validate:` tag makes a schema property or a parameter required.
package validation_tags

// Signup is a gin request body.
//
// swagger:model Signup
type Signup struct {
	// Email is required by its tag.
	Email string `json:"email" binding:"required,email"`

	// Name is required by its tag, although it is a pointer.
	Name *string `json:"name" binding:"required"`

	// Nick is required by its tag, although its json tag has omitempty.
	Nick string `json:"nick,omitempty" binding:"required"`

	// Age has a tag without required: optional, unless InferRequired says otherwise.
	Age int `json:"age" binding:"gte=0"`

	// Tags is optional: required applies to the elements, after dive.
	Tags []string `json:"tags" binding:"dive,required"`

	// Color is optional: required is one side of a disjunction.
	Color string `json:"color" binding:"required|eq=none"`

	// Override is optional: the comment wins over the tag.
	//
	// required: false
	Override string `json:"override" binding:"required"`

	// Other is required only when "validate" is listed.
	Other string `json:"other" validate:"required"`

	// Bad is optional: its tag is malformed, so the scan warns and skips it.
	Bad string `json:"bad" binding:"required,,min=1"`

	// Skip is optional: the validator skips this field.
	Skip string `json:"skip" binding:"-"`
}

// ListParams holds the parameters of listSignups.
//
// swagger:parameters listSignups
type ListParams struct {
	// Page is required by its tag.
	//
	// in: query
	Page int `json:"page" binding:"required,min=1"`

	// Size is optional.
	//
	// in: query
	Size int `json:"size" binding:"max=100"`

	// Token is required by its tag.
	//
	// in: header
	Token string `json:"X-Token" binding:"required"`

	// Debug is optional: the comment wins over the tag.
	//
	// in: query
	// required: false
	Debug bool `json:"debug" binding:"required"`
}

// CreateParams holds the parameters of createSignup.
//
// swagger:parameters createSignup
type CreateParams struct {
	// Body is required by its tag.
	//
	// in: body
	Body Signup `json:"body" binding:"required"`
}

// ListSignups lists signups.
//
// swagger:route GET /signups signups listSignups
//
// Responses:
//
//	200: description: ok
func ListSignups() {}

// CreateSignup creates a signup.
//
// swagger:route POST /signups signups createSignup
//
// Responses:
//
//	201: description: created
func CreateSignup() {}
