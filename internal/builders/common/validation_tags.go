// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"go/ast"
	"reflect"
	"strconv"

	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"github.com/go-openapi/codescan/internal/parsers/validatetag"
)

// ValidationTags parses the struct tags of afld named in Options.ValidationTags, one Spec per key
// present on the field, in the order the keys are listed.
//
// A malformed tag records a scan.invalid-validation-tag Warning and is skipped. Returns nil when the
// option is off or the field has no tag.
func (s *Builder) ValidationTags(afld *ast.Field) []validatetag.Spec {
	keys := s.Ctx.ValidationTags()
	if len(keys) == 0 || afld == nil || afld.Tag == nil {
		return nil
	}

	raw, err := strconv.Unquote(afld.Tag.Value)
	if err != nil {
		return nil // ParseFieldTag reports an unreadable tag
	}
	tags := reflect.StructTag(raw)

	var specs []validatetag.Spec
	for _, key := range keys {
		value, ok := tags.Lookup(key)
		if !ok {
			continue
		}

		spec, err := validatetag.Parse(value)
		if err != nil {
			s.RecordDiagnostic(grammar.Warnf(s.Ctx.PosOf(afld.Pos()), grammar.CodeInvalidValidationTag,
				"%s:%q is skipped: %v", key, value, err))

			continue
		}
		specs = append(specs, spec)
	}

	return specs
}

// RequiredByTags returns true when one of specs carries a `required` rule on the value itself: not
// after `dive`, not inside a `|` disjunction.
func RequiredByTags(specs []validatetag.Spec) bool {
	for _, spec := range specs {
		if spec.Has("required") {
			return true
		}
	}

	return false
}
