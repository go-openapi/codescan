// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scanner"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/require"
)

const (
	firstRoot   = "example.org/api/first"
	secondRoot  = "example.org/api/second"
	sharedRoot  = "example.org/api/shared"
	missingRoot = "example.org/api/missing"
)

func batchOptions(t *testing.T) codescan.Options {
	dir := t.TempDir()
	for path, src := range map[string]string{
		"go.mod": "module example.org/api\n\ngo 1.26\n",
		"shared/model.go": `package shared
// swagger:model Shared
type Shared struct {
	Name string // swagger:strfmt date
}
`,
		"extra/api.go": `package extra
// swagger:route GET /extra extra getExtra
func Get(){}
`,
		"first/api.go": `package first
import (
	_ "example.org/api/extra"
	"example.org/api/shared"
)

// swagger:model First
type First struct { Data shared.Shared }

// swagger:parameters getFirst
type Params struct {
	// in: query
	Query string
}

// swagger:response firstResult
type Result struct {
	// in: body
	Body First
}

// swagger:route GET /first first getFirst
//
// Get first.
//
// Responses:
//   200: firstResult
func Get(){}

var _ int = "type error"
`,
		"second/api.go": `package second
import "example.org/api/shared"

// swagger:model Second
type Second struct { Data shared.Shared }

// swagger:route GET /second second getSecond
//
// Get second.
func Get(){}
`,
	} {
		file := filepath.Join(dir, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o700))
		require.NoError(t, os.WriteFile(file, []byte(src), 0o600))
	}
	return codescan.Options{WorkDir: dir, GOWORK: "off", Packages: []string{"./first", "./second"}, ScanModels: true}
}

func TestBatchIsolation(t *testing.T) {
	opts := batchOptions(t)
	type result struct {
		document    string
		diagnostics []codescan.Diagnostic
		origins     map[string]string
	}
	scan := func(run func(*codescan.Options) (*spec.Swagger, error), roots ...string) result {
		o := opts
		o.Packages = roots
		got := result{origins: make(map[string]string)}
		o.OnProvenance = func(p scanner.Provenance) { got.origins[p.Pointer] = p.Pos.String() }
		o.OnDiagnostic = func(d codescan.Diagnostic) {
			got.diagnostics = append(got.diagnostics, d)
		}
		doc, err := run(&o)
		require.NoError(t, err)
		raw, err := json.Marshal(doc)
		require.NoError(t, err)
		got.document = string(raw)

		require.Contains(t, doc.Definitions, "Shared")
		require.Contains(t, got.origins, "/definitions/Shared")
		if len(roots) == 1 {
			require.Len(t, doc.Definitions, 2)
			if roots[0] == firstRoot {
				require.Len(t, doc.Paths.Paths, 2)
				require.Contains(t, doc.Paths.Paths, "/extra")
				require.Len(t, doc.Paths.Paths["/first"].Get.Parameters, 1)
				require.Equal(t, "#/definitions/First", doc.Responses["firstResult"].Schema.Ref.String())
				require.Contains(t, doc.Definitions, "First")
				require.Len(t, got.diagnostics, 1)
				require.Equal(t, codescan.Code("scan.degraded-load"), got.diagnostics[0].Code)
			} else {
				require.Len(t, doc.Paths.Paths, 1)
				require.Contains(t, doc.Paths.Paths, "/second")
				require.Empty(t, doc.Responses)
				require.Contains(t, doc.Definitions, "Second")
				require.Empty(t, got.diagnostics)
			}
		}
		clear(doc.Definitions)
		clear(doc.Paths.Paths)
		return got
	}
	want := map[string]result{firstRoot: scan(codescan.Run, firstRoot), secondRoot: scan(codescan.Run, secondRoot)}
	for _, order := range [][]string{{firstRoot, secondRoot, firstRoot}, {secondRoot, firstRoot, secondRoot}} {
		opts.Packages = order[:2]
		batch, err := codescan.Load(&opts)
		require.NoError(t, err)
		roots := batch.Roots()
		require.ElementsMatch(t, opts.Packages, roots)
		roots[0] = "changed"
		require.ElementsMatch(t, opts.Packages, batch.Roots())
		for _, root := range order {
			require.Equal(t, want[root], scan(batch.Run, root))
		}
		require.Equal(t, scan(codescan.Run, opts.Packages...), scan(batch.Run, opts.Packages...))
	}
}

