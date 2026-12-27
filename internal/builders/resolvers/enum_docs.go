// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package resolvers

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-openapi/codescan/internal/ifaces"
	oaispec "github.com/go-openapi/spec"
)

// Vendor extensions that describe the values of a swagger:enum type.
//
// Both are lists with one entry per value, in the order of the enum. go-swagger reads them by position to generate the
// constants of the enum.
const (
	// ExtEnumVarNames lists the names of the Go constants. Only the definition of the enum type has it: go-swagger
	// declares a constant with each name, so a second list with the same names would generate code that does not compile.
	ExtEnumVarNames = "x-go-enum-varnames"

	// ExtEnumDesc lists the comments of the Go constants. The entry of a constant without a comment is empty.
	ExtEnumDesc = "x-go-enum-desc"
)

// AddEnumNames adds the names of the enum constants to ve: see [ExtEnumVarNames].
//
// It does nothing when docs has no names, when ve already has a list from the author, or when skip is true.
func AddEnumNames(ve *oaispec.VendorExtensible, docs ifaces.EnumDocs, skip bool) {
	if _, isAuthored := ve.Extensions[ExtEnumVarNames]; !isAuthored && len(docs.Names) > 0 {
		AddExtension(ve, ExtEnumVarNames, toAnySlice(docs.Names), skip)
	}
}

// AddEnumComments adds the comments of the enum constants to ve: see [ExtEnumDesc].
//
// It does nothing when all comments are empty, when ve already has a list from the author, or when skip is true.
func AddEnumComments(ve *oaispec.VendorExtensible, docs ifaces.EnumDocs, skip bool) {
	if _, isAuthored := ve.Extensions[ExtEnumDesc]; !isAuthored && strings.Join(docs.Comments, "") != "" {
		AddExtension(ve, ExtEnumDesc, toAnySlice(docs.Comments), skip)
	}
}

// AppendEnumDocs appends one line per enum value to description: the value, the name of its constant and its comment.
//
// It returns description unchanged when enum no longer holds the values that docs describe,
// because an `enum:` keyword or a validation tag replaced them.
//
// The schema and parameter builders both call it, unless the SkipEnumDescriptions option is set.
// Response headers do not call it: their description never lists the values.
//
// See go-swagger/go-swagger#2922.
func AppendEnumDocs(description string, enum []any, docs ifaces.EnumDocs) string {
	if len(docs.Values) == 0 || !reflect.DeepEqual(enum, docs.Values) {
		return description
	}

	lines := make([]string, 0, len(docs.Values)+1)
	if description != "" {
		lines = append(lines, description)
	}
	for i, value := range docs.Values {
		lines = append(lines, enumDocLine(value, docs.Names[i], docs.Comments[i]))
	}

	return strings.Join(lines, "\n")
}

// enumDocLine returns the line that describes value.
//
// It renders comment on a single line, and removes name from its start, because the line already has it.
func enumDocLine(value any, name, comment string) string {
	line := fmt.Sprintf("%v %s", value, name)

	words := strings.Fields(comment)
	if len(words) > 1 && words[0] == name {
		words = words[1:]
	}
	if len(words) > 0 {
		line += " " + strings.Join(words, " ")
	}

	return line
}

// toAnySlice converts list to the type that [oaispec.Extensions.GetStringSlice] reads, which is also the type of a list
// in a decoded spec.
func toAnySlice(list []string) []any {
	result := make([]any, 0, len(list))
	for _, item := range list {
		result = append(result, item)
	}

	return result
}
