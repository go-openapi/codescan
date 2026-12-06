// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package render

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/go-openapi/go-yaml"
	"github.com/go-openapi/spec"
)

// documentMode is the file mode a specification is created with.
const documentMode os.FileMode = 0o644

// Config holds the spec rendering settings.
type Config struct {
	CompactJSON bool
	WantsYAML   bool
	Output      string
	Stdout      io.Writer
}

// Spec marshals the specification document in the format asked for.
//
// The JSON rendering is produced either way: it is what YAML is derived from, and what -validate
// checks, so a caller reading the document and a caller validating it are looking at the same bytes.
func Spec(doc *spec.Swagger, cfg Config) (asJSON []byte, err error) {
	asJSON, err = marshalJSON(doc, cfg.CompactJSON)
	if err != nil {
		return nil, err
	}

	if !cfg.WantsYAML {
		if err = write(asJSON, cfg.Output, cfg.Stdout); err != nil {
			return nil, err
		}

		return asJSON, nil
	}

	rendered, err := marshalYAML(asJSON)
	if err != nil {
		return nil, err
	}

	if err = write(rendered, cfg.Output, cfg.Stdout); err != nil {
		return asJSON, err
	}

	return asJSON, nil
}

func marshalJSON(doc *spec.Swagger, compact bool) ([]byte, error) {
	if compact {
		return json.Marshal(doc)
	}

	return json.MarshalIndent(doc, "", "  ")
}

// marshalYAML converts the JSON rendering to YAML.
//
// The conversion reads the JSON text, not a Go value, so every vendor extension renders as it does in the JSON, and
// the keys keep the order the spec types declare.
func marshalYAML(asJSON []byte) ([]byte, error) {
	document, err := yaml.FromJSON(asJSON)
	if err != nil {
		return nil, fmt.Errorf("cannot re-read the document as YAML: %w", err)
	}

	return document, nil
}

// write puts the rendered document where -output says.
func write(rendered []byte, output string, stdout io.Writer) error {
	if output == "" || output == "-" {
		if stdout == nil {
			return nil
		}

		_, err := fmt.Fprintf(stdout, "%s\n", rendered)

		return err
	}

	if err := os.WriteFile(output, append(rendered, '\n'), documentMode); err != nil {
		return fmt.Errorf("cannot write %s: %w", output, err)
	}

	return nil
}