func TestBatchFilters(t *testing.T) {
	opts := batchOptions(t)
	opts.Packages = []string{"./..."}
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)
	require.Contains(t, batch.Roots(), sharedRoot)

	// A matched root can also be another root's dependency. ExcludeDeps
	// should still visit it when explicitly selected.
	opts.Packages = []string{firstRoot, secondRoot, sharedRoot}
	compare := func(o codescan.Options, paths ...string) {
		t.Helper()
		want, err := codescan.Run(&o)
		require.NoError(t, err)
		got, err := batch.Run(&o)
		require.NoError(t, err)
		require.Len(t, got.Paths.Paths, len(paths))
		for _, path := range paths {
			require.Contains(t, got.Paths.Paths, path)
		}
		require.Contains(t, got.Definitions, "Shared")
		require.Equal(t, want, got)
	}
	compare(opts, "/first", "/second", "/extra")
	opts.ExcludeDeps = true
	compare(opts, "/first", "/second")
	opts.ExcludeDeps = false
	opts.Exclude = []string{"/first$"}
	compare(opts, "/second", "/extra")
	opts.Exclude = nil
	opts.IncludeTags = []string{"first"}
	compare(opts, "/first")
	opts.IncludeTags = nil
	compare(opts, "/first", "/second", "/extra")
}

func TestBatchRootOrder(t *testing.T) {
	opts := batchOptions(t)
	for _, name := range []string{"first", "second", "shared"} {
		src := fmt.Sprintf("// Host: %s.example.org\n//\n// swagger:meta\npackage %s\n", name, name)
		if name == "shared" {
			src += `
// swagger:parameters getFirst
type Params struct {
	// in: query
	Limit int
}
`
		}
		require.NoError(t, os.WriteFile(filepath.Join(opts.WorkDir, name, "doc.go"), []byte(src), 0o600))
	}
	opts.Packages = []string{"./..."}
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)

	// go list visits selected dependencies before their importers, but
	// independent roots follow the order requested by this scan.
	for _, roots := range [][]string{
		{firstRoot, sharedRoot},
		{sharedRoot, firstRoot},
		{secondRoot, firstRoot, sharedRoot},
		{firstRoot, secondRoot, sharedRoot},
	} {
		opts.Packages = roots
		for _, excludeDeps := range []bool{false, true} {
			opts.ExcludeDeps = excludeDeps
			want, err := codescan.Run(&opts)
			require.NoError(t, err)
			got, err := batch.Run(&opts)
			require.NoError(t, err)
			require.NotEmpty(t, want.Host)
			require.Len(t, want.Paths.Paths["/first"].Get.Parameters, 2)
			require.Equal(t, want.Host, got.Host, "roots %v", roots)
			require.Equal(t, want, got, "roots %v", roots)
		}
	}
}

func TestBatchCallbackCannotEnableASTChanges(t *testing.T) {
	opts := batchOptions(t)
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)

	// A type error fires OnDiagnostic before indexing. A change to the
	// caller's options must not fold the trailing strfmt into Shared.Name.
	opts.Packages = []string{firstRoot}
	opts.OnDiagnostic = func(codescan.Diagnostic) { opts.AfterDeclComments = true }
	_, err = batch.Run(&opts)
	require.NoError(t, err)
	require.True(t, opts.AfterDeclComments)

	opts.AfterDeclComments = false
	opts.Packages = []string{secondRoot}
	got, err := batch.Run(&opts)
	require.NoError(t, err)
	want, err := codescan.Run(&opts)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestBatchCallbackCannotRedirectBuild(t *testing.T) {
	opts := batchOptions(t)
	require.NoError(t, os.WriteFile(filepath.Join(opts.WorkDir, "second", "bad.go"),
		[]byte("package second\nvar _ int = \"type error\"\n"), 0o600))
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)

	// The type error fires before the builder decides where to write and
	// whether to include Second, which no route references.
	current, next := new(spec.Swagger), new(spec.Swagger)
	opts.Packages = []string{secondRoot}
	opts.InputSpec = current
	opts.IncludeTags = []string{"second"}
	opts.OnDiagnostic = func(codescan.Diagnostic) {
		opts.InputSpec = next
		opts.ScanModels = false
		opts.IncludeTags[0] = "first"
	}
	doc, err := batch.Run(&opts)
	require.NoError(t, err)
	require.Same(t, next, opts.InputSpec)
	require.Same(t, current, doc)
	require.Contains(t, doc.Definitions, "Second")
	require.Contains(t, doc.Paths.Paths, "/second")
	require.Nil(t, next.Paths)
}

