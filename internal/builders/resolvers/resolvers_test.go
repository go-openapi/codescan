// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package resolvers

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/go-openapi/codescan/internal/ifaces"
	"github.com/go-openapi/codescan/internal/scantest/mocks"
	oaispec "github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestAddExtension(t *testing.T) {
	ve := &oaispec.VendorExtensible{
		Extensions: make(oaispec.Extensions),
	}

	key := "x-go-name"
	value := "Name"
	AddExtension(ve, key, value, false)
	veStr, ok := ve.Extensions[key].(string)
	require.TrueT(t, ok)
	assert.EqualT(t, value, veStr)

	key2 := "x-go-package"
	value2 := "schema"
	AddExtension(ve, key2, value2, false)
	veStr2, ok := ve.Extensions[key2].(string)
	require.TrueT(t, ok)
	assert.EqualT(t, value2, veStr2)

	key3 := "x-go-class"
	value3 := "Spec"
	AddExtension(ve, key3, value3, true)
	assert.Nil(t, ve.Extensions[key3])
}

// typableCapture builds a MockSwaggerTypable whose Typed() records the (swaggerType, format) pair
// it receives.
func typableCapture() (*mocks.MockSwaggerTypable, *[2]string) {
	got := new([2]string)
	m := &mocks.MockSwaggerTypable{
		TypedFunc: func(swaggerType, format string) {
			got[0] = swaggerType
			got[1] = format
		},
	}
	return m, got
}

func TestSwaggerSchemaForType(t *testing.T) {
	t.Run("supported builtins map to swagger types", func(t *testing.T) {
		cases := []struct {
			in   string
			want [2]string
		}{
			{"bool", [2]string{"boolean", ""}},
			{"byte", [2]string{"integer", "uint8"}},
			{"error", [2]string{"string", ""}},
			{"float32", [2]string{"number", "float"}},
			{"float64", [2]string{"number", "double"}},
			{"int", [2]string{"integer", "int64"}},
			{"int8", [2]string{"integer", "int8"}},
			{"int16", [2]string{"integer", "int16"}},
			{"int32", [2]string{"integer", "int32"}},
			{"int64", [2]string{"integer", "int64"}},
			{"rune", [2]string{"integer", "int32"}},
			{"string", [2]string{"string", ""}},
			{"uint", [2]string{"integer", "uint64"}},
			{"uint8", [2]string{"integer", "uint8"}},
			{"uint16", [2]string{"integer", "uint16"}},
			{"uint32", [2]string{"integer", "uint32"}},
			{"uint64", [2]string{"integer", "uint64"}},
			{"uintptr", [2]string{"integer", "uint64"}},
			{"object", [2]string{"object", ""}},
		}

		for _, tc := range cases {
			t.Run(tc.in, func(t *testing.T) {
				m, got := typableCapture()
				require.NoError(t, SwaggerSchemaForType(tc.in, m))
				assert.EqualT(t, tc.want, *got)
			})
		}
	})

	t.Run("complex64/128 returns ErrResolver", func(t *testing.T) {
		for _, name := range []string{"complex64", "complex128"} {
			t.Run(name, func(t *testing.T) {
				m := &mocks.MockSwaggerTypable{
					TypedFunc: func(_, _ string) { t.Fatalf("Typed should not be called for %q", name) },
				}
				err := SwaggerSchemaForType(name, m)
				require.Error(t, err)
				require.TrueT(t, errors.Is(err, ErrResolver))
			})
		}
	})

	t.Run("unknown type returns ErrResolver", func(t *testing.T) {
		m := &mocks.MockSwaggerTypable{
			TypedFunc: func(_, _ string) { t.Fatal("Typed should not be called for unknown type") },
		}
		err := SwaggerSchemaForType("bogus", m)
		require.Error(t, err)
		require.TrueT(t, errors.Is(err, ErrResolver))
	})
}

