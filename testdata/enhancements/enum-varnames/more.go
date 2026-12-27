// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package enum_varnames

const (
	// GradeAbsent comes after all the constants of api.go.
	GradeAbsent Grade = "absent"
)

// MoreExamParams narrows the enum of array items.
//
// swagger:parameters listExams
type MoreExamParams struct {
	// The grades to keep, from a shorter list.
	//
	// in: query
	// items.enum: mid,a-low
	NarrowedItems []Grade `json:"narrowedItems"`
}

// Session is an enum with its own definition: only this definition lists the names of the constants.
//
// swagger:model
// swagger:enum
type Session string

const (
	// SessionSpring starts in May.
	SessionSpring Session = "spring"

	SessionAutumn Session = "autumn"
)

// SessionPlan refers to the definition of Session.
//
// swagger:model
type SessionPlan struct {
	// The first session.
	First Session `json:"first"`

	// The second session.
	Second Session `json:"second"`
}

// SessionParams inlines Session, because a query parameter cannot refer to a definition.
//
// swagger:parameters listExams
type SessionParams struct {
	// The session.
	//
	// in: query
	Session Session `json:"session"`
}