func TestBatchImportCycle(t *testing.T) {
	opts := batchOptions(t)
	const extraRoot = "example.org/api/extra"
	// first and extra form a cycle. Loading both can drop either edge.
	require.NoError(t, os.WriteFile(filepath.Join(opts.WorkDir, "extra", "cycle.go"),
		[]byte("package extra\nimport _ \"example.org/api/first\"\n"), 0o600))
	for _, order := range [][]string{{firstRoot, extraRoot, secondRoot}, {extraRoot, firstRoot, secondRoot}} {
		opts.Packages = order
		batch, err := codescan.Load(&opts)
		require.NoError(t, err)
		for _, path := range order[:2] {
			opts.Packages = []string{path}
			requireBatchLoadError(t, batch, opts, "import cycle")
		}
		opts.Packages = []string{secondRoot}
		doc, err := batch.Run(&opts)
		require.NoError(t, err)
		require.Contains(t, doc.Paths.Paths, "/second")
	}

	// A standalone scan can return a partial document when the cycle is
	// transitive. A batch must never reload or silently drop routes.
	require.NoError(t, os.WriteFile(filepath.Join(opts.WorkDir, "second", "dep.go"),
		[]byte("package second\nimport _ \"example.org/api/extra\"\n"), 0o600))
	opts.Packages = []string{secondRoot}
	for _, paths := range [][]string{{secondRoot}, {firstRoot, secondRoot}, {secondRoot, firstRoot}} {
		load := opts
		load.Packages = paths
		batch, err := codescan.Load(&load)
		require.NoError(t, err)
		requireBatchLoadError(t, batch, opts, "import cycle")
	}
}

func requireBatchLoadError(t *testing.T, batch *codescan.Batch, opts codescan.Options, message string) string {
	t.Helper()
	var diagnostics []codescan.Diagnostic
	opts.OnDiagnostic = func(d codescan.Diagnostic) { diagnostics = append(diagnostics, d) }
	doc, err := batch.Run(&opts)
	require.ErrorIs(t, err, codescan.ErrCodeScan)
	require.ErrorIs(t, err, scanner.ErrDegradedLoad)
	require.Nil(t, doc)
	require.Len(t, diagnostics, 1)
	require.Equal(t, codescan.Code("scan.degraded-load"), diagnostics[0].Code)
	require.Equal(t, codescan.SeverityError, diagnostics[0].Severity)
	require.Contains(t, diagnostics[0].Message, message)
	require.Contains(t, err.Error(), diagnostics[0].Message)
	return diagnostics[0].Message
}

func TestBatchMissingDependency(t *testing.T) {
	opts := batchOptions(t)
	require.NoError(t, os.WriteFile(filepath.Join(opts.WorkDir, "second", "dep.go"),
		[]byte("package second\nimport _ \"example.org/api/missing\"\n"), 0o600))
	opts.Packages = []string{secondRoot, missingRoot}
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)

	opts.Packages = []string{secondRoot}
	requireBatchLoadError(t, batch, opts, missingRoot)

	// A diagnostic for the missing root itself must not point into second.
	opts.Packages = []string{missingRoot}
	message := requireBatchLoadError(t, batch, opts, missingRoot)
	require.NotContains(t, message, "dep.go")
}

