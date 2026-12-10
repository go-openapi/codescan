// SPDX-License-Identifier: Apache-2.0

package inferrequired

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/docs/examples/internal/loadertest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func examplesRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
}

func scan(t *testing.T, inferRequired bool) *spec.Swagger {
	t.Helper()
	doc, err := codescan.Run(loadertest.Apply(&codescan.Options{
		WorkDir:       examplesRoot(t),
		Packages:      []string{"./shaping/inferrequired"},
		ScanModels:    true,
		InferRequired: inferRequired,
	}))
	require.NoError(t, err)
	require.NotNil(t, doc)
	return doc
}

// goldenDef marshals the Order definition and compares it to (or, under
// UPDATE_GOLDEN, rewrites) testdata/<feature>.json.
//
// Regenerate with: UPDATE_GOLDEN=1 go test ./...
func goldenDef(t *testing.T, doc *spec.Swagger, feature string) {
	t.Helper()
	schema, ok := doc.Definitions["Order"]
	require.True(t, ok, "Order definition missing")
	got, err := json.MarshalIndent(schema, "", "  ")
	require.NoError(t, err)
	got = append(got, '\n')

	golden := filepath.Join("testdata", feature+".json")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(golden, got, 0o600))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}

// TestInferRequired emits the before/after fragments and asserts the toggle:
// only id and lines become required.
func TestInferRequired(t *testing.T) {
	off := scan(t, false)
	on := scan(t, true)

	goldenDef(t, off, "off")
	goldenDef(t, on, "on")

	assert.Empty(t, off.Definitions["Order"].Required, "default: nothing is required")
	assert.ElementsMatch(t, []string{"id", "lines"}, on.Definitions["Order"].Required)
}
