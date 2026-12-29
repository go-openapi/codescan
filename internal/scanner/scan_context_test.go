// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

var classificationCtx *ScanCtx //nolint:gochecknoglobals // test package cache shared across test functions

func TestBatchSharesPackagesAndRebuildsIndex(t *testing.T) {
	opts := Options{Packages: []string{"./classify"}}
	batch, err := LoadBatch(&opts)
	require.NoError(t, err)
	opts.Packages = batch.Roots()

	first, err := batch.NewScanCtx(&opts)
	require.NoError(t, err)
	second, err := batch.NewScanCtx(&opts)
	require.NoError(t, err)
	require.Same(t, first.pkgs[0], second.pkgs[0])
	require.NotSame(t, first.app, second.app)
}

func TestApplication_LoadCode(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)
	require.NotNil(t, sctx)
	require.NotNil(t, sctx.app)
	require.Len(t, sctx.app.Models, 46)
	require.Len(t, sctx.app.Meta, 1)
	require.Len(t, sctx.app.Routes, 7)
	require.Empty(t, sctx.app.Operations)
	require.Len(t, sctx.app.Parameters, 10)
	require.Len(t, sctx.app.Responses, 11)
}

func TestScanCtx_OptionAccessors(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	// Default options: all false.
	assert.False(t, sctx.SkipExtensions())
	assert.False(t, sctx.DescWithRef())
	assert.False(t, sctx.SetXNullableForPointers())
	assert.False(t, sctx.TransparentAliases())
	assert.False(t, sctx.RefAliases())
}

func TestScanCtx_OptionAccessors_Enabled(t *testing.T) {
	sctx, err := NewScanCtx(&Options{
		Packages:                []string{"./goparsing/classification"},
		WorkDir:                 "../../testdata",
		SkipExtensions:          true,
		DescWithRef:             true,
		SetXNullableForPointers: true,
		TransparentAliases:      true,
		RefAliases:              true,
	})
	require.NoError(t, err)

	assert.True(t, sctx.SkipExtensions())
	assert.True(t, sctx.DescWithRef())
	assert.True(t, sctx.SetXNullableForPointers())
	assert.True(t, sctx.TransparentAliases())
	assert.True(t, sctx.RefAliases())
}

func TestScanCtx_Meta(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	var count int
	for range sctx.Meta() {
		count++
	}
	assert.EqualT(t, 1, count)
}

func TestScanCtx_Operations(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	var count int
	for range sctx.Operations() {
		count++
	}
	// The classification fixture has no operation annotations (only route annotations).
	assert.EqualT(t, 0, count)
}

func TestScanCtx_Routes(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	var count int
	for range sctx.Routes() {
		count++
	}
	assert.EqualT(t, 7, count)
}

func TestScanCtx_Responses(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	var count int
	for range sctx.Responses() {
		count++
	}
	assert.EqualT(t, 11, count)
}

func TestScanCtx_Parameters(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	var count int
	for range sctx.Parameters() {
		count++
	}
	assert.EqualT(t, 10, count)
}

func TestScanCtx_Models(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	var count int
	for range sctx.Models() {
		count++
	}
	assert.EqualT(t, 46, count)
}

func TestScanCtx_ExtraModels(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	// No extra models initially.
	assert.EqualT(t, 0, sctx.NumExtraModels())

	var count int
	for range sctx.ExtraModels() {
		count++
	}
	assert.EqualT(t, 0, count)
}

func TestScanCtx_NilApp(t *testing.T) {
	// Test all iterator/accessor methods when app is nil.
	sctx := &ScanCtx{}

	assert.Nil(t, sctx.Meta())
	assert.Nil(t, sctx.Operations())
	assert.Nil(t, sctx.Routes())
	assert.Nil(t, sctx.Responses())
	assert.Nil(t, sctx.Parameters())
	assert.Nil(t, sctx.Models())
	assert.Nil(t, sctx.ExtraModels())
	assert.EqualT(t, 0, sctx.NumExtraModels())
}

