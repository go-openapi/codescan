// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/go-openapi/codegen/mangling"

	"github.com/go-openapi/codescan/internal/builders/common"
	"github.com/go-openapi/codescan/internal/builders/handlers"
	"github.com/go-openapi/codescan/internal/builders/resolvers"
	"github.com/go-openapi/codescan/internal/ifaces"
	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"github.com/go-openapi/codescan/internal/scanner"
	oaispec "github.com/go-openapi/spec"
)

// Builder knows how to build a spec schema from go source.
//
// # Details
//
// See the maintainer notes in README.md (sibling file).
type Builder struct {
	options
	*common.Builder

	GoName         string
	Name           string
	annotated      bool
	discovered     []*scanner.EntityDecl
	methodMangler  mangling.GoMangler // see [§method-mangler](./README.md#method-mangler).
	skipExtensions bool
	emitXGoType    bool // stamp x-go-type on definitions; see [§traceability](./README.md#traceability).

	// Embed-recursion depth for ambiguous-embed diagnostics; see
	// [§embed-depth](./README.md#embed-depth).
	embedDepth int

	// dissolving lists the named types being built inline, outermost first.
	// dissolveNamed reads it to stop on a recursive type.
	dissolving []*types.Named

	// skipInlinedKeywords is set while building a field that replaces its type, with swagger:strfmt for example.
	// The keywords of the replaced type do not apply; see applyInlinedKeywords.
	skipInlinedKeywords bool

	// declSchema is the definition being built by buildFromDecl.
	declSchema *oaispec.Schema

	// embedInherited carries a `required:` annotation on an embedded field down to the properties it
	// promotes (go-swagger#2701).
	//
	// Set with save/restore around the embed recursion in scanEmbeddedFields.
	// The mechanism is shared with the parameters and responses builders via common.EmbedInheritance;
	// the schema builder consumes only Required (it has no `in:` location concept).
	embedInherited common.EmbedInheritance

	// omitted is the set of struct fields the active `swagger:omit` scope filters out of the
	// promotion walk, keyed by field object (see omit.go).
	//
	// Pushed around each embed walk and popped after it, so sibling embeds never leak into one
	// another.
	omitted map[*types.Var]struct{}
}

// NewBuilder constructs an initialized [Builder].
func NewBuilder(ctx *scanner.ScanCtx, decl *scanner.EntityDecl) *Builder {
	return &Builder{
		Builder:        common.New(ctx, decl),
		methodMangler:  *ctx.Mangler(),
		skipExtensions: ctx.SkipExtensions(),
		emitXGoType:    ctx.EmitXGoType(),
	}
}

// Build a schema spec.
//
// The output is either stored in the passed definitions map (when used with [WithDefinitions]), or
// in the target renderer (when used with [WithType]).
func (s *Builder) Build(opts ...Option) error {
	s.options = optionsWithDefaults(opts) // set options for this build
	if s.definitions == nil && s.inputType == nil || s.definitions != nil && s.inputType != nil {
		panic("dev error: Build must be called with either a map of definitions or a single type")
	}

	if s.definitions != nil {
		// top-level declarations
		s.inferNames()

		// Key the definitions map by the fully-qualified identity key (pkgpath/name), not the bare
		// s.Name: distinct Go types that share a short name must not collide here. s.Name stays the leaf
		// so annotateSchema's x-go-name / x-go-package emission is unchanged.
		// The reduce stage shortens keys back afterwards.
		//
		// §9.1/§12.1.
		defKey := s.Decl.DefKey()

		schema := s.definitions[defKey] // if not named, empty schema
		err := s.buildFromDecl(&schema)
		if err != nil {
			return err
		}

		// Decl-level `swagger:additionalProperties` rides on top of the type-derived schema (lowest
		// priority; object-only).
		// Applied after the Go type is resolved so it can complement a struct, override a map's element
		// schema, or warn-and-drop on a non-object.
		//
		// See classifierAdditionalProperties.
		s.classifierAdditionalProperties(&schema, s.Ctx.PosOf(s.Decl.Pos()))
		s.classifierPatternProperties(&schema, s.Ctx.PosOf(s.Decl.Pos()))

		// The decl-comment block is dispatched before the Go type is resolved onto the schema (see
		// buildFromDecl), so the inline checkShape ran against an empty type.
		// Re-gate now that the type is known: strip validations illegal for the resolved type and warn,
		// and re-type the value keywords that were coerced against nothing.
		// See [§decl-shape-recheck](./README.md#decl-shape-recheck).
		handlers.RecoerceDeclValues(&schema, s.Ctx.PosOf(s.Decl.Pos()), s.RecordDiagnostic)
		handlers.RecheckSchemaShape(&schema, s.Ctx.PosOf(s.Decl.Pos()), s.RecordDiagnostic)

		s.definitions[defKey] = schema

		return nil
	}

	// build from parameter/response schema
	if err := s.buildFromType(s.inputType, s.target); err != nil {
		return err
	}
	if s.simpleSchema {
		s.validateSimpleSchemaOutcome()
	}
	return nil
}

