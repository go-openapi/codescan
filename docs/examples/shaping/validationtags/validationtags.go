// SPDX-License-Identifier: Apache-2.0

// Package validationtags holds the annotated declarations used by the
// "Required from validation tags" how-to. validationtags_test.go scans it
// twice — without and with ValidationTags — and writes the before/after golden
// fragments the guide renders.
package validationtags

// snippet:model

// Signup is the body a gin handler binds.
//
// swagger:model
type Signup struct {
	// Email identifies the user.
	Email string `json:"email" binding:"required,email"`

	// Name is required, although it is a pointer.
	Name *string `json:"name" binding:"required"`

	// Age has rules, but not required.
	Age int `json:"age" binding:"gte=0,lte=150"`

	// Tags: required applies to each element, not to the list.
	Tags []string `json:"tags" binding:"dive,required"`

	// Nick: the comment wins over the tag.
	//
	// required: false
	Nick string `json:"nick" binding:"required"`
}

// endsnippet:model