func TestScanCtx_PkgForPath(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	t.Run("known package", func(t *testing.T) {
		pkg, ok := sctx.PkgForPath("github.com/go-openapi/codescan/testdata/goparsing/classification/models")
		assert.True(t, ok)
		assert.NotNil(t, pkg)
		assert.EqualT(t, "models", pkg.Name)
	})

	t.Run("unknown package", func(t *testing.T) {
		_, ok := sctx.PkgForPath("github.com/nonexistent/package")
		assert.False(t, ok)
	})
}

func TestScanCtx_FindDecl(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	t.Run("finds existing type", func(t *testing.T) {
		decl, ok := sctx.FindDecl(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"User",
		)
		require.True(t, ok)
		assert.NotNil(t, decl)
		assert.EqualT(t, "User", decl.ident.Name)
		assert.NotNil(t, decl.pkg)
		assert.NotNil(t, decl.file)
		assert.NotNil(t, decl.spec)
	})

	t.Run("unknown package returns false", func(t *testing.T) {
		_, ok := sctx.FindDecl("github.com/nonexistent/package", "Foo")
		assert.False(t, ok)
	})

	t.Run("unknown type in known package returns false", func(t *testing.T) {
		_, ok := sctx.FindDecl(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"NonExistentType",
		)
		assert.False(t, ok)
	})
}

func TestScanCtx_FindModel(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	t.Run("finds model in Models map", func(t *testing.T) {
		decl, ok := sctx.FindModel(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"User",
		)
		require.True(t, ok)
		assert.NotNil(t, decl)
		assert.EqualT(t, "User", decl.ident.Name)
	})

	t.Run("finds type not in Models, adds to ExtraModels", func(t *testing.T) {
		// SimpleOne has no swagger:model annotation, but it exists as a type.
		beforeExtra := sctx.NumExtraModels()

		decl, ok := sctx.FindModel(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/operations",
			"SimpleOne",
		)
		require.True(t, ok)
		assert.NotNil(t, decl)
		assert.EqualT(t, "SimpleOne", decl.ident.Name)

		// Should have been added to ExtraModels.
		assert.True(t, sctx.NumExtraModels() > beforeExtra)
	})

	t.Run("type that does not exist returns false", func(t *testing.T) {
		_, ok := sctx.FindModel(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"NonExistentType",
		)
		assert.False(t, ok)
	})
}

func TestScanCtx_MoveExtraToModel(t *testing.T) {
	sctx, err := NewScanCtx(&Options{
		Packages: []string{
			"./goparsing/classification",
			"./goparsing/classification/models",
			"./goparsing/classification/operations",
		},
		WorkDir: "../../testdata",
	})
	require.NoError(t, err)

	// Find a type that will be added to ExtraModels.
	decl, ok := sctx.FindModel(
		"github.com/go-openapi/codescan/testdata/goparsing/classification/operations",
		"SimpleOne",
	)
	require.True(t, ok)

	numModels := len(sctx.app.Models)
	numExtras := sctx.NumExtraModels()
	require.True(t, numExtras > 0, "expected at least one extra model")

	// Move it to models.
	sctx.MoveExtraToModel(decl.ident)

	assert.EqualT(t, numModels+1, len(sctx.app.Models))
	assert.EqualT(t, numExtras-1, sctx.NumExtraModels())

	// Moving a non-existent key should be a no-op.
	sctx.MoveExtraToModel(ast.NewIdent("nonexistent"))
	assert.EqualT(t, numModels+1, len(sctx.app.Models))
}