func (s *Builder) SetDiscovered(discovered []*scanner.EntityDecl) {
	s.discovered = discovered
}

// declPos returns the position of the declaration being built, used as a coarse fallback for
// diagnostics raised deep in the type dispatch where no finer AST node is in scope.
//
// Returns the zero Position when unavailable.
func (s *Builder) declPos() token.Position {
	if s.Decl == nil {
		return token.Position{}
	}

	return s.Ctx.PosOf(s.Decl.Pos())
}

// warnUnsupportedGoType records a [grammar.CodeUnsupportedGoType] Warning that tpe could not be
// translated to a Swagger 2.0 construct and was dropped from the spec. where names the dispatch
// site (function / switch arm) for triage. tpe is any (a types.Type, *types.TypeName,
// ifaces.Objecter, …); the message renders its dynamic type and value.
func (s *Builder) warnUnsupportedGoType(where string, tpe any) {
	s.RecordDiagnostic(grammar.Warnf(
		s.declPos(),
		grammar.CodeUnsupportedGoType,
		"%s: unsupported Go type %[2]T (%[2]v); skipping", where, tpe,
	))
}

// buildFromDecl emits the schema for a top-level type declaration (named or alias).
//
// # Details
//
// See [§build-entry](./README.md#build-entry), [§special-types](./README.md#special-types) and
// [§user-overrides](./README.md#user-overrides).
func (s *Builder) buildFromDecl(schema *oaispec.Schema) error {
	s.declSchema = schema
	if s.applyDeclCommentBlock(schema) {
		// swagger:ignore short-circuit.
		return nil
	}
	defer s.annotateSchema(schema)()

	// Intercept stdlib specials before kind-dispatch (catches stdlib decls pulled in via the discovery
	// chain).
	// See [§special-types](./README.md#special-types).
	ps := NewTypable(schema, 0, s.skipExtensions)
	if ApplyStdlibSpecials(s.Decl.Obj(), ps, s.skipExtensions) {
		return nil
	}

	// Decl-site swagger:type override wins over type-driven default.
	// See [§user-overrides](./README.md#user-overrides) for the (handled, recurse) contract and the
	// Underlying() fallback rationale.
	if handled, recurse := s.classifierNamedTypeOverride(s.Decl.Comments(), ps, s.Decl.ObjType(), s.Ctx.PosOf(s.Decl.Pos())); handled {
		if !recurse {
			return nil
		}
		if named, ok := s.Decl.ObjType().(*types.Named); ok {
			return s.buildFromType(named.Underlying(), ps)
		}
	}

	switch tpe := s.Decl.ObjType().(type) {
	case *types.Named:
		if s.guardDecl(tpe) {
			return nil
		}
		// F1/F4: a swagger:model type carrying a swagger:strfmt or swagger:enum override publishes the
		// FULL override schema on its own definition, not the bare-underlying orphan ({type:string} with
		// the format dropped / no enum values).
		//
		// The override classifiers — the same ones the field site uses — inline that schema onto the
		// definition target here; field sites then $ref the definition (see buildNamedType's
		// swagger:model gate). swagger:type is already applied above (decl-site
		// classifierNamedTypeOverride).
		defTgt := NewTypable(schema, 0, s.skipExtensions)
		switch ut := tpe.Underlying().(type) {
		case *types.Struct:
			if s.classifierNamedStructStrfmt(s.Decl.Comments(), defTgt) {
				return nil
			}
		case *types.Basic:
			// EnumSourcePkg names the package a swagger:enum's const values are read from. A miss means the
			// declaration has no source — so it carries no annotation for this cascade to honour
			// either, and falling through is the same answer applyNamedShapeClassifier gives when
			// PkgForType misses.
			if pkg, hasSource := s.Decl.EnumSourcePkg(); hasSource {
				if s.classifierNamedBasic(s.Decl.Comments(), pkg, tpe, ut, defTgt) {
					resolvers.AddEnumNames(&schema.VendorExtensible, defTgt.enumDocs, s.skipExtensions)

					return nil
				}
			}
		case *types.Array:
			if handled, _ := s.classifierNamedArrayLike(s.Decl.Comments(), defTgt, ut.Elem()); handled {
				return nil
			}
		case *types.Slice:
			// Array and slice were missing from this switch, so a swagger:model sequence carrying a
			// `swagger:strfmt` published a definition with the format dropped — and nothing downstream
			// compensates, because buildNamedType's refModel gate skips the inline classifiers precisely
			// on the assumption that the declaration already applied the override.
			if handled, _ := s.classifierNamedArrayLike(s.Decl.Comments(), defTgt, ut.Elem()); handled {
				return nil
			}
		}
		// Build over what the declaration was WRITTEN over, not over the peeled underlying: the named
		// layer in `type Stamp time.Time` is the one the stdlib recognizers key on, and peeling discards
		// it.
		//
		// WrittenRHS declines for two unrelated reasons and only one of them has a fallback:
		//
		//   - the right-hand side is a shape it will not guess at (a generic instantiation, a
		//     dot-imported name). Underlying is honest there — it is what the written form denotes for
		//     every shape but a named one;
		//   - there is no source to read at all. Underlying is a WRONG answer there: it peels exactly
		//     the layer the recognizers key on, so `type Stamp time.Time` in a syntax-less package
		//     would render as a struct instead of `format: date-time`. Refuse rather than guess.
		//
		// The second branch is unreachable today — every EntityDecl is built from an AST walk, so
		// HasSource always holds — and is written out so it cannot start springing quietly the day one
		// is not. See [§declaration](../../scanner/README.md#declaration).
		rhs, ok := s.Decl.WrittenRHS()
		if !ok {
			if !s.Decl.HasSource() {
				return missingSource(tpe)
			}
			rhs = tpe.Underlying()
		}

		return s.buildFromType(rhs, NewTypable(schema, 0, s.skipExtensions))
	case *types.Alias:
		if s.guardDecl(tpe) {
			return nil
		}

		return s.buildAliasDefinition(tpe, schema)
	default:
		s.warnUnsupportedGoType("buildFromDecl", tpe)
		return nil
	}
}

