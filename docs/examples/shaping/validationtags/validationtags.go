// SPDX-License-Identifier: Apache-2.0

// Package validationtags holds the annotated declarations used by the
// "Validations from struct tags" how-to. validationtags_test.go scans it
// twice — without and with ValidationTags — and writes the before/after golden
// fragments the guide renders.
//
//nolint:tagalign // the order of tags may be significant to the scanner, when several tags declare divergent settings.
package validationtags

// snippet:model

// Signup is the body a gin handler binds.
//
// swagger:model
type Signup struct {
	// Email identifies the user.
	Email string `json:"email" binding:"required,email"`

	// Name is required, although it is a pointer.
	Name *string `json:"name" binding:"required,min=2,max=64"`

	// Age has bounds, but is not required.
	Age int `json:"age" binding:"gte=0,lte=150"`

	// Plan is one of three values.
	Plan string `json:"plan" binding:"oneof=free pro team"`

	// Tags holds up to five tags of up to 20 characters each.
	Tags []string `json:"tags" binding:"max=5,dive,max=20"`

	// Nick: the comment wins over the tag's minimum.
	//
	// min length: 3
	Nick string `json:"nick" binding:"min=1,max=16"`
}

// endsnippet:model