func TestScanCtx_DeclForType(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	t.Run("named type", func(t *testing.T) {
		decl, ok := sctx.FindDecl(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"User",
		)
		require.True(t, ok)
		require.NotNil(t, decl.Type)

		found, ok := sctx.DeclForType(decl.Type)
		assert.True(t, ok)
		assert.EqualT(t, "User", found.ident.Name)
	})

	t.Run("pointer to named type", func(t *testing.T) {
		decl, ok := sctx.FindDecl(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"User",
		)
		require.True(t, ok)
		require.NotNil(t, decl.Type)

		// Wrap in a pointer type to test the *types.Pointer branch.
		ptrType := types.NewPointer(decl.Type)
		found, ok := sctx.DeclForType(ptrType)
		assert.True(t, ok)
		assert.EqualT(t, "User", found.ident.Name)
	})

	t.Run("basic type returns false", func(t *testing.T) {
		// types.Typ[types.Int] is a *types.Basic
		_, ok := sctx.DeclForType(types.Typ[types.Int])
		assert.False(t, ok)
	})

	t.Run("predeclared type returns false rather than panicking", func(t *testing.T) {
		// `error` is a *types.Named declared by the language, not by a package, so its object has a nil
		// Pkg() and there is no declaring source to find in any package graph. Reading the import path
		// off it unguarded is a nil dereference — which a response body field typed `error` used to be.
		errType := types.Universe.Lookup("error").Type()
		require.IsType(t, (*types.Named)(nil), errType)

		_, ok := sctx.DeclForType(errType)
		assert.False(t, ok)
	})
}

func TestScanCtx_DeclForType_Alias(t *testing.T) {
	// Load the spec fixture which has type aliases (Customer = User).
	sctx, err := NewScanCtx(&Options{
		Packages: []string{"./goparsing/spec"},
		WorkDir:  "../../testdata",
	})
	require.NoError(t, err)

	decl, ok := sctx.FindDecl(
		"github.com/go-openapi/codescan/testdata/goparsing/spec",
		"Customer",
	)
	require.True(t, ok)
	require.NotNil(t, decl.Alias, "Customer should be a type alias")

	found, ok := sctx.DeclForType(decl.Alias)
	assert.True(t, ok)
	assert.EqualT(t, "Customer", found.ident.Name)
}

func TestScanCtx_PkgForType(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	t.Run("named type returns package", func(t *testing.T) {
		decl, ok := sctx.FindDecl(
			"github.com/go-openapi/codescan/testdata/goparsing/classification/models",
			"User",
		)
		require.True(t, ok)
		require.NotNil(t, decl.Type)

		pkg, ok := sctx.PkgForType(decl.Type)
		assert.True(t, ok)
		assert.EqualT(t, "models", pkg.Name)
	})

	t.Run("basic type returns false", func(t *testing.T) {
		_, ok := sctx.PkgForType(types.Typ[types.String])
		assert.False(t, ok)
	})
}

func TestScanCtx_PkgForType_Alias(t *testing.T) {
	// Load the spec fixture which has type aliases (Customer = User).
	sctx, err := NewScanCtx(&Options{
		Packages: []string{"./goparsing/spec"},
		WorkDir:  "../../testdata",
	})
	require.NoError(t, err)

	decl, ok := sctx.FindDecl(
		"github.com/go-openapi/codescan/testdata/goparsing/spec",
		"Customer",
	)
	require.True(t, ok)
	require.NotNil(t, decl.Alias, "Customer should be a type alias")

	pkg, ok := sctx.PkgForType(decl.Alias)
	assert.True(t, ok)
	assert.EqualT(t, "spec", pkg.Name)
}

func TestScanCtx_FindComments(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)
	pkg, ok := sctx.PkgForPath("github.com/go-openapi/codescan/testdata/goparsing/classification/models")
	require.True(t, ok)

	t.Run("finds comments for existing type", func(t *testing.T) {
		comments, ok := sctx.FindComments(pkg, "User")
		assert.True(t, ok)
		assert.NotNil(t, comments)
	})

	t.Run("returns false for unknown type", func(t *testing.T) {
		_, ok := sctx.FindComments(pkg, "NonExistent")
		assert.False(t, ok)
	})
}