// buildAliasDefinition writes the definition of an alias to schema, with the constant names of an enum when the alias has
// swagger:model.
func (s *Builder) buildAliasDefinition(tpe *types.Alias, schema *oaispec.Schema) error {
	target := NewTypable(schema, 0, s.skipExtensions)
	if err := s.buildDeclAlias(tpe, target); err != nil {
		return err
	}
	if s.Decl.HasModelAnnotation() {
		resolvers.AddEnumNames(&schema.VendorExtensible, target.enumDocs, s.skipExtensions)
	}

	return nil
}

// buildDeclAlias emits the schema for a top-level alias declaration.
//
// Three modes — Dissolve / $ref / Expand — selected by TransparentAliases × RefAliases.
//
// # Details
//
// See [§aliases](./README.md#aliases) and [§discovery](./README.md#discovery).
func (s *Builder) buildDeclAlias(tpe *types.Alias, target ifaces.SwaggerTypable) error {
	resolvers.MustHaveRightHandSide(tpe)

	// `swagger:strfmt` user-override on the alias decl.
	// Without this check, an alias decl decorated with `// swagger:strfmt <format>` would fall through
	// to the recognizer (`type X = any` → empty body) or to the underlying primitive (`type X =
	// int64` → `{integer, int64}`), silently dropping the user's annotation.
	//
	// Honouring it here mirrors `classifierNamedTypeOverride`'s decl-entry treatment of
	// `swagger:type`, and matches the strfmt-first cascade order from `classifierNamedBasic`.
	//
	// `swagger:strfmt` on a Named decl is unaffected — that path is covered by
	// `classifierNamedStructStrfmt` (struct underlying) and `classifierNamedBasic` (primitive
	// underlying), both fired from `buildNamedType` after the underlying-kind switch.
	s.warnUnfixableAliasEnum(s.Decl.Comments(), tpe, s.Ctx.PosOf(s.Decl.Pos()))

	// Detection is symmetric with the named decl arm above: the same element-driven items-vs-whole
	// rule, so `type ID = [16]byte` and `type ID [16]byte` publish the same definition.
	if s.classifierAliasStrfmt(s.Decl.Comments(), tpe, target) {
		return nil
	}

	rhs := tpe.Rhs()

	// Dissolve: no LHS definition, build directly from the RHS.
	if s.Ctx.TransparentAliases() {
		return s.buildFromType(rhs, target)
	}

	// Register the LHS so the spec's definitions section includes it even when not
	// swagger:model-annotated. s.Decl IS the alias's LHS decl by construction (see
	// [§discovery](./README.md#discovery) for why we skip the GetModel round-trip here).
	s.Ctx.AddDiscoveredModel(s.Decl)
	s.AppendPostDecl(s.Decl)

	// Expand: the definition of the alias has the full schema of its right-hand side.
	//
	// The right-hand side is built as it is written, not as its Underlying(), which would drop the annotations of a
	// named type and the canonical form of time.Time, error and json.RawMessage.
	if !s.Ctx.RefAliases() {
		return s.buildInline(rhs, target)
	}

	// $ref to the RHS's target.
	switch rtpe := rhs.(type) {
	case *types.Named:
		ro := rtpe.Obj()
		// Consult the stdlib recognizers first.
		// When the RHS is one of time.Time / error / json.RawMessage / any, emit the canonical inline
		// shape on the alias's OWN definition rather than chaining a $ref to a separately-built
		// definition.
		//
		// This matches what the sibling *types.Alias branch already does, and what TransparentAliases
		// mode already does for stdlib decls. It also keeps the standard library's prose out of the
		// document: chaining published a definition for the target (Time / RawMessage) carrying whatever
		// godoc that stdlib declaration happened to have, and the target does not exist at all once the
		// alias inlines the canonical shape directly.
		//
		// For predeclared `error`, this is also the only safe path: it has no package, so the GetModel
		// lookup below would nil-panic on Pkg().Path().
		// User-defined named types (non-stdlib) fall through to the GetModel + MakeRef chain as before.
		if ApplyStdlibSpecials(ro, target, s.skipExtensions) {
			return nil
		}
		if ro.Pkg() == nil {
			// Not a recognised special AND no package — predeclared but unsupported; degrade to
			// missingSource so the build fails cleanly.
			return missingSource(rtpe)
		}
		rdecl, found := s.Ctx.GetModel(ro.Pkg().Path(), ro.Name())
		if !found {
			return missingSource(rtpe)
		}

		return s.MakeRef(rdecl, target)
	case *types.Alias:
		ro := rtpe.Obj()
		if resolvers.UnsupportedBuiltin(rtpe) {
			s.warnUnsupportedGoType("buildDeclAlias", rtpe)

			return nil
		}

		if ApplyStdlibSpecials(ro, target, s.skipExtensions) {
			return nil
		}

		resolvers.MustNotBeABuiltinType(ro)

		rdecl, found := s.Ctx.GetModel(ro.Pkg().Path(), ro.Name())
		if !found {
			return missingSource(rtpe)
		}

		return s.MakeRef(rdecl, target)
	default: // alias to anonymous type
		return s.buildFromType(rhs, target)
	}
}

