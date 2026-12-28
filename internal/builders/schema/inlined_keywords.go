// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"go/ast"

	"github.com/go-openapi/codescan/internal/builders/handlers"
	"github.com/go-openapi/codescan/internal/ifaces"
	"github.com/go-openapi/codescan/internal/parsers/grammar"
	oaispec "github.com/go-openapi/spec"
)

// simpleValidationsTarget is a SimpleSchema target that can take the validations of an inlined type.
type simpleValidationsTarget interface {
	SimpleSchemaProbe
	SimpleValidations() *oaispec.CommonValidations
}

// applyInlinedKeywords applies the schema keywords in the comment of a type to target, where the type is inlined.
//
// It does nothing when target is a $ref: the definition has the keywords.
//
// See [§inlined-keywords](./README.md#inlined-keywords).
func (s *Builder) applyInlinedKeywords(cg *ast.CommentGroup, target ifaces.SwaggerTypable) {
	if cg == nil || s.skipInlinedKeywords {
		return
	}

	if target.In() == inBody {
		if sch := target.Schema(); sch != nil && sch.Ref.String() == "" {
			s.dispatchInlined(cg, sch)
		}

		return
	}

	simple, ok := target.(simpleValidationsTarget)
	if !ok || simple.HasRef() {
		return
	}

	// The handlers write to a full schema, so the keywords go through a scratch one.
	shape, valid := simple.SimpleSchemaShape(), simple.SimpleValidations()
	var scratch oaispec.Schema
	scratch.Typed(shape.Type, shape.Format)
	scratch.SetValidations(valid.Validations())
	scratch.Default, scratch.Example = shape.Default, shape.Example

	s.dispatchInlined(cg, &scratch)

	valid.SetValidations(scratch.Validations())
	shape.Default, shape.Example = scratch.Default, scratch.Example
	for name, value := range scratch.Extensions {
		target.AddExtension(name, value)
	}
}

func (s *Builder) dispatchInlined(cg *ast.CommentGroup, sch *oaispec.Schema) {
	// applyEnum already chose between the enum: keyword and the constants.
	hasEnum := len(sch.Enum) > 0

	// A parameter cannot have readOnly: or deprecated:, but the type may have them for its other uses.
	diag := func(d grammar.Diagnostic) {
		if d.Code != grammar.CodeUnsupportedInSimpleSchema {
			s.RecordDiagnostic(d)
		}
	}

	for _, block := range s.DeclBlocks(cg) {
		if hasEnum {
			block = blockWithoutEnum{block}
		}
		handlers.DispatchSchemaLevel0(block, nil, sch, "", diag, s.schemaOpts())
	}

	if sch != s.declSchema {
		return
	}

	// `type Derived Code` inlines Code in its own definition. The keywords of Derived were dispatched before
	// the type was built, so they are dispatched again to win over those of Code.
	for _, block := range s.DeclBlocks(s.Decl.Comments()) {
		handlers.DispatchSchemaLevel0(block, nil, sch, "", nil, s.schemaOpts())
	}
}

// blockWithoutEnum is a block that hides its enum: keyword from Walk.
type blockWithoutEnum struct {
	grammar.Block
}

func (b blockWithoutEnum) Walk(w grammar.Walker) {
	if raw := w.Raw; raw != nil {
		w.Raw = func(p grammar.Property) {
			if p.Keyword.Name != grammar.KwEnum {
				raw(p)
			}
		}
	}
	b.Block.Walk(w)
}