func TestUnsupportedBuiltin(t *testing.T) {
	t.Run("nil Obj returns false", func(t *testing.T) {
		m := &mocks.MockObjecter{ObjFunc: func() *types.TypeName { return nil }}
		assert.FalseT(t, UnsupportedBuiltin(m))
	})

	t.Run("unsafe package returns true", func(t *testing.T) {
		pkg := types.NewPackage("unsafe", "unsafe")
		tn := types.NewTypeName(token.NoPos, pkg, "Pointer", nil)
		m := &mocks.MockObjecter{ObjFunc: func() *types.TypeName { return tn }}
		assert.TrueT(t, UnsupportedBuiltin(m))
	})

	t.Run("user package returns false", func(t *testing.T) {
		pkg := types.NewPackage("example.com/foo", "foo")
		tn := types.NewTypeName(token.NoPos, pkg, "Bar", nil)
		m := &mocks.MockObjecter{ObjFunc: func() *types.TypeName { return tn }}
		assert.FalseT(t, UnsupportedBuiltin(m))
	})

	t.Run("universe-scope object returns false", func(t *testing.T) {
		// Pkg()==nil objects (predeclared error, any, etc.) never represent unsafe.Pointer and must
		// therefore not match.
		tn := types.NewTypeName(token.NoPos, nil, "error", nil)
		m := &mocks.MockObjecter{ObjFunc: func() *types.TypeName { return tn }}
		assert.FalseT(t, UnsupportedBuiltin(m))
	})
}

func TestUnsupportedBuiltinType(t *testing.T) {
	t.Run("Basic complex64 returns true", func(t *testing.T) {
		assert.TrueT(t, UnsupportedBuiltinType(types.Typ[types.Complex64]))
	})

	t.Run("Basic int returns false", func(t *testing.T) {
		assert.FalseT(t, UnsupportedBuiltinType(types.Typ[types.Int]))
	})

	t.Run("UnsafePointer Basic returns true", func(t *testing.T) {
		assert.TrueT(t, UnsupportedBuiltinType(types.Typ[types.UnsafePointer]))
	})

	t.Run("Chan returns true", func(t *testing.T) {
		ch := types.NewChan(types.SendRecv, types.Typ[types.Int])
		assert.TrueT(t, UnsupportedBuiltinType(ch))
	})

	t.Run("Signature returns true", func(t *testing.T) {
		sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(), false)
		assert.TrueT(t, UnsupportedBuiltinType(sig))
	})

	t.Run("TypeParam returns true", func(t *testing.T) {
		pkg := types.NewPackage("example.com/foo", "foo")
		tn := types.NewTypeName(token.NoPos, pkg, "T", nil)
		tp := types.NewTypeParam(tn, types.NewInterfaceType(nil, nil))
		assert.TrueT(t, UnsupportedBuiltinType(tp))
	})

	t.Run("Named delegates to UnsupportedBuiltin", func(t *testing.T) {
		pkg := types.NewPackage("example.com/foo", "foo")
		tn := types.NewTypeName(token.NoPos, pkg, "Foo", nil)
		named := types.NewNamed(tn, types.Typ[types.Int], nil)
		assert.FalseT(t, UnsupportedBuiltinType(named))
	})

	t.Run("Map (default case) returns false", func(t *testing.T) {
		m := types.NewMap(types.Typ[types.String], types.Typ[types.Int])
		assert.FalseT(t, UnsupportedBuiltinType(m))
	})
}

