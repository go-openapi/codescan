// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"encoding/json"
	stderrors "errors"
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
	yamlerrors "github.com/go-openapi/go-yaml/errors"
	"github.com/go-openapi/go-yaml/parser"
)

// decodeOptions are the options every decode in this package runs with.
//
//   - [codec.AllowDuplicateMapKey] keeps the last value of a repeated key, as gopkg.in/yaml.v2 did and codescan
//     callers have relied on since. Two keys that differ only in type, such as 1 and "1", count as one repeat.
//   - [codec.UseStringKeys] reads every mapping key as text, so a generic value holds map[string]any and converts to
//     JSON as it is: "200:" under responses is the key "200".
//   - [parser.WithYAMLVersion] reads a body that names no version as YAML 1.1, as gopkg.in/yaml.v2 did: "0100" is 64,
//     "yes" and "on" are true, and a bare "<<" is a merge key. A body opened by "%YAML 1.2" resolves as 1.2.
//
// Under 1.1 the resolution applies to keys too: "y:" and "no:" are the keys "true" and "false". Quote such a key.
func decodeOptions() []codec.DecodeOption {
	return []codec.DecodeOption{
		codec.AllowDuplicateMapKey(),
		codec.UseStringKeys(),
		codec.WithParserOptions(parser.WithYAMLVersion(parser.YAML11)),
	}
}

// decodeYAMLBody parses body as YAML and decodes it into dst. dst may be a typed struct, a generic map, or *any.
//
// An empty body is a no-op: dst is left untouched and the error is nil.
func decodeYAMLBody(body []byte, dst any, opts ...codec.DecodeOption) error {
	if len(body) == 0 {
		return nil
	}

	if err := codec.Unmarshal(body, dst, append(decodeOptions(), opts...)...); err != nil {
		return wrapError(err)
	}

	return nil
}

// yamlToJSON decodes body as YAML and returns its JSON rendering.
//
// The decode keeps the last value of a repeated key. [codec.ToJSON] would convert without the intermediate value, but
// it keeps the first.
func yamlToJSON(body []byte, dst any) ([]byte, error) {
	if err := decodeYAMLBody(body, dst); err != nil {
		return nil, err
	}

	jsonValue, err := json.Marshal(dst)
	if err != nil {
		return nil, fmt.Errorf("yaml→json: %w", err)
	}

	return jsonValue, nil
}

// yamlError is a YAML error, prefixed with "yaml:".
//
// Its message holds the line and column, relative to the body, but not the source excerpt go-yaml adds to
// [yamlerrors.Error.Error]: the caller reports the position of the annotation that holds the body.
type yamlError struct {
	err *yamlerrors.Error
}

func (e *yamlError) Error() string { return "yaml: " + e.err.FormatError(false, false) }

func (e *yamlError) Unwrap() error { return e.err }

func wrapError(err error) error {
	if yerr, ok := stderrors.AsType[*yamlerrors.Error](err); ok {
		return &yamlError{err: yerr}
	}

	return fmt.Errorf("yaml: %w", err)
}
