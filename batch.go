// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package codescan

import (
	"fmt"
	"slices"

	"github.com/go-openapi/codescan/internal/scanner"
	"github.com/go-openapi/spec"
)

// Batch holds a type-checked package graph for independent scans. Create one
// with [Load]. Run scans sequentially. Concurrent use is unsupported.
//
// Keep the source tree, working directory and build environment unchanged
// until the last scan. Drop the batch to let Go reclaim the graph.
type Batch struct {
	graph *scanner.Batch
}

// Load resolves the package patterns in opts.Packages once for a [Batch].
// Use package paths or patterns such as ./... instead of individual Go
// files or file= queries. Load fails if no packages match or the loader
// fails. [Batch.Run] reports package errors only for the selected graph.
//
// Load and [Batch.Run] require the standard source loader. Both reject
// CompiledDependencies, ToolchainFreeLoader, FS, StubStdlib, ExportData and
// AfterDeclComments. Use [Run] for those options.
//
// To build a separate document for each matched package:
//
//	opts := codescan.Options{Packages: []string{"./services/..."}, BuildTags: "api"}
//	batch, err := codescan.Load(&opts)
//	if err != nil {
//		return err
//	}
//	for _, path := range batch.Roots() {
//		scan := opts
//		scan.Packages = []string{path}
//		scan.ScanModels = true
//		doc, err := batch.Run(&scan)
//		if err != nil {
//			return err
//		}
//		if err := save(path, doc); err != nil {
//			return err
//		}
//	}
func Load(opts *Options) (_ *Batch, err error) {
	defer recoverScan(opts, &err)

	graph, err := scanner.LoadBatch(opts)
	if err != nil {
		return nil, fmt.Errorf("could not load batch: %w: %w", err, ErrCodeScan)
	}
	return &Batch{graph: graph}, nil
}

// Roots returns a copy of the root keys matched by [Load], in loader order.
// Each key is the package path or, for a root with a go list error, the
// loader's package ID. Pass keys unchanged to [Batch.Run].
// A dependency is selectable only if a pattern also matched it as a root.
func (b *Batch) Roots() []string {
	if b == nil || b.graph == nil {
		return nil
	}
	return b.graph.Roots()
}

// Run builds one independent document without loading packages again.
// Set opts.Packages to one or more distinct keys from [Batch.Roots].
// WorkDir, BuildTags and all GO* fields must match [Load]. Package filters,
// annotation tags and callbacks may differ between scans.
//
// As with [Run], a type error in a root with usable type information
// produces a warning. If a selected root or dependency failed to load,
// or an import cycle left the graph incomplete, Run reports an error
// even when a separate [Run] could produce a partial document.
//
// Run snapshots the options before invoking callbacks. Supply a separate
// InputSpec per document because the builder updates it in place.
func (b *Batch) Run(opts *Options) (*spec.Swagger, error) {
	if b == nil || b.graph == nil {
		return nil, fmt.Errorf("uninitialized batch: %w", ErrCodeScan)
	}
	return run(batchOptions(opts), b.graph.NewScanCtx)
}

// A diagnostic can fire before indexing. Keep both the scanner and the
// builder on the original settings even if the callback prepares another scan.
func batchOptions(opts *Options) *Options {
	if opts == nil {
		return nil
	}
	scan := *opts
	scan.Packages = slices.Clone(opts.Packages)
	scan.Include = slices.Clone(opts.Include)
	scan.Exclude = slices.Clone(opts.Exclude)
	scan.IncludeTags = slices.Clone(opts.IncludeTags)
	scan.ExcludeTags = slices.Clone(opts.ExcludeTags)
	scan.NameFromTags = slices.Clone(opts.NameFromTags)
	scan.ValidationTags = slices.Clone(opts.ValidationTags)
	return &scan
}
