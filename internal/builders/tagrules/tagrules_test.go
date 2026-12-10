// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package tagrules

import (
	"go/token"
	"go/types"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codescan/internal/parsers/grammar"
	"github.com/go-openapi/codescan/internal/parsers/validatetag"
	oaispec "github.com/go-openapi/spec"
)

func notAnnotated(types.Type) bool { return false }

// applySchema parses tag, applies it to ps as a schema property of Go type t, and returns the
// diagnostics.
func applySchema(t *testing.T, tag string, goType types.Type, ps *oaispec.Schema, locked bool) []grammar.Diagnostic {
	t.Helper()
	spec, err := validatetag.Parse(tag)
	require.NoError(t, err)

	var diags []grammar.Diagnostic
	Apply(spec, "binding", goType, SchemaTarget(ps, goType, locked, notAnnotated), token.Position{},
		func(d grammar.Diagnostic) { diags = append(diags, d) })

	return diags
}

func codes(diags []grammar.Diagnostic) []grammar.Code {
	out := make([]grammar.Code, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}

func TestApply_Sizes(t *testing.T) {
	t.Run("string lengths", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "")
		require.Empty(t, applySchema(t, "min=2,max=5", types.Typ[types.String], ps, false))
		assert.Equal(t, new(int64(2)), ps.MinLength)
		assert.Equal(t, new(int64(5)), ps.MaxLength)
	})

	t.Run("strict string lengths move by one", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "")
		require.Empty(t, applySchema(t, "gt=2,lt=5", types.Typ[types.String], ps, false))
		assert.Equal(t, new(int64(3)), ps.MinLength)
		assert.Equal(t, new(int64(4)), ps.MaxLength)
	})

	t.Run("len sets both string bounds", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "")
		require.Empty(t, applySchema(t, "len=4", types.Typ[types.String], ps, false))
		assert.Equal(t, new(int64(4)), ps.MinLength)
		assert.Equal(t, new(int64(4)), ps.MaxLength)
	})

	t.Run("number bounds", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("integer", "int64")
		require.Empty(t, applySchema(t, "gte=1,lt=10", types.Typ[types.Int], ps, false))
		assert.Equal(t, new(float64(1)), ps.Minimum)
		assert.False(t, ps.ExclusiveMinimum)
		assert.Equal(t, new(float64(10)), ps.Maximum)
		assert.True(t, ps.ExclusiveMaximum)
	})

	t.Run("strict number bounds are exclusive", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("number", "double")
		require.Empty(t, applySchema(t, "gt=0.5,max=2.5", types.Typ[types.Float64], ps, false))
		assert.Equal(t, new(float64(0.5)), ps.Minimum)
		assert.True(t, ps.ExclusiveMinimum)
		assert.Equal(t, new(float64(2.5)), ps.Maximum)
		assert.False(t, ps.ExclusiveMaximum)
	})

	t.Run("len, eq and ne on a number have no equivalent", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("integer", "int64")
		require.Empty(t, applySchema(t, "len=3,eq=3,ne=4", types.Typ[types.Int], ps, false))
		assert.Nil(t, ps.Minimum)
		assert.Nil(t, ps.Maximum)
	})

	t.Run("list counts and unique", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("array", "")
		require.Empty(t, applySchema(t, "min=1,max=3,unique", types.NewSlice(types.Typ[types.String]), ps, false))
		assert.Equal(t, new(int64(1)), ps.MinItems)
		assert.Equal(t, new(int64(3)), ps.MaxItems)
		assert.True(t, ps.UniqueItems)
	})

	t.Run("map sizes", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("object", "")
		require.Empty(t, applySchema(t, "gt=0,lte=4", types.NewMap(types.Typ[types.String], types.Typ[types.Int]), ps, false))
		assert.Equal(t, new(int64(1)), ps.MinProperties)
		assert.Equal(t, new(int64(4)), ps.MaxProperties)
	})
}

func TestApply_Enum(t *testing.T) {
	t.Run("string values, quoted ones keep their spaces", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "")
		require.Empty(t, applySchema(t, "oneof=red green 'light blue'", types.Typ[types.String], ps, false))
		assert.Equal(t, []any{"red", "green", "light blue"}, ps.Enum)
	})

	t.Run("integer values are coerced", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("integer", "int64")
		require.Empty(t, applySchema(t, "oneof=1 2 3", types.Typ[types.Int], ps, false))
		assert.Equal(t, []any{1, 2, 3}, ps.Enum)
	})
}

func TestApply_Formats(t *testing.T) {
	t.Run("rule name to strfmt name", func(t *testing.T) {
		for rule, format := range map[string]string{
			"email": "email", "http_url": "uri", "hostname_rfc1123": "hostname", "credit_card": "creditcard",
			"rgb": "rgbcolor", "base64": "byte", "uuid4": "uuid4",
		} {
			ps := new(oaispec.Schema).Typed("string", "")
			require.Empty(t, applySchema(t, rule, types.Typ[types.String], ps, false))
			assert.EqualT(t, format, ps.Format, rule)
		}
	})

	t.Run("datetime layouts", func(t *testing.T) {
		for layout, format := range map[string]string{
			"2006-01-02": "date", "2006-01-02T15:04:05Z07:00": "date-time", "15:04": "",
		} {
			ps := new(oaispec.Schema).Typed("string", "")
			require.Empty(t, applySchema(t, "datetime="+layout, types.Typ[types.String], ps, false))
			assert.EqualT(t, format, ps.Format, layout)
		}
	})

	t.Run("an annotated format wins", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "uuid")
		require.Empty(t, applySchema(t, "email", types.Typ[types.String], ps, true))
		assert.EqualT(t, "uuid", ps.Format)
	})

	t.Run("a tag replaces an inferred format", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "uuid")
		require.Empty(t, applySchema(t, "uuid4", types.Typ[types.String], ps, false))
		assert.EqualT(t, "uuid4", ps.Format)
	})
}