// buildFromType emits the schema for an arbitrary Go type into target.
//
// # Details
//
// See [§dispatch-table](./README.md#dispatch-table) for the named-type pivot;
// [§textmarshal-order](./README.md#textmarshal-order) for the TextMarshaler shortcut.
func (s *Builder) buildFromType(tpe types.Type, target ifaces.SwaggerTypable) error {
	// Aliases first — honour RefAliases / TransparentAliases before any content-based shortcut (a
	// TextMarshaler-implementing alias otherwise gets inlined and loses its alias indirection).
	if titpe, ok := tpe.(*types.Alias); ok {
		return s.buildAlias(titpe, target)
	}

	// TextMarshaler shortcut: only when reachable to a *types.Named by peeling pointers.
	// Anonymous structs that merely satisfy TextMarshaler via embedded-method promotion don't qualify
	// — they need the structural walk to preserve body / allOf shape.
	if hasNamedCore(tpe) && resolvers.IsTextMarshaler(tpe) {
		return s.buildFromTextMarshal(tpe, target)
	}

	switch titpe := tpe.(type) {
	case *types.Basic:
		if resolvers.UnsupportedBuiltinType(titpe) {
			s.warnUnsupportedGoType("buildFromType", tpe)
			return nil
		}
		return resolvers.SwaggerSchemaForType(titpe.String(), target)
	case *types.Pointer:
		return s.buildFromType(titpe.Elem(), target)
	case *types.Struct:
		return s.buildFromStruct(s.Decl, titpe, target.Schema(), make(map[string]propOwner))
	case *types.Interface:
		return s.buildFromInterface(s.Decl, titpe, target.Schema(), make(map[string]propOwner))
	case *types.Slice:
		defer s.descend("items")()
		return s.buildFromType(titpe.Elem(), target.Items())
	case *types.Array:
		defer s.descend("items")()
		return s.buildFromType(titpe.Elem(), target.Items())
	case *types.Map:
		return s.buildFromMap(titpe, target)
	case *types.Named:
		return s.buildNamedType(titpe, target)
	default:
		// Unknown kind (TypeParam, Chan, Signature, Union, future additions).
		// Warn-and-skip — panicking would degrade UX on user code we can't inspect.
		s.warnUnsupportedGoType("buildFromType", tpe)
		return nil
	}
}

