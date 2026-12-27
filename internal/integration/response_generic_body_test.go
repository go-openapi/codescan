// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestResponseGenericBody(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/response-generic-body/..."},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	t.Run("in: body selects the instantiated field", func(t *testing.T) {
		resp := doc.Responses["OrderResponse"]
		require.NotNil(t, resp.Schema)
		assert.NotContains(t, resp.Schema.Properties, "Body")
		assert.NotContains(t, resp.Schema.Properties, "RequestID")
		assert.Contains(t, resp.Headers, "RequestID")
		payload := resp.Schema.Properties["payload"]
		assert.Equal(t, "#/definitions/Order", payload.Ref.String())
	})

	t.Run("unannotated wrapper remains the body", func(t *testing.T) {
		resp := doc.Responses["OrderEnvelope"]
		require.NotNil(t, resp.Schema)
		assert.Empty(t, resp.Headers)
		body := resp.Schema.Properties["Body"]
		assert.Equal(t, "#/definitions/Order", body.Ref.String())
	})

	// The golden holds the whole document, including the instantiations of shapes.go: the type
	// parameter as the body itself, a type argument in a header, and a wrapper from another package.
	scantest.CompareOrDumpJSON(t, doc, "enhancements_response_generic_body.json")
}