func TestScanCtx_FindEnumValues(t *testing.T) {
	// Load the petstore fixture which has enum types.
	sctx, err := NewScanCtx(&Options{
		Packages: []string{"./goparsing/petstore/enums"},
		WorkDir:  "../../testdata",
	})
	require.NoError(t, err)

	pkg, ok := sctx.PkgForPath("github.com/go-openapi/codescan/testdata/goparsing/petstore/enums")
	require.True(t, ok)

	t.Run("finds enum values for Status type", func(t *testing.T) {
		members := sctx.FindEnumValues(pkg, "Status")
		require.Len(t, members, 3)

		assert.Equal(t, []any{"available", "pending", "sold"}, memberValues(members))
		for _, member := range members {
			assert.NotEmpty(t, member.Name)
			assert.True(t, member.Pos.IsValid())
		}
	})

	t.Run("finds enum values for Priority type with doc comments", func(t *testing.T) {
		members := sctx.FindEnumValues(pkg, "Priority")
		require.Len(t, members, 2)

		assert.Equal(t, []any{int64(1), int64(2)}, memberValues(members))
		assert.EqualT(t, "PriorityLow", members[0].Name)
		assert.EqualT(t, "low priority\nitems are handled last", members[0].Comment)
	})

	t.Run("non-matching enum name returns empty", func(t *testing.T) {
		assert.Empty(t, sctx.FindEnumValues(pkg, "NonExistentEnum"))
	})
}

func TestScanCtx_FindEnumValues_NoConsts(t *testing.T) {
	sctx := loadClassificationPkgsCtx(t)

	// Use a package that has types but no related const enums.
	pkg, ok := sctx.PkgForPath("github.com/go-openapi/codescan/testdata/goparsing/classification/models")
	require.True(t, ok)

	assert.Empty(t, sctx.FindEnumValues(pkg, "User"))
}

func memberValues(members []EnumMember) []any {
	values := make([]any, 0, len(members))
	for _, member := range members {
		values = append(values, member.Value)
	}

	return values
}

func TestNewScanCtx_WithBuildTags(t *testing.T) {
	sctx, err := NewScanCtx(&Options{
		Packages:  []string{"./goparsing/classification"},
		WorkDir:   "../../testdata",
		BuildTags: "integration",
	})
	require.NoError(t, err)
	require.NotNil(t, sctx)
}

func TestNewScanCtx_InvalidPackage(t *testing.T) {
	// A package that cannot be loaded at all (here: a nonexistent package, which packages.Load reports
	// as a ListError embedded on a placeholder package) must fail loud — an Error-severity
	// scan.degraded-load diagnostic plus an aborting error — instead of silently producing an
	// incomplete spec (go-swagger#2874).
	var diags []grammar.Diagnostic
	sctx, err := NewScanCtx(&Options{
		Packages:     []string{"./nonexistent"},
		WorkDir:      "../../testdata",
		OnDiagnostic: func(d grammar.Diagnostic) { diags = append(diags, d) },
	})
	require.Error(t, err)
	require.ErrorIs(t, err, ErrDegradedLoad)
	require.Nil(t, sctx)

	require.NotEmpty(t, diags, "a degraded load must surface a diagnostic")
	var degraded int
	for _, d := range diags {
		if d.Code == grammar.CodeDegradedLoad {
			degraded++
			assert.Equal(t, grammar.SeverityError, d.Severity)
			assert.Contains(t, d.Message, "could not be loaded")
		}
	}
	assert.Positive(t, degraded, "expected at least one scan.degraded-load diagnostic")
}