func TestApply_NotApplied(t *testing.T) {
	t.Run("Go kind and emitted type disagree: hint", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "uuid") // a [16]byte UUID
		diags := applySchema(t, "len=16", types.NewArray(types.Typ[types.Byte], 16), ps, false)
		assert.Equal(t, []grammar.Code{grammar.CodeUnappliedValidationTag}, codes(diags))
		assert.Nil(t, ps.MinLength)
		assert.Nil(t, ps.MinItems)
	})

	t.Run("a $ref field: hint", func(t *testing.T) {
		ps := oaispec.RefSchema("#/definitions/Tags")
		diags := applySchema(t, "min=1", types.NewSlice(types.Typ[types.String]), ps, false)
		assert.Equal(t, []grammar.Code{grammar.CodeUnappliedValidationTag}, codes(diags))
		assert.Nil(t, ps.MinItems)
	})

	t.Run("rules with no equivalent: silent", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "")
		require.Empty(t, applySchema(t, "required_if=Kind a,excludesall=0x2C,min=1|max=3", types.Typ[types.String], ps, false))
		assert.Nil(t, ps.MinLength)
		assert.Nil(t, ps.MaxLength)
	})

	t.Run("a bad parameter skips only its rule: warning", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("string", "")
		diags := applySchema(t, "min=abc,lt=0,max=3", types.Typ[types.String], ps, false)
		assert.Equal(t, []grammar.Code{grammar.CodeInvalidValidationTag, grammar.CodeInvalidValidationTag}, codes(diags))
		assert.Nil(t, ps.MinLength)
		assert.Equal(t, new(int64(3)), ps.MaxLength)
	})
}

func TestApply_Dive(t *testing.T) {
	t.Run("list elements go to items", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("array", "")
		ps.Items = &oaispec.SchemaOrArray{Schema: new(oaispec.Schema).Typed("string", "")}
		require.Empty(t, applySchema(t, "min=1,dive,min=2,email", types.NewSlice(types.Typ[types.String]), ps, false))
		assert.Equal(t, new(int64(1)), ps.MinItems)
		assert.Equal(t, new(int64(2)), ps.Items.Schema.MinLength)
		assert.EqualT(t, "email", ps.Items.Schema.Format)
	})

	t.Run("nested lists", func(t *testing.T) {
		inner := new(oaispec.Schema).Typed("string", "")
		mid := new(oaispec.Schema).Typed("array", "")
		mid.Items = &oaispec.SchemaOrArray{Schema: inner}
		ps := new(oaispec.Schema).Typed("array", "")
		ps.Items = &oaispec.SchemaOrArray{Schema: mid}
		require.Empty(t, applySchema(t, "dive,dive,max=3", types.NewSlice(types.NewSlice(types.Typ[types.String])), ps, false))
		assert.Equal(t, new(int64(3)), inner.MaxLength)
	})

	t.Run("map values go to additionalProperties", func(t *testing.T) {
		ps := new(oaispec.Schema).Typed("object", "")
		ps.AdditionalProperties = &oaispec.SchemaOrBool{Allows: true, Schema: new(oaispec.Schema).Typed("integer", "int64")}
		require.Empty(t, applySchema(t, "dive,keys,min=2,endkeys,gte=0", types.NewMap(types.Typ[types.String], types.Typ[types.Int]), ps, false))
		assert.Equal(t, new(float64(0)), ps.AdditionalProperties.Schema.Minimum)
	})

	t.Run("parameter items", func(t *testing.T) {
		p := oaispec.QueryParam("ids")
		p.Typed("array", "")
		p.Items = oaispec.NewItems().Typed("string", "")
		spec, err := validatetag.Parse("min=1,dive,max=3")
		require.NoError(t, err)
		goType := types.NewSlice(types.Typ[types.String])
		Apply(spec, "binding", goType, ParamTarget(p, goType, false, notAnnotated), token.Position{}, nil)
		assert.Equal(t, new(int64(1)), p.MinItems)
		assert.Equal(t, new(int64(3)), p.Items.MaxLength)
	})

	t.Run("header items", func(t *testing.T) {
		h := oaispec.ResponseHeader()
		h.Typed("array", "")
		h.Items = oaispec.NewItems().Typed("integer", "int64")
		spec, err := validatetag.Parse("dive,lt=10")
		require.NoError(t, err)
		goType := types.NewSlice(types.Typ[types.Int])
		Apply(spec, "binding", goType, HeaderTarget(h, goType, false, notAnnotated), token.Position{}, nil)
		assert.Equal(t, new(float64(10)), h.Items.Maximum)
		assert.True(t, h.Items.ExclusiveMaximum)
	})
}