func TestIsFieldStringable(t *testing.T) {
	t.Run("scalar Ident returns true", func(t *testing.T) {
		for _, name := range []string{"int", "int8", "int64", "uint32", "float64", "string", "bool"} {
			assert.TrueT(t, IsFieldStringable(ast.NewIdent(name)), "want true for %s", name)
		}
	})

	t.Run("non-scalar Ident returns false", func(t *testing.T) {
		for _, name := range []string{"any", "Foo", "float32"} { // float32 isn't in the stringable set
			assert.FalseT(t, IsFieldStringable(ast.NewIdent(name)), "want false for %s", name)
		}
	})

	t.Run("StarExpr to scalar returns true", func(t *testing.T) {
		star := &ast.StarExpr{X: ast.NewIdent("int")}
		assert.TrueT(t, IsFieldStringable(star))
	})

	t.Run("StarExpr to non-scalar returns false", func(t *testing.T) {
		star := &ast.StarExpr{X: ast.NewIdent("Foo")}
		assert.FalseT(t, IsFieldStringable(star))
	})

	t.Run("other AST expr returns false", func(t *testing.T) {
		// SelectorExpr like pkg.Type — neither Ident nor StarExpr.
		sel := &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("Type")}
		assert.FalseT(t, IsFieldStringable(sel))

		// ArrayType — same, hits the else-return-false branch.
		arr := &ast.ArrayType{Elt: ast.NewIdent("int")}
		assert.FalseT(t, IsFieldStringable(arr))
	})
}