// TestNewScanCtx_PartialLoad_WarnsAndContinues locks the refinement of §8.2: a package that does
// not fully type-check but whose type information remains usable (go/packages type-checks
// best-effort) is a Warning, not an abort — a single non-building package must not sink a whole
// `./...` scan (#2874).
func TestNewScanCtx_PartialLoad_WarnsAndContinues(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	write("go.mod", "module probe\n\ngo 1.21\n")
	// Gadget type-checks fine; the trailing bad declaration produces a TypeError on the package
	// without erasing its type information.
	write("api.go", "package probe\n\n"+
		"// Gadget is a model.\n//\n// swagger:model\n"+
		"type Gadget struct {\n\tName string `json:\"name\"`\n}\n\n"+
		"var _ int = \"not an int\"\n")

	var diags []grammar.Diagnostic
	sctx, err := NewScanCtx(&Options{
		Packages:     []string{"./..."},
		WorkDir:      dir,
		ScanModels:   true,
		OnDiagnostic: func(d grammar.Diagnostic) { diags = append(diags, d) },
	})
	require.NoError(t, err, "a partial (error-tolerant) load must not abort the scan")
	require.NotNil(t, sctx)

	var warned int
	for _, d := range diags {
		if d.Code == grammar.CodeDegradedLoad {
			warned++
			assert.Equal(t, grammar.SeverityWarning, d.Severity)
			assert.Contains(t, d.Message, "did not fully type-check")
		}
	}
	assert.Positive(t, warned, "a partial load must surface a Warning, not abort")
}

// TestNewScanCtx_NonBuildingCode_FallsBackToSource pins what keeps #2874 fixed now that dependency
// types come from compiled export data by default.
//
// That default means `go list -export`, which BUILDS the packages it is asked about. A scanned
// package that does not compile therefore comes back as one that could not be loaded at all — a
// ListError, which aborts — where an ordinary load reports a type error on a package whose
// definitions are still perfectly usable.
//
// So the load is retried from source, and the retry is what the previous test observes succeeding.
// Here it is named: the fallback announces itself, and the scan reaches the same place it always did.
func TestNewScanCtx_NonBuildingCode_FallsBackToSource(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module probe\n\ngo 1.21\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "api.go"), []byte("package probe\n\n"+
		"// Gadget is a model.\n//\n// swagger:model\n"+
		"type Gadget struct {\n\tName string `json:\"name\"`\n}\n\n"+
		"var _ int = \"not an int\"\n"), 0o600))

	scan := func(compiled bool) []grammar.Diagnostic {
		var diags []grammar.Diagnostic
		sctx, err := NewScanCtx(&Options{
			Packages:             []string{"./..."},
			WorkDir:              dir,
			ScanModels:           true,
			CompiledDependencies: compiled,
			OnDiagnostic:         func(d grammar.Diagnostic) { diags = append(diags, d) },
		})
		require.NoError(t, err)
		require.NotNil(t, sctx)

		return diags
	}

	fellBack := func(diags []grammar.Diagnostic) int {
		var n int
		for _, d := range diags {
			if d.Code == grammar.CodeCompiledDependencies {
				n++
				assert.Equal(t, grammar.SeverityHint, d.Severity)
				assert.Contains(t, d.Message, "needs the scanned code to build")
			}
		}

		return n
	}

	assert.Equal(t, 1, fellBack(scan(true)),
		"the compiled load could not build this tree, so it was abandoned and said so")

	assert.Zero(t, fellBack(scan(false)),
		"the default never attempts the compiled load, so there is nothing to fall back from")
}

