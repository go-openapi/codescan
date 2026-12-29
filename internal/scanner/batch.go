// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package scanner

import (
	"fmt"
	"go/token"
	"slices"
	"strconv"
	"strings"

	ownpackages "github.com/go-openapi/codescan/internal/packages"
	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"golang.org/x/tools/go/packages"
)

// Batch retains the type-checked roots and their imports, but no scan state.
type Batch struct {
	dir, tags string
	env       ownpackages.GoEnv
	paths     []string
	roots     map[string]*packages.Package
}

func checkBatchOptions(opts *Options) error {
	switch {
	case opts == nil:
		return fmt.Errorf("%w: missing batch options", ErrScanner)
	case opts.CompiledDependencies || opts.ToolchainFreeLoader || opts.FS != nil || opts.ExportData != nil || opts.StubStdlib:
		// Reading back export-only dependencies would change the next scan's index.
		return fmt.Errorf("%w: batch scans require the standard source loader", ErrScanner)
	case opts.AfterDeclComments:
		// TypeIndex.enrichStructFields rewrites field docs on the shared AST.
		return fmt.Errorf("%w: batch scans do not support AfterDeclComments", ErrScanner)
	}
	return nil
}

// LoadBatch defers package diagnostics until a scan selects the affected roots.
func LoadBatch(opts *Options) (*Batch, error) {
	if err := checkBatchOptions(opts); err != nil {
		return nil, err
	}
	for _, pattern := range opts.Packages {
		if strings.HasPrefix(pattern, "file=") {
			return nil, fmt.Errorf("%w: batch scans require package patterns, got %q", ErrScanner, pattern)
		}
	}
	pkgs, _, err := loadPackages(opts, make(map[string]string))
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, detectDegradedLoad(pkgs, opts)
	}

	b := &Batch{
		dir: opts.WorkDir, tags: opts.BuildTags, env: goEnv(opts),
		paths: make([]string, len(pkgs)),
		roots: make(map[string]*packages.Package, len(pkgs)),
	}
	for i, pkg := range pkgs {
		if pkg.PkgPath == "command-line-arguments" {
			return nil, fmt.Errorf("%w: batch scans do not support individual Go files", ErrScanner)
		}
		key := pkg.PkgPath
		if hasListError(pkg.Errors) {
			// PkgPath may truncate a malformed path at its first space
			// and collide with a healthy root. Keep the loader's full ID.
			key = pkg.ID
		}
		if _, exists := b.roots[key]; exists {
			return nil, fmt.Errorf("%w: ambiguous batch root %q", ErrScanner, key)
		}
		b.paths[i] = key
		b.roots[key] = pkg
	}
	return b, nil
}

func (b *Batch) Roots() []string {
	return slices.Clone(b.paths)
}

func (b *Batch) NewScanCtx(opts *Options) (*ScanCtx, error) {
	if err := checkBatchOptions(opts); err != nil {
		return nil, err
	}
	if opts.WorkDir != b.dir || opts.BuildTags != b.tags || goEnv(opts) != b.env {
		return nil, fmt.Errorf("%w: batch scan must use the same WorkDir, BuildTags and Go environment as Load", ErrScanner)
	}

	selected := make([]*packages.Package, len(opts.Packages))
	isRoot := make(map[*packages.Package]bool, len(selected))
	for i, path := range opts.Packages {
		pkg, ok := b.roots[path]
		if !ok {
			return nil, fmt.Errorf("%w: unknown batch root %q, use an exact key from Roots", ErrScanner, path)
		}
		if isRoot[pkg] {
			return nil, fmt.Errorf("%w: repeated batch root %q", ErrScanner, path)
		}
		selected[i] = pkg
		isRoot[pkg] = true
	}

	// A single healthy root needs neither ordering nor a check for
	// incomplete imports. IllTyped includes transitive dependencies.
	if len(selected) == 1 && !selected[0].IllTyped {
		return newScanCtx(opts, selected, nil, nil)
	}

	// go list -deps visits dependencies before their importers. Preserve
	// that order for metadata and parameters even with ExcludeDeps.
	ordered := make([]*packages.Package, 0, len(selected))
	for pkg := range packages.Postorder(selected) {
		if pkg.IllTyped {
			if err := checkBatchImports(pkg, opts); err != nil {
				return nil, err
			}
		}
		if isRoot[pkg] {
			ordered = append(ordered, pkg)
		}
	}
	return newScanCtx(opts, ordered, nil, nil)
}

// go/packages breaks cycles by dropping import edges. The package with
// the list error may then be unreachable from a selected root. Refuse to
// silently omit declarations from the missing part of the graph.
func checkBatchImports(pkg *packages.Package, opts *Options) error {
	fail := func(reason string) error {
		d := grammar.Errorf(token.Position{}, grammar.CodeDegradedLoad,
			"package %q could not be loaded: %s", pkg.ID, reason)
		if opts.OnDiagnostic != nil {
			opts.OnDiagnostic(d)
		}
		return fmt.Errorf("%w: %s", ErrDegradedLoad, d.Message)
	}
	if hasListError(pkg.Errors) {
		// The position may point to an importer outside this selection.
		return fail(firstListError(pkg.Errors).Msg)
	}
	for _, file := range pkg.Syntax {
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err == nil && path != "C" && pkg.Imports[path] == nil {
				return fail(fmt.Sprintf("missing import %q (possible import cycle)", path))
			}
		}
	}
	return nil
}
