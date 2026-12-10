// SPDX-License-Identifier: Apache-2.0

package validationtags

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

func scan(t *testing.T, validationTags []string) *spec.Swagger {
	t.Helper()
	doc, err := codescan.Run(loadertest.Apply(&codescan.Options{
		WorkDir:        examplesRoot(t),
		Packages:       []string{"./shaping/validationtags"},
		ScanModels:     true,
		ValidationTags: validationTags,
	}))
	require.NoError(t, err)
	require.NotNil(t, doc)
	return doc
}

// goldenDef marshals the Signup definition and compares it to (or, under
// UPDATE_GOLDEN, rewrites) testdata/<feature>.json.
//
// Regenerate with: UPDATE_GOLDEN=1 go test ./...
func goldenDef(t *testing.T, doc *spec.Swagger, feature string) {
	t.Helper()
	schema, ok := doc.Definitions["Signup"]
	require.True(t, ok, "Signup definition missing")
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

// TestValidationTags emits the before/after fragments and asserts the toggle.
func TestValidationTags(t *testing.T) {
	off := scan(t, nil)
	on := scan(t, []string{"binding"})

	goldenDef(t, off, "off")
	goldenDef(t, on, "on")

	assert.Empty(t, off.Definitions["Signup"].Required, "default: tags are not read")
	assert.ElementsMatch(t, []string{"email", "name"}, on.Definitions["Signup"].Required)

	props := on.Definitions["Signup"].Properties
	assert.Equal(t, "email", props["email"].Format)
	assert.Equal(t, []any{"free", "pro", "team"}, props["plan"].Enum)
	assert.Equal(t, int64(3), *props["nick"].MinLength, "the comment wins")
	assert.Equal(t, int64(16), *props["nick"].MaxLength)
}