func TestParseFieldTag(t *testing.T) {
	// jsonTags is the default NameFromTags — name derived from the json tag.
	jsonTags := []string{"json"}

	ident := func(name string) *ast.Field {
		return &ast.Field{
			Names: []*ast.Ident{ast.NewIdent(name)},
			Type:  ast.NewIdent("int"),
		}
	}

	multi := func(names ...string) *ast.Field {
		idents := make([]*ast.Ident, 0, len(names))
		for _, n := range names {
			idents = append(idents, ast.NewIdent(n))
		}
		return &ast.Field{Names: idents, Type: ast.NewIdent("int")}
	}

	t.Run("no tag uses goName", func(t *testing.T) {
		f := ident("Foo")
		name, ignore, isString, omittable, err := ParseFieldTag(f, "Foo", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name)
		assert.FalseT(t, ignore)
		assert.FalseT(t, isString)
		assert.FalseT(t, omittable)
	})

	t.Run("empty goName falls back to first AST name", func(t *testing.T) {
		f := ident("Foo")
		name, _, _, _, err := ParseFieldTag(f, "", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name)
	})

	t.Run("json tag renames", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`json:\"foo,omitempty\"`"}
		name, ignore, isString, omittable, err := ParseFieldTag(f, "Foo", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "foo", name)
		assert.FalseT(t, ignore)
		assert.FalseT(t, isString)
		assert.TrueT(t, omittable)
	})

	t.Run("json omitzero is omittable", func(t *testing.T) {
		for _, tag := range []string{
			"`json:\"foo,omitzero\"`",
			"`json:\"foo,omitempty,omitzero\"`",
			"`json:\"foo,omitzero,string\"`",
		} {
			f := ident("Foo")
			f.Tag = &ast.BasicLit{Value: tag}
			name, ignore, _, omittable, err := ParseFieldTag(f, "Foo", jsonTags)
			require.NoError(t, err)
			assert.EqualT(t, "foo", name, tag)
			assert.FalseT(t, ignore, tag)
			assert.TrueT(t, omittable, tag)
		}
	})

	t.Run("omitzero on a non-json tag is not omittable", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`form:\"foo,omitzero\" json:\"foo\"`"}
		name, _, _, omittable, err := ParseFieldTag(f, "Foo", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "foo", name)
		assert.FalseT(t, omittable)
	})

	t.Run("omitzero as a name is not a directive", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`json:\"omitzero\"`"}
		name, _, _, omittable, err := ParseFieldTag(f, "Foo", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "omitzero", name)
		assert.FalseT(t, omittable)
	})

	t.Run("json:\"-\" marks ignored", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`json:\"-\"`"}
		name, ignore, _, _, err := ParseFieldTag(f, "Foo", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name)
		assert.TrueT(t, ignore)
	})

	t.Run("json:\",string\" on scalar sets isString", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`json:\",string\"`"}
		name, _, isString, _, err := ParseFieldTag(f, "Foo", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name)
		assert.TrueT(t, isString)
	})

	t.Run("whitespace-only tag value falls through", func(t *testing.T) {
		f := ident("Foo")
		// Backticks wrap a single space — TrimSpace of `" "` != empty (outer check passes), but Unquote
		// yields " " which does TrimSpace to empty — hits the final fallthrough.
		f.Tag = &ast.BasicLit{Value: "` `"}
		name, ignore, isString, omittable, err := ParseFieldTag(f, "Foo", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name)
		assert.FalseT(t, ignore)
		assert.FalseT(t, isString)
		assert.FalseT(t, omittable)
	})

	t.Run("malformed tag returns Unquote error", func(t *testing.T) {
		f := ident("Foo")
		// Unquote requires surrounding backticks/quotes.
		// Bare word is invalid.
		f.Tag = &ast.BasicLit{Value: "not-a-quoted-tag"}
		_, _, _, _, err := ParseFieldTag(f, "Foo", jsonTags)
		require.Error(t, err)
	})

	t.Run("multi-name group keeps each goName (go-swagger#2638)", func(t *testing.T) {
		// `R, G, B, A uint8` — go/types yields one var per name sharing the same AST field; each member
		// must keep its own name.
		f := multi("R", "G", "B", "A")
		for _, n := range []string{"R", "G", "B", "A"} {
			name, _, _, _, err := ParseFieldTag(f, n, jsonTags)
			require.NoError(t, err)
			assert.EqualT(t, n, name)
		}
	})

	t.Run("rename ignored on multi-name group, options still apply", func(t *testing.T) {
		f := multi("R", "G")
		f.Tag = &ast.BasicLit{Value: "`json:\"renamed,omitempty\"`"}
		name, ignore, _, omittable, err := ParseFieldTag(f, "G", jsonTags)
		require.NoError(t, err)
		assert.EqualT(t, "G", name, "a single rename cannot name N members")
		assert.FalseT(t, ignore)
		assert.TrueT(t, omittable, "omitempty still applies to every member")
	})

	t.Run("json:\"-\" on multi-name group ignores all members", func(t *testing.T) {
		f := multi("R", "G")
		f.Tag = &ast.BasicLit{Value: "`json:\"-\"`"}
		_, ignore, _, _, err := ParseFieldTag(f, "R", jsonTags)
		require.NoError(t, err)
		assert.TrueT(t, ignore)
	})

	// NameFromTags — the name is sourced from the first tag type that yields a usable name;
	// encoding/json directives always come from the json tag.

	t.Run("form tag names the field (go-swagger#2912)", func(t *testing.T) {
		f := ident("SortKey")
		f.Tag = &ast.BasicLit{Value: "`form:\"sort_key\"`"}
		name, _, _, _, err := ParseFieldTag(f, "SortKey", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "sort_key", name, "form: wins when it is first in the list")
	})

	t.Run("first usable tag in the list wins", func(t *testing.T) {
		f := ident("X")
		f.Tag = &ast.BasicLit{Value: "`json:\"x\" form:\"y\"`"}
		name, _, _, _, err := ParseFieldTag(f, "X", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "y", name, "form precedes json in the list")
	})

	t.Run("falls through a present-but-nameless tag", func(t *testing.T) {
		f := ident("X")
		// form is present but supplies no name (options only) — fall through to json.
		f.Tag = &ast.BasicLit{Value: "`json:\"x\" form:\",omitempty\"`"}
		name, _, _, _, err := ParseFieldTag(f, "X", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "x", name)
	})

	t.Run("no listed tag present falls back to goName", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`xml:\"foo\"`"}
		name, _, _, _, err := ParseFieldTag(f, "Foo", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name)
	})

	t.Run("empty nameTags ignores tags for naming, directives still apply", func(t *testing.T) {
		f := ident("Foo")
		f.Tag = &ast.BasicLit{Value: "`json:\"foo,omitempty\"`"}
		name, ignore, _, omittable, err := ParseFieldTag(f, "Foo", []string{})
		require.NoError(t, err)
		assert.EqualT(t, "Foo", name, "no tag consulted for the name")
		assert.FalseT(t, ignore)
		assert.TrueT(t, omittable, "omitempty still read from the json tag")
	})

	t.Run("json:\"-\" still excludes regardless of nameTags", func(t *testing.T) {
		f := ident("Secret")
		f.Tag = &ast.BasicLit{Value: "`json:\"-\" form:\"secret\"`"}
		_, ignore, _, _, err := ParseFieldTag(f, "Secret", []string{"form", "json"})
		require.NoError(t, err)
		assert.TrueT(t, ignore, "the json `-` directive is independent of name selection")
	})

	t.Run("directives read from json even when name comes from form", func(t *testing.T) {
		f := ident("Count")
		f.Tag = &ast.BasicLit{Value: "`json:\",omitempty,string\" form:\"count\"`"}
		name, ignore, isString, omittable, err := ParseFieldTag(f, "Count", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "count", name)
		assert.FalseT(t, ignore)
		assert.TrueT(t, isString)
		assert.TrueT(t, omittable)
	})

	t.Run("form name dropped on multi-name group", func(t *testing.T) {
		f := multi("R", "G")
		f.Tag = &ast.BasicLit{Value: "`form:\"renamed\"`"}
		name, _, _, _, err := ParseFieldTag(f, "G", []string{"form", "json"})
		require.NoError(t, err)
		assert.EqualT(t, "G", name, "a single rename cannot name N members, whatever the tag type")
	})
}