// TestSameSourceFile covers the comparison that joins a position out of compiled export data to the
// syntax parsed beside it.
//
// The two names come from different places — the compiler wrote one into export data, `go list`
// handed us the other — and they are not spelled alike. Comparing them whole passed everywhere the
// two happened to agree and failed on Windows, where a cross-package promoted field then vanished
// from the spec with no diagnostic: go-swagger#2417's fixture lost "hue" again.
//
// The Windows shapes are the point of this test, so they are asserted from any host.
func TestSameSourceFile(t *testing.T) {
	t.Parallel()

	same := map[string][2]string{
		"identical": {"/src/color/color.go", "/src/color/color.go"},
		"separator": {`D:\a\codescan\color\color.go`, "D:/a/codescan/color/color.go"},
		"drive-letter case": {
			`D:\a\codescan\color\color.go`, `d:\a\codescan\color\color.go`,
		},
		"absolute against relative": {"/src/color/color.go", "color/color.go"},
		"bare name":                 {"/src/color/color.go", "color.go"},
	}
	for name, pair := range same {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.True(t, sameSourceFile(pair[0], pair[1]), "%q vs %q", pair[0], pair[1])
		})
	}

	// Base names stay unique inside a package, since Go keeps every file of one in a single directory.
	// So two different base names are two different files, whatever the directories say.
	t.Run("different files do not match", func(t *testing.T) {
		t.Parallel()
		assert.False(t, sameSourceFile("/src/color/color.go", "/src/color/shade.go"))
		assert.False(t, sameSourceFile(`D:\a\color\color.go`, `D:\a\color\shade.go`))
	})
}

func TestScanCtx_findEnumMembers_EdgeCases(t *testing.T) {
	sctx := &ScanCtx{}
	group := &ast.GenDecl{Tok: token.CONST, Lparen: 1}

	t.Run("non-ValueSpec returns nil", func(t *testing.T) {
		spec := &ast.ImportSpec{Path: &ast.BasicLit{Value: `"fmt"`}}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with nil Type returns nil", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("X")},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with selector type returns nil", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("X")},
			Type:  &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("Type")},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with non-matching enum name returns nil", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names:  []*ast.Ident{ast.NewIdent("X")},
			Type:   ast.NewIdent("Bar"),
			Values: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "1"}},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with no values returns nil", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("X")},
			Type:  ast.NewIdent("Foo"),
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with non-BasicLit value skips that position", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names:  []*ast.Ident{ast.NewIdent("X")},
			Type:   ast.NewIdent("Foo"),
			Values: []ast.Expr{ast.NewIdent("someFunc")},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with signed numeric values keeps the sign", func(t *testing.T) {
		// go-swagger#3412: `X Foo = -1` is a unary expression, not a BasicLit, and used to be skipped.
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("X"), ast.NewIdent("Y"), ast.NewIdent("Z")},
			Type:  ast.NewIdent("Foo"),
			Values: []ast.Expr{
				&ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.INT, Value: "1"}},
				&ast.UnaryExpr{Op: token.ADD, X: &ast.BasicLit{Kind: token.INT, Value: "2"}},
				&ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.FLOAT, Value: "0.5"}},
			},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Equal(t, []any{int64(-1), int64(2), -0.5}, memberValues(members))
	})

	t.Run("ValueSpec with a non-numeric unary value skips that position", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("X"), ast.NewIdent("Y")},
			Type:  ast.NewIdent("Foo"),
			Values: []ast.Expr{
				// Neither is legal Go for a constant of a basic type; the guard keeps a malformed AST
				// from producing a null enum member.
				&ast.UnaryExpr{Op: token.NOT, X: &ast.BasicLit{Kind: token.INT, Value: "1"}},
				&ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.STRING, Value: `"a"`}},
			},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with non-decimal integer values resolves the base", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("X"), ast.NewIdent("Y"), ast.NewIdent("Z")},
			Type:  ast.NewIdent("Foo"),
			Values: []ast.Expr{
				&ast.BasicLit{Kind: token.INT, Value: "0x2a"},
				&ast.BasicLit{Kind: token.INT, Value: "0b101010"},
				&ast.BasicLit{Kind: token.INT, Value: "1_000"},
			},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Equal(t, []any{int64(42), int64(42), int64(1000)}, memberValues(members))
	})

	t.Run("ValueSpec with names/values parity mismatch returns nil", func(t *testing.T) {
		// The Go compiler forbids this, but we guard defensively so a malformed AST (e.g. from tests)
		// doesn't panic on index access.
		spec := &ast.ValueSpec{
			Names:  []*ast.Ident{ast.NewIdent("A"), ast.NewIdent("B")},
			Type:   ast.NewIdent("Foo"),
			Values: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "42"}},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Empty(t, members)
	})

	t.Run("ValueSpec with multi-name pair emits one row per name/value", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("A"), ast.NewIdent("B")},
			Type:  ast.NewIdent("Foo"),
			Values: []ast.Expr{
				&ast.BasicLit{Kind: token.STRING, Value: `"a"`},
				&ast.BasicLit{Kind: token.STRING, Value: `"b"`},
			},
			Doc: &ast.CommentGroup{
				List: []*ast.Comment{{Text: "// shared doc"}},
			},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Equal(t, []EnumMember{
			{Value: "a", Name: "A", Comment: "shared doc"},
			{Value: "b", Name: "B", Comment: "shared doc"},
		}, members)
	})

	t.Run("a blank constant is not a member", func(t *testing.T) {
		spec := &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent("_"), ast.NewIdent("B")},
			Type:  ast.NewIdent("Foo"),
			Values: []ast.Expr{
				&ast.BasicLit{Kind: token.INT, Value: "0"},
				&ast.BasicLit{Kind: token.INT, Value: "1"},
			},
		}
		members := sctx.findEnumMembers(nil, group, spec, "Foo")
		assert.Equal(t, []EnumMember{{Value: int64(1), Name: "B"}}, members)
	})
}

