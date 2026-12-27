// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package enum_varnames exercises the lists that a swagger:enum type contributes to a schema, a parameter, a response
// header and array items: its values, the names of its constants and their comments.
package enum_varnames

// Grade has constants in two files, comments of every form, and two constants with the same value.
//
// swagger:enum
type Grade string

const (
	// GradeTop is declared before GradeLow, in reverse alphabetical order.
	GradeTop Grade = "z-top"

	GradeMid Grade = "mid"

	// The lowest grade.
	//
	// It has a second paragraph,
	// on two lines.
	GradeLow Grade = "a-low"

	GradeTrailing Grade = "trailing" // GradeTrailing has a trailing comment.

	// GradeBoth has a doc comment.
	GradeBoth Grade = "both" // This trailing comment is not used.

	// GradeBest is another name for GradeTop.
	GradeBest Grade = "z-top"
)

// GradeAlone is declared outside of a group.
const GradeAlone Grade = "alone"

// Level skips the value 0, and has no comment on its constants.
//
// swagger:enum
type Level int

const (
	_ Level = iota
	LevelLow
	LevelHigh
)

// Exam uses the enums in properties.
//
// swagger:model
type Exam struct {
	// The grade.
	Grade Grade `json:"grade"`

	Level Level `json:"level"`

	// The grades of all sessions.
	Grades []Grade `json:"grades"`

	// Levels by topic.
	Levels map[string]Level `json:"levels"`

	// The grade, from a shorter list.
	//
	// enum: mid,a-low
	Narrowed Grade `json:"narrowed"`
}

// ExamParams uses the enums in parameters.
//
// swagger:parameters listExams
type ExamParams struct {
	// The grade.
	//
	// in: query
	Grade Grade `json:"grade"`

	// in: query
	Level Level `json:"level"`

	// The grades to keep.
	//
	// in: query
	Grades []Grade `json:"grades"`

	// The grade, from a shorter list.
	//
	// in: query
	// enum: mid,a-low
	Narrowed Grade `json:"narrowed"`

	// The grades to keep, from a shorter list.
	//
	// in: query
	// items.enum: mid,a-low
	NarrowedItems []Grade `json:"narrowedItems"`
}

// ExamResponse uses the enums in headers.
//
// swagger:response examResponse
type ExamResponse struct {
	// The grade.
	Grade Grade `json:"X-Grade"`

	// The levels.
	Levels []Level `json:"X-Levels"`

	// The grade, from a shorter list.
	//
	// enum: mid,a-low
	Narrowed Grade `json:"X-Narrowed"`

	// in: body
	Body Exam `json:"body"`
}

// swagger:route GET /exams listExams
//
// Lists the exams.
//
// responses:
//
//	200: examResponse