func TestIsTextMarshaler(t *testing.T) {
	pkg := types.NewPackage("example.com/x", "x")

	// namedWithMarshalText builds a named struct type carrying a value-receiver method
	// MarshalText whose results are the supplied tuple.
	namedWithMarshalText := func(name string, results *types.Tuple) *types.Named {
		tn := types.NewTypeName(token.NoPos, pkg, name, nil)
		named := types.NewNamed(tn, types.NewStruct(nil, nil), nil)
		recv := types.NewVar(token.NoPos, pkg, "m", named)
		sig := types.NewSignatureType(recv, nil, nil, types.NewTuple(), results, false)
		named.AddMethod(types.NewFunc(token.NoPos, pkg, "MarshalText", sig))
		return named
	}

	bytesAndError := types.NewTuple(
		types.NewVar(token.NoPos, nil, "", types.NewSlice(types.Typ[types.Byte])),
		types.NewVar(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
	)

	t.Run("MarshalText() ([]byte, error) satisfies the interface", func(t *testing.T) {
		named := namedWithMarshalText("Marshaler", bytesAndError)
		assert.TrueT(t, IsTextMarshaler(named))
		// A value-receiver method promotes to the pointer method set too.
		assert.TrueT(t, IsTextMarshaler(types.NewPointer(named)))
	})

	t.Run("type without MarshalText does not", func(t *testing.T) {
		tn := types.NewTypeName(token.NoPos, pkg, "Plain", nil)
		named := types.NewNamed(tn, types.NewStruct(nil, nil), nil)
		assert.FalseT(t, IsTextMarshaler(named))
	})

	t.Run("wrong signature (no error result) does not", func(t *testing.T) {
		onlyBytes := types.NewTuple(
			types.NewVar(token.NoPos, nil, "", types.NewSlice(types.Typ[types.Byte])),
		)
		assert.FalseT(t, IsTextMarshaler(namedWithMarshalText("Bad", onlyBytes)))
	})

	t.Run("builtin string does not", func(t *testing.T) {
		assert.FalseT(t, IsTextMarshaler(types.Typ[types.String]))
	})
}

func TestMustNotBeABuiltinType(t *testing.T) {
	t.Run("user type does not panic", func(t *testing.T) {
		pkg := types.NewPackage("example.com/foo", "foo")
		tn := types.NewTypeName(token.NoPos, pkg, "Foo", nil)
		assert.NotPanics(t, func() { MustNotBeABuiltinType(tn) })
	})

	t.Run("builtin panics wrapping ErrInternal", func(t *testing.T) {
		tn := types.NewTypeName(token.NoPos, nil, "complex64", nil)
		defer func() {
			r := recover()
			require.NotNil(t, r)
			err, ok := r.(error)
			require.TrueT(t, ok, "panic value should be an error")
			require.TrueT(t, errors.Is(err, ErrInternal))
		}()
		MustNotBeABuiltinType(tn)
	})
}

func TestInternalError_Error(t *testing.T) {
	// Exercises the internalError.Error method that satisfies the `error` interface used in
	// fmt.Errorf("...%w", ErrInternal).
	assert.EqualT(t, string(ErrInternal), ErrInternal.Error())
}

func TestMustIfaceFromSource(t *testing.T) {
	// mustIfaceFromSource is the toolchain-independent replacement for go/importer used to
	// materialize the encoding.TextMarshaler interface. Its contract: a valid one-line source
	// declaring an interface type T returns that interface; any deviation is a programming error
	// (src is a compile-time constant) and must panic wrapping ErrInternal — never resolve an
	// importer or nil-deref.
	assertPanicsWrappingErrInternal := func(t *testing.T, src string) {
		t.Helper()
		defer func() {
			r := recover()
			require.NotNil(t, r, "expected a panic")
			err, ok := r.(error)
			require.TrueT(t, ok, "panic value should be an error")
			require.TrueT(t, errors.Is(err, ErrInternal), "panic should wrap ErrInternal")
		}()
		_ = mustIfaceFromSource(src)
	}

	t.Run("valid interface source returns the interface", func(t *testing.T) {
		iface := mustIfaceFromSource(`package p; type T interface{ MarshalText() (text []byte, err error) }`)
		require.NotNil(t, iface)
		require.EqualT(t, 1, iface.NumMethods())
		require.EqualT(t, "MarshalText", iface.Method(0).Name())
	})

	t.Run("unparseable source panics wrapping ErrInternal", func(t *testing.T) {
		assertPanicsWrappingErrInternal(t, `%% this is not go %%`)
	})

	t.Run("type-check failure panics wrapping ErrInternal", func(t *testing.T) {
		// References an undefined type: with a nil importer nothing can resolve it, so the
		// type-checker errors rather than reaching out to a toolchain.
		assertPanicsWrappingErrInternal(t, `package p; type T interface{ Foo() Undefined }`)
	})

	t.Run("type T that is not an interface panics wrapping ErrInternal", func(t *testing.T) {
		assertPanicsWrappingErrInternal(t, `package p; type T struct{}`)
	})

	t.Run("missing type T panics wrapping ErrInternal", func(t *testing.T) {
		// Valid, type-checkable source that simply never declares T: the nil scope lookup must be
		// guarded into an ErrInternal panic, not an opaque nil dereference.
		assertPanicsWrappingErrInternal(t, `package p; type U interface{ Foo() }`)
	})
}

// TestFindASTField covers the file-less call, which every caller now makes reachable: a declaration
// whose package carries types but no parsed source hands findASTField a nil file.
//
// Without the guard astutil.PathEnclosingInterval dereferences it, so this asserts "no field" rather
// than a panic — the same answer as a position no field encloses.
func TestFindASTField(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", `package p

type T struct {
	Name string
}
`, parser.ParseComments)
	require.NoError(t, err)

	t.Run("a position inside a field yields that field", func(t *testing.T) {
		st, ok := file.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Type.(*ast.StructType)
		require.TrueT(t, ok)
		want := st.Fields.List[0]

		got := findASTField(file, want.Names[0].Pos())
		require.NotNil(t, got)
		assert.EqualT(t, want, got)
	})

	t.Run("a position no field encloses yields nothing", func(t *testing.T) {
		assert.Nil(t, findASTField(file, file.Pos()))
	})

	t.Run("no file yields nothing rather than panicking", func(t *testing.T) {
		assert.Nil(t, findASTField(nil, token.Pos(1)))
	})
}

// TestFindASTFieldFor covers the bridge between a type read from compiled export data and syntax parsed separately.
//
// The two halves reach one FileSet by different routes and get a token.File each, so the same declaration holds two
// unrelated token.Pos values. That is reproduced here rather than described: importerPos fabricates positions the
// way the export-data importer does — right filename, right line, column always 1 — so the position lookup fails
// for the same reason it fails in a real scan, and the fallback is what has to answer.
func TestFindASTFieldFor(t *testing.T) {
	const src = `package p

type T struct {
	Name  string
	Left, Right int
	Embedded
	*pkg.Qualified
}

type Other struct {
	Name int
}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	require.NoError(t, err)

	// The importer's own token.File for the same filename: one line per offset, so every position it hands out is
	// (line N, column 1). Registered after the parse, so its base differs and no position of one indexes the other.
	fake := fset.AddFile("p.go", -1, 512)
	lines := make([]int, 512)
	for i := range lines {
		lines[i] = i
	}
	require.True(t, fake.SetLines(lines))

	importerPos := func(line int) token.Pos { return token.Pos(fake.Base() + line - 1) }
	posOf := func(p token.Pos) token.Position { return fset.Position(p) }
	object := func(name string, line int) types.Object {
		return types.NewVar(importerPos(line), nil, name, types.Typ[types.String])
	}

	fields := func(typeName string) []*ast.Field {
		for _, decl := range file.Decls {
			spec, isType := decl.(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
			if !isType || spec.Name.Name != typeName {
				continue
			}

			return spec.Type.(*ast.StructType).Fields.List //nolint:forcetypeassert // the fixture declares structs
		}
		t.Fatalf("no struct %s in the fixture", typeName)

		return nil
	}
	inT := fields("T")

	t.Run("an exact position still wins", func(t *testing.T) {
		want := inT[0]
		obj := types.NewVar(want.Names[0].Pos(), nil, "Name", types.Typ[types.String])
		assert.EqualT(t, want, FindASTFieldFor(file, obj, posOf))
	})

	t.Run("a name and a line bridge an export-data position", func(t *testing.T) {
		assert.EqualT(t, inT[0], FindASTFieldFor(file, object("Name", 4), posOf))
	})

	t.Run("one of several names declared on a line", func(t *testing.T) {
		assert.EqualT(t, inT[1], FindASTFieldFor(file, object("Right", 5), posOf))
	})

	t.Run("an embedded field is named after its type", func(t *testing.T) {
		assert.EqualT(t, inT[2], FindASTFieldFor(file, object("Embedded", 6), posOf))
	})

	t.Run("through the pointer and qualifier of an embedded type", func(t *testing.T) {
		assert.EqualT(t, inT[3], FindASTFieldFor(file, object("Qualified", 7), posOf))
	})

	t.Run("the line is what keeps two structs' identical field names apart", func(t *testing.T) {
		assert.EqualT(t, fields("Other")[0], FindASTFieldFor(file, object("Name", 11), posOf))
	})

	t.Run("a name on the wrong line matches nothing", func(t *testing.T) {
		assert.Nil(t, FindASTFieldFor(file, object("Name", 5), posOf))
	})

	t.Run("a name the file does not declare matches nothing", func(t *testing.T) {
		assert.Nil(t, FindASTFieldFor(file, object("Absent", 4), posOf))
	})

	t.Run("no file, and no way to resolve a position, yield nothing", func(t *testing.T) {
		assert.Nil(t, FindASTFieldFor(nil, object("Name", 4), posOf))
		assert.Nil(t, FindASTFieldFor(file, object("Name", 4), nil))
		assert.Nil(t, FindASTFieldFor(file, types.NewVar(token.NoPos, nil, "Name", types.Typ[types.String]), posOf))
	})
}

// Assert at compile time that our typable fixture satisfies the interface.
var _ ifaces.SwaggerTypable = (*mocks.MockSwaggerTypable)(nil)