// buildAlias emits a schema for an alias reached as a field/element type (not a top-level decl).
//
// An alias with swagger:model becomes a $ref to its definition. Any other alias is dissolved: its right-hand side is built
// in its place. TransparentAliases dissolves every alias, and so do parameters and headers, which cannot have a $ref.
//
// # Details
//
// See [§aliases](./README.md#aliases).
func (s *Builder) buildAlias(tpe *types.Alias, target ifaces.SwaggerTypable) error {
	return s.buildAliasAs(tpe, target, s.simpleSchema || s.Ctx.TransparentAliases())
}

// buildInline builds tpe like buildFromType, but dissolves an alias even when it has a definition.
func (s *Builder) buildInline(tpe types.Type, target ifaces.SwaggerTypable) error {
	if alias, ok := tpe.(*types.Alias); ok {
		return s.buildAliasAs(alias, target, true)
	}

	return s.buildFromType(tpe, target)
}

// buildAliasAs builds an alias. When inline is true, it dissolves the alias and the aliases of its right-hand side.
func (s *Builder) buildAliasAs(tpe *types.Alias, target ifaces.SwaggerTypable, inline bool) error {
	if resolvers.UnsupportedBuiltinType(tpe) {
		s.warnUnsupportedGoType("buildAlias", tpe)
		return nil
	}

	o := tpe.Obj()
	if ApplyStdlibSpecials(o, target, s.skipExtensions) {
		return nil
	}
	resolvers.MustNotBeABuiltinType(o)

	// Look the declaration up BEFORE any dissolve, so the alias's own classifier annotations are
	// honoured in all three modes.
	//
	// The lookup used to sit below the TransparentAliases return, which meant that mode dissolved
	// without ever reading the declaration — and a `swagger:strfmt` on the alias was lost. Not found
	// is only an error on the paths that need the decl to emit a $ref; TransparentAliases dissolves
	// regardless, as it did before.
	decl, ok := s.Ctx.GetModel(o.Pkg().Path(), o.Name())

	// refModel mirrors buildNamedType's gate: a swagger:model alias publishes its override on its OWN
	// definition (buildDeclAlias) and is referenced here, so the inline classifier is skipped.
	refModel := ok && decl.HasModelAnnotation() && !inline

	if ok {
		// `swagger:enum` on an alias is unfixable rather than merely unimplemented — report it wherever
		// the alias is reached, since that is where the members go missing.
		s.warnUnfixableAliasEnum(decl.Comments(), tpe, s.Ctx.PosOf(decl.Pos()))
	}

	if ok && !refModel {
		if handled, err := s.buildAliasOverride(tpe, decl, target); handled || err != nil {
			return err
		}
	}

	if inline {
		if err := s.buildInline(tpe.Rhs(), target); err != nil {
			return err
		}
		if ok {
			s.applyInlinedKeywords(decl.Comments(), target)
		}

		return nil
	}

	if !ok {
		return fmt.Errorf("can't find source file for aliased type: %v: %w", tpe, ErrSchema)
	}
	// Unannotated alias at a use site: dissolve to the unaliased target.
	// The annotation is the user's opt-in to exposing the alias as a first-class spec entity; without
	// it the aliasing is a Go implementation detail and the spec carries the underlying name.
	//
	// Matches the dissolve already performed under TransparentAliases, but applied per-decl based on
	// intent instead of per-mode.
	// See [§aliases](./README.md#aliases).
	if !decl.HasModelAnnotation() {
		return s.dissolveAlias(tpe, decl, target)
	}
	return s.MakeRef(decl, target)
}