func TestEnumMemberComment(t *testing.T) {
	const source = `package p

// Group doc.
const (
	// A has a doc comment.
	//
	// On two paragraphs.
	A = 1 // unused trailing comment

	B = 2 // B has a trailing comment.

	C = 3

	//nolint:revive // a directive is not a comment
	D = 4 // D has a directive.

	/* E has a block comment. */
	E = 5
)

// F is alone.
const F = 6
`
	expected := map[string]string{
		"A": "A has a doc comment.\n\nOn two paragraphs.",
		"B": "B has a trailing comment.",
		"C": "",
		"D": "D has a directive.",
		"E": "E has a block comment.",
		"F": "F is alone.",
	}

	file, err := parser.ParseFile(token.NewFileSet(), "p.go", source, parser.ParseComments)
	require.NoError(t, err)

	actual := make(map[string]string, len(expected))
	for _, d := range file.Decls {
		decl, ok := d.(*ast.GenDecl)
		require.True(t, ok)
		for _, spec := range decl.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			require.True(t, ok)
			actual[vs.Names[0].Name] = enumMemberComment(decl, vs)
		}
	}
	assert.Equal(t, expected, actual)
}

func TestSliceToSet(t *testing.T) {
	t.Run("empty slice produces empty map", func(t *testing.T) {
		result := sliceToSet(nil)
		assert.EqualT(t, 0, len(result))
	})

	t.Run("populates map correctly", func(t *testing.T) {
		result := sliceToSet([]string{"a", "b", "c"})
		assert.EqualT(t, 3, len(result))
		assert.True(t, result["a"])
		assert.True(t, result["b"])
		assert.True(t, result["c"])
	})

	t.Run("deduplicates entries", func(t *testing.T) {
		result := sliceToSet([]string{"x", "x", "y"})
		assert.EqualT(t, 2, len(result))
	})
}

func loadClassificationPkgsCtx(t *testing.T) *ScanCtx {
	t.Helper()

	if classificationCtx != nil {
		return classificationCtx
	}

	sctx, err := NewScanCtx(&Options{
		Packages: []string{
			"./goparsing/classification",
			"./goparsing/classification/models",
			"./goparsing/classification/operations",
		},
		WorkDir: "../../testdata",
	})
	require.NoError(t, err)
	classificationCtx = sctx

	return classificationCtx
}
