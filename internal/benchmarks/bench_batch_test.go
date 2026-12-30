// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package benchmarks_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/testify/v2/require"
)

// BenchmarkBatch times a complete set of independent documents, including
// the initial load on every iteration. Only fixture creation is untimed.
//
//	go test ./internal/benchmarks -run '^$' -bench '^BenchmarkBatch$' -benchmem -benchtime=1x -count=6
func BenchmarkBatch(b *testing.B) {
	const services = 5
	for _, count := range []int{1, services} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			opts := batchFixture(b, count)
			for _, mode := range []string{"CompiledDependencies", "Batch", "Run"} {
				b.Run(mode, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						scanDocuments(b, opts, mode)
					}
				})
			}
		})
	}
}

func scanDocuments(b *testing.B, opts *codescan.Options, mode string) {
	run := codescan.Run
	if mode == "Batch" {
		batch, err := codescan.Load(opts)
		require.NoError(b, err)
		run = batch.Run
	}
	for i, path := range opts.Packages {
		scan := *opts
		scan.Packages = []string{path}
		scan.CompiledDependencies = mode == "CompiledDependencies"
		doc, err := run(&scan)
		require.NoError(b, err)
		require.Len(b, doc.Paths.Paths, 1)
		require.Contains(b, doc.Paths.Paths, fmt.Sprintf("/items/%d", i))
		require.Contains(b, doc.Definitions, fmt.Sprintf("Item%d", i))
	}
}

// Each service owns a route and a model. All import the same package and
// transitively net/http, so the shared type-checking work is reproducible.
func batchFixture(b *testing.B, count int) *codescan.Options {
	dir := b.TempDir()
	write := func(name, src string) {
		file := filepath.Join(dir, name)
		require.NoError(b, os.MkdirAll(filepath.Dir(file), 0o700))
		require.NoError(b, os.WriteFile(file, []byte(src), 0o600))
	}
	write("go.mod", "module example.org/bench\n\ngo 1.26\n")
	write("shared/shared.go", `package shared
import "net/http"
type ID string
type Handler func(http.ResponseWriter, *http.Request)
`)
	opts := &codescan.Options{WorkDir: dir, GOWORK: "off", ScanModels: true}
	for i := range count {
		name := fmt.Sprintf("service%d", i)
		write(name+"/api.go", fmt.Sprintf(`package service
import "example.org/bench/shared"

// swagger:model Item%[1]d
type Item%[1]d struct { ID shared.ID }

// swagger:route GET /items/%[1]d items getItem%[1]d
//
// Get one item.
var Get shared.Handler
`, i))
		opts.Packages = append(opts.Packages, "example.org/bench/"+name)
	}
	return opts
}