// dissolveAlias builds the right-hand side of an alias in place of the alias, with the keywords of both. Those of the
// alias win.
func (s *Builder) dissolveAlias(tpe *types.Alias, decl *scanner.EntityDecl, target ifaces.SwaggerTypable) error {
	if err := s.buildFromType(tpe.Rhs(), target); err != nil {
		return err
	}
	s.applyInlinedKeywords(decl.Comments(), target)

	return nil
}

// buildAliasOverride builds an alias from the swagger:type or swagger:strfmt annotation of its declaration, and reports
// whether there is one.
func (s *Builder) buildAliasOverride(tpe *types.Alias, decl *scanner.EntityDecl, target ifaces.SwaggerTypable) (handled bool, err error) {
	// `swagger:type` first, then `swagger:strfmt` — the same precedence the named side applies at
	// buildNamedType, where classifierNamedTypeOverride runs ahead of the underlying-kind classifiers
	// and rides a co-present format as an advisory hint.
	//
	// ownType is the alias's right-hand side: that is what `inline` should inline.
	handled, recurse := s.classifierNamedTypeOverride(decl.Comments(), target, tpe.Rhs(), s.Ctx.PosOf(decl.Pos()))
	if !handled && !s.classifierAliasStrfmt(decl.Comments(), tpe, target) {
		return false, nil
	}
	if recurse {
		if err := s.buildFromType(tpe.Rhs(), target); err != nil {
			return true, err
		}
	}
	s.applyInlinedKeywords(decl.Comments(), target)

	return true, nil
}

// buildNamedType emits the schema for a *types.Named reached as a field/element/embed type.
//
// # Details
//
// See [§dispatch-table](./README.md#dispatch-table) and
// [§dissolve-named](./README.md#dissolve-named).
func (s *Builder) buildNamedType(titpe *types.Named, target ifaces.SwaggerTypable) error {
	if resolvers.UnsupportedBuiltin(titpe) {
		s.warnUnsupportedGoType("buildNamedType", titpe)

		return nil
	}

	tio := titpe.Obj()
	if ApplyStdlibSpecials(tio, target, s.skipExtensions) {
		return nil
	}

	// PkgForType-miss catches types we can't anchor to a scanned package (predeclared `comparable`,
	// generic type params, compiler-internal shapes).
	//
	// Complementary to the UnsupportedBuiltin guard above.
	if _, found := s.Ctx.PkgForType(titpe); !found {
		return nil
	}

	var cmt *ast.CommentGroup
	var isModel bool
	if decl, ok := s.Ctx.DeclForType(titpe); ok && decl != nil {
		cmt = decl.Comments()
		isModel = decl.HasModelAnnotation()
	}

	if err := s.buildNamedShape(titpe, cmt, isModel, target); err != nil {
		return err
	}
	s.applyInlinedKeywords(cmt, target)

	return nil
}

