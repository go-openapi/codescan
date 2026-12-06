// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"testing"
)

// decodeYAMLBody is exercised end-to-end via Parse / ParseInto / TypedExtensions tests (yaml_test.go); these tests
// pin its handling of repeated keys directly.

func TestDecodeFlatMappingFirstWins(t *testing.T) {
	body := []byte("type: apiKey\nname: KEY\ntype: oauth2\n")
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got["type"] != "apiKey" {
		t.Errorf("type: want apiKey (first-wins), got %v", got["type"])
	}
	if got["name"] != "KEY" {
		t.Errorf("name: want KEY, got %v", got["name"])
	}
	if len(got) != 2 {
		t.Errorf("want 2 surviving keys, got %d: %v", len(got), got)
	}
}

func TestDecodeNestedMapping(t *testing.T) {
	// duplicate type/in inside a nested SecurityDefinitions entry, plus a duplicate top-level scheme
	// name so we exercise both depths.
	body := []byte(`SecurityDefinitions:
  api_key:
    type: apiKey
    name: KEY
    type: apiKey
    in: header
  oauth2:
    type: oauth2
    in: header
`)
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	sd, ok := got["SecurityDefinitions"].(map[string]any)
	if !ok {
		t.Fatalf("SecurityDefinitions: want map[string]any, got %T", got["SecurityDefinitions"])
	}
	api, ok := sd["api_key"].(map[string]any)
	if !ok {
		t.Fatalf("api_key: want map[string]any, got %T", sd["api_key"])
	}
	if api["type"] != "apiKey" {
		t.Errorf("api_key.type: want apiKey, got %v", api["type"])
	}
	if api["in"] != "header" {
		t.Errorf("api_key.in: want header, got %v", api["in"])
	}
	if len(api) != 3 {
		t.Errorf("api_key: want 3 surviving keys (type,name,in), got %d: %v", len(api), api)
	}
}

func TestDecodeInsideSequenceElements(t *testing.T) {
	// A repeated key under a sequence entry also keeps its first value.
	body := []byte(`items:
  - id: 1
    name: first
    id: 2
  - id: 3
    name: second
`)
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	items, ok := got["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("items: want []any of len 2, got %T (len=%d)", got["items"], len(items))
	}
	first, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("items[0]: want map[string]any, got %T", items[0])
	}
	if first["id"] != float64(1) { // first-wins; a number unmarshals as a float64
		t.Errorf("items[0].id: want 1 (first-wins), got %v", first["id"])
	}
	if first["name"] != "first" {
		t.Errorf("items[0].name: want first, got %v", first["name"])
	}
}

func TestDecodeDeeplyNested(t *testing.T) {
	body := []byte(`a:
  b:
    c:
      key: v1
      key: v2
      key: v3
`)
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	a, ok := got["a"].(map[string]any)
	if !ok {
		t.Fatalf("a: want map[string]any, got %T", got["a"])
	}
	b, ok := a["b"].(map[string]any)
	if !ok {
		t.Fatalf("a.b: want map[string]any, got %T", a["b"])
	}
	c, ok := b["c"].(map[string]any)
	if !ok {
		t.Fatalf("a.b.c: want map[string]any, got %T", b["c"])
	}
	if c["key"] != "v1" {
		t.Errorf("deeply nested key: want v1 (first-wins), got %v", c["key"])
	}
	if len(c) != 1 {
		t.Errorf("c: want 1 surviving key, got %d", len(c))
	}
}

func TestDecodeNoDuplicatesIsIdempotent(t *testing.T) {
	// A mapping without repeats decodes as written. A number unmarshals as a float64.
	body := []byte("alpha: 1\nbeta: 2\ngamma: 3\n")
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 3 || got["alpha"] != float64(1) || got["beta"] != float64(2) || got["gamma"] != float64(3) {
		t.Errorf("unexpected: %v", got)
	}
}

func TestDecodeEmptyBodyNoop(t *testing.T) {
	var got map[string]any
	if err := decodeYAMLBody(nil, &got); err != nil {
		t.Errorf("nil body: unexpected error: %v", err)
	}
	if err := decodeYAMLBody([]byte(""), &got); err != nil {
		t.Errorf("empty body: unexpected error: %v", err)
	}
}

func TestDecodeScalarOnlyBody(t *testing.T) {
	body := []byte("just-a-scalar\n")
	var got any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got != "just-a-scalar" {
		t.Errorf("scalar: got %v want just-a-scalar", got)
	}
}

func TestDecodeIntoTypedStruct(t *testing.T) {
	// ParseInto-style target: a repeated field keeps its first value instead of failing the decode.
	type sec struct {
		Type string `yaml:"type"`
		Name string `yaml:"name"`
		In   string `yaml:"in"`
	}
	body := []byte("type: apiKey\nname: KEY\ntype: apiKey\nin: header\n")
	var got sec
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got != (sec{Type: "apiKey", Name: "KEY", In: "header"}) {
		t.Errorf("typed decode: got %+v", got)
	}
}

func TestDecodeKeysOfDistinctTypesShareAName(t *testing.T) {
	// The string "1" and the integer 1 are distinct YAML keys, but they write one JSON member name. Keys are read as
	// text, so the pair is a repeat and the first value wins.
	body := []byte(`"1": quoted
1: unquoted
`)
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("want 1 surviving key, got %d: %v", len(got), got)
	}
	for _, v := range got {
		if v != "quoted" {
			t.Errorf("surviving value: want quoted (first-wins), got %v", v)
		}
	}
}

func TestDecodeResolvesYAML11(t *testing.T) {
	// A body that names no version reads as YAML 1.1, as it did under gopkg.in/yaml.v2.
	body := []byte("octal: 0100\nunderscore: 1_000\nyes: yes\noff: off\nsexagesimal: 1:30\nquoted: \"yes\"\n")
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := map[string]any{
		"octal":       float64(64),
		"underscore":  float64(1000),
		"true":        true, // the key "yes" resolves too
		"false":       false,
		"sexagesimal": float64(90),
		"quoted":      "yes",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: want %v (%T), got %v (%T)", k, w, w, got[k], got[k])
		}
	}
	if len(got) != len(want) {
		t.Errorf("want %d keys, got %d: %v", len(want), len(got), got)
	}
}

func TestDecodeMergesABareMergeKey(t *testing.T) {
	body := []byte("base: &b {a: 1, b: 2}\nderived:\n  <<: *b\n  b: 3\n")
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	derived, ok := got["derived"].(map[string]any)
	if !ok {
		t.Fatalf("derived: want map[string]any, got %T", got["derived"])
	}
	if derived["a"] != float64(1) || derived["b"] != float64(3) || len(derived) != 2 {
		t.Errorf("derived: want {a: 1, b: 3}, got %v", derived)
	}
}

func TestDecodeHonoursAYAML12Directive(t *testing.T) {
	// "%YAML 1.2" opts one body out of the 1.1 resolution.
	body := []byte("%YAML 1.2\n---\noctal: 0100\nyes: yes\n")
	var got map[string]any
	if err := decodeYAMLBody(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got["octal"] != float64(100) || got["yes"] != "yes" {
		t.Errorf("want {octal: 100, yes: yes}, got %v", got)
	}
}