func TestBatchMalformedRoot(t *testing.T) {
	opts := batchOptions(t)
	// go/packages can shorten the malformed path to the name of the
	// existing second package. The two roots must remain distinguishable.
	dir := filepath.Join(opts.WorkDir, "second bad")
	require.NoError(t, os.Mkdir(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "api.go"), []byte("package bad\n"), 0o600))
	opts.Packages = []string{"./..."}
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)
	require.Contains(t, batch.Roots(), secondRoot)
	require.Contains(t, batch.Roots(), secondRoot+" bad")

	opts.Packages = []string{secondRoot}
	healthy, err := batch.Run(&opts)
	require.NoError(t, err)
	require.Contains(t, healthy.Paths.Paths, "/second")

	opts.Packages = []string{secondRoot + " bad"}
	requireBatchLoadError(t, batch, opts, secondRoot+" bad")
}

func TestBatchErrors(t *testing.T) {
	opts := batchOptions(t)
	opts.Packages = append(opts.Packages, missingRoot)
	var diagnostics []codescan.Code
	opts.OnDiagnostic = func(d codescan.Diagnostic) { diagnostics = append(diagnostics, d.Code) }
	batch, err := codescan.Load(&opts)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	opts.Packages = []string{missingRoot}
	doc, err := batch.Run(&opts)
	require.ErrorIs(t, err, codescan.ErrCodeScan)
	require.ErrorIs(t, err, scanner.ErrDegradedLoad)
	require.Nil(t, doc)
	require.Equal(t, []codescan.Code{"scan.degraded-load"}, diagnostics)

	opts.Packages = []string{secondRoot}
	_, err = batch.Run(nil)
	require.ErrorIs(t, err, codescan.ErrCodeScan)
	_, err = new(codescan.Batch).Run(&opts)
	require.ErrorIs(t, err, codescan.ErrCodeScan)
	for _, change := range []func(*codescan.Options){
		func(o *codescan.Options) { o.Packages = nil },
		func(o *codescan.Options) { o.Packages = []string{sharedRoot} },
		func(o *codescan.Options) { o.Packages = []string{firstRoot, firstRoot} },
		func(o *codescan.Options) { o.Packages = []string{"./..."} },
		func(o *codescan.Options) { o.WorkDir = "." },
		func(o *codescan.Options) { o.BuildTags = "other" },
		func(o *codescan.Options) { o.GOOS = "linux" },
		func(o *codescan.Options) { o.GOWORK = "" },
		func(o *codescan.Options) { o.CompiledDependencies = true },
		func(o *codescan.Options) { o.AfterDeclComments = true },
	} {
		bad := opts
		change(&bad)
		_, err = batch.Run(&bad)
		require.ErrorIs(t, err, codescan.ErrCodeScan)
	}
	diagnostics = nil
	doc, err = batch.Run(&opts)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	require.Contains(t, doc.Paths.Paths, "/second")
	opts.InputSpec = new(spec.Swagger)
	opts.InputSpec.Host = "example.org"
	opts.ExcludeTags = []string{"second"}
	filtered, err := batch.Run(&opts)
	require.NoError(t, err)
	require.Empty(t, filtered.Paths.Paths)
	require.Equal(t, "example.org", filtered.Host)
	require.Empty(t, doc.Host)
	require.Contains(t, doc.Paths.Paths, "/second")
	require.Equal(t, []codescan.Code{"scan.ignored-by-tag"}, diagnostics)
}

func TestBatchLoadErrors(t *testing.T) {
	dir := batchOptions(t).WorkDir
	require.NoError(t, os.Mkdir(filepath.Join(dir, "nothing"), 0o700))
	for _, opts := range []*codescan.Options{
		nil,
		{WorkDir: dir, GOWORK: "off", Packages: []string{"./second/api.go"}},
		{WorkDir: dir, GOWORK: "off", Packages: []string{"file=./second/api.go"}},
		{ToolchainFreeLoader: true},
		{FS: os.DirFS(".")},
		{StubStdlib: true},
		{ExportData: os.DirFS(".")},
		{CompiledDependencies: true},
		{AfterDeclComments: true},
		{WorkDir: filepath.Join(t.TempDir(), "missing")},
		{WorkDir: dir, GOWORK: "off", Packages: []string{"./nothing/..."}},
	} {
		_, err := codescan.Load(opts)
		require.ErrorIs(t, err, codescan.ErrCodeScan, "options: %+v", opts)
	}
}