// buildNamedShape writes the type, the format and the enum of titpe, or a $ref to its definition. cmt is the comment
// of its declaration.
func (s *Builder) buildNamedShape(titpe *types.Named, cmt *ast.CommentGroup, isModel bool, target ifaces.SwaggerTypable) error {
	tio := titpe.Obj()

	// refModel: reference this type by $ref instead of inlining the override.
	// A swagger:model type carrying an override (strfmt/type/enum) publishes its override schema on
	// its OWN definition (applied at buildFromDecl) and is referenced here by $ref — the inline
	// override classifiers below are skipped (F1/F2/F4).
	//
	// BUT only in full-schema mode: under SimpleSchema (non-body params / response headers) a $ref is
	// illegal in OAS v2, so the override must still inline even for a swagger:model type.
	// Without swagger:model an override type inlines everywhere, as before.
	//
	// Nor is there a $ref when the type is dissolved, because there is no source-level TypeSpec to $ref:
	//   - outer decl is alias-syntax (TransparentAliases plumbing);
	//   - generic instantiation (Underlying carries substituted args).
	//
	// See [§dissolve-named](./README.md#dissolve-named).
	dissolve := s.Decl.IsAlias() || (titpe.TypeArgs() != nil && titpe.TypeArgs().Len() > 0)
	refModel := isModel && !s.simpleSchema && !dissolve

	if !refModel {
		if handled, recurse := s.classifierNamedTypeOverride(cmt, target, titpe, s.Ctx.PosOf(tio.Pos())); handled {
			if recurse {
				return s.buildFromType(titpe.Underlying(), target)
			}
			return nil
		}
	}

	// The shape-aware half of the classifier cascade, shared with the composition arm
	// (buildNamedAllOf) so the two cannot answer a `swagger:strfmt` / `swagger:enum` differently.
	// Skipped for a swagger:model type, whose overrides ride on its own definition.
	if !refModel {
		if handled, recurse := s.applyNamedShapeClassifier(cmt, titpe, target); handled {
			if recurse != nil {
				return recurse()
			}

			return nil
		}
	}

	// The annotations of the type were read above: the underlying type does not have them.
	if dissolve {
		if s.declSchema != nil && target.Schema() == s.declSchema {
			// The definition has the full type. The guard of dissolveNamed starts at the first nested occurrence.
			return s.buildFromType(titpe.Underlying(), target)
		}

		return s.dissolveNamed(titpe, target)
	}

	// Underlying-shape table.
	// See [§dispatch-table](./README.md#dispatch-table).
	switch utitpe := titpe.Underlying().(type) {
	case *types.Struct:
		return s.resolveRefOr(tio, target, nil)

	case *types.Interface:
		return s.resolveRefOrErr(tio, target, utitpe)

	case *types.Basic:
		if resolvers.UnsupportedBuiltinType(utitpe) {
			s.warnUnsupportedGoType("buildNamedType", tio)
			return nil
		}
		return s.resolveRefOr(tio, target, func() error {
			return resolvers.SwaggerSchemaForType(utitpe.String(), target)
		})

	case *types.Array:
		return s.buildNamedArrayLike(tio, utitpe.Elem(), target)
	case *types.Slice:
		return s.buildNamedArrayLike(tio, utitpe.Elem(), target)

	case *types.Map:
		return s.resolveRefOr(tio, target, nil)

	default:
		s.warnUnsupportedGoType("buildNamedType", utitpe)
		return nil
	}
}

// dissolveNamed builds titpe inline from its underlying type.
//
// A recursive type, such as `type Node[T any] struct{ Next *Node[T] }`, has no finite inline form and no definition
// to $ref. The recursion stops at the first repeated type, which is emitted as a bare object with a warning.
func (s *Builder) dissolveNamed(titpe *types.Named, target ifaces.SwaggerTypable) error {
	for _, outer := range s.dissolving {
		if !types.Identical(outer, titpe) {
			continue
		}

		s.RecordDiagnostic(grammar.Warnf(
			s.Ctx.PosOf(titpe.Obj().Pos()),
			grammar.CodeUnsupportedGoType,
			"%s is recursive and has no definition to reference; the nested occurrence is emitted without its properties",
			titpe.String(),
		))
		if _, isStruct := titpe.Underlying().(*types.Struct); isStruct && !s.simpleSchema {
			target.Typed("object", "")
		}

		return nil
	}

	s.dissolving = append(s.dissolving, titpe)
	defer func() { s.dissolving = s.dissolving[:len(s.dissolving)-1] }()

	return s.buildFromType(titpe.Underlying(), target)
}

// buildNamedArrayLike is the unified Array/Slice arm.
//
// The author's classifiers ran in applyNamedShapeClassifier before this point, so what remains is
// the $ref-or-inline decision and the items build.
func (s *Builder) buildNamedArrayLike(tio *types.TypeName, elem types.Type, tgt ifaces.SwaggerTypable) error {
	return s.resolveRefOr(tio, tgt, func() error {
		defer s.descend("items")()
		return s.buildFromType(elem, tgt.Items())
	})
}

// buildFromMap renders a Go map as a Swagger object with additionalProperties.
//
// A map is representable as {type: object, additionalProperties: V} only when its key marshals to a
// JSON string — string kinds, integer/uint kinds, or an encoding.TextMarshaler key
// (resolvers.IsJSONMapKey, mirroring encoding/json).
//
// A key that json.Marshal itself rejects (float, bool, struct without TextMarshaler, interface,
// …) is not silently dropped to a typeless property: it raises a warning and emits no
// additionalProperties (go-swagger#2251, §18).
func (s *Builder) buildFromMap(titpe *types.Map, tgt ifaces.SwaggerTypable) error {
	sch := tgt.Schema()
	if sch == nil {
		if s.simpleSchema {
			// validateSimpleSchemaOutcome replaces the object with a string, and warns.
			tgt.Typed("object", "")

			return nil
		}

		return fmt.Errorf("items doesn't support maps: %w", ErrSchema)
	}

	key := titpe.Key()
	if !resolvers.IsJSONMapKey(key) {
		s.RecordDiagnostic(grammar.Warnf(
			s.Ctx.PosOf(s.Decl.Pos()),
			grammar.CodeUnsupportedType,
			"map key type %s does not marshal to a JSON object key "+
				"(encoding/json supports string, integer kinds, or encoding.TextMarshaler); "+
				"additionalProperties dropped",
			key.String(),
		))
		return nil
	}

	eleProp := NewTypable(sch, tgt.Level(), s.skipExtensions)
	defer s.descend("additionalProperties")()

	return s.buildFromType(titpe.Elem(), eleProp.AdditionalProperties())
}

// annotateSchema returns a deferrable that decorates schema with x-go-name / x-go-package
// traceability extensions, unless the schema is just a $ref, in which case the source origin is the
// target's definition, not the reference site.
//
// When Options.EmitXGoType is set it also stamps x-go-type with the fully-qualified Go type — but
// only if a recognizer hasn't already set it (the special-type cases for `error` / the generic
// fallback carry their own deliberate value, which we must not clobber).
// See [§traceability](./README.md#traceability).
func (s *Builder) annotateSchema(schema *oaispec.Schema) func() {
	return func() {
		if schema.Ref.String() != "" {
			return
		}
		if s.Name != s.GoName {
			resolvers.AddExtension(&schema.VendorExtensible, "x-go-name", s.GoName, s.skipExtensions)
		}
		resolvers.AddExtension(&schema.VendorExtensible, "x-go-package", s.Decl.Obj().Pkg().Path(), s.skipExtensions)
		if s.emitXGoType {
			if _, exists := schema.Extensions["x-go-type"]; !exists {
				resolvers.AddExtension(&schema.VendorExtensible, "x-go-type", s.Decl.Obj().Pkg().Path()+"."+s.GoName, s.skipExtensions)
			}
		}
	}
}

// guardDecl filters known-unsupported builtins (unsafe.Pointer) and asserts the scanner-side
// invariant that o.Pkg() is non-nil before downstream code dereferences it.
//
// Returns true if the caller should skip processing.
func (s *Builder) guardDecl(tpe ifaces.Objecter) (skip bool) {
	if resolvers.UnsupportedBuiltin(tpe) {
		s.warnUnsupportedGoType("guardDecl", tpe)
		return true
	}
	resolvers.MustNotBeABuiltinType(tpe.Obj()) // invariant
	return false
}

// hasNamedCore reports whether tpe is, or peels through pointers to reach, a *types.Named.
//
// Gates content-based checks (notably the TextMarshaler shortcut) to types whose name is
// inspectable.
// Anonymous structural kinds can satisfy TextMarshaler via embedded method promotion but must take
// the structural dispatch instead.
func hasNamedCore(tpe types.Type) bool {
	for {
		switch t := tpe.(type) {
		case *types.Named:
			return true
		case *types.Pointer:
			tpe = t.Elem()
		default:
			return false
		}
	}
}
