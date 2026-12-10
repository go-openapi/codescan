// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package validatetag

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func r(name string) Rule { return Rule{Name: name} }

func rp(name, param string) Rule { return Rule{Name: name, Param: param, HasParam: true} }

func or(rules ...Rule) Rule { return Rule{Or: rules} }

// The tags below come from go-playground/validator v10.30.3's own tests (validator_test.go). Each one,
// here and in TestParse_Malformed, was run through that validator: these parse there, and the
// malformed ones panic while parsing.
func TestParse(t *testing.T) {
	for _, tc := range []struct {
		tag  string
		want Spec
	}{
		{tag: "", want: Spec{}},
		{tag: "-", want: Spec{Skip: true}},
		{tag: "required", want: Spec{Rules: []Rule{r("required")}}},
		{tag: "required,min=3,max=10", want: Spec{Rules: []Rule{r("required"), rp("min", "3"), rp("max", "10")}}},
		{tag: "oneof=red green", want: Spec{Rules: []Rule{rp("oneof", "red green")}}},
		{tag: "eq=", want: Spec{Rules: []Rule{rp("eq", "")}}},
		{tag: "contains=a=b", want: Spec{Rules: []Rule{rp("contains", "a=b")}}},
		{tag: "excludesall=0x2C", want: Spec{Rules: []Rule{rp("excludesall", ",")}}},
		{tag: "excludesall=0x7C", want: Spec{Rules: []Rule{rp("excludesall", "|")}}},
		{tag: "hexcolor|rgb|rgba", want: Spec{Rules: []Rule{or(r("hexcolor"), r("rgb"), r("rgba"))}}},
		{
			tag:  "eq=1|gte=5,eq=1|lt=7",
			want: Spec{Rules: []Rule{or(rp("eq", "1"), rp("gte", "5")), or(rp("eq", "1"), rp("lt", "7"))}},
		},
		{tag: "dive", want: Spec{Elem: &Spec{}}},
		{tag: "dive,required", want: Spec{Elem: &Spec{Rules: []Rule{r("required")}}}},
		{tag: "gt=0,dive,required", want: Spec{Rules: []Rule{rp("gt", "0")}, Elem: &Spec{Rules: []Rule{r("required")}}}},
		{
			tag:  "gt=0,dive,dive,required",
			want: Spec{Rules: []Rule{rp("gt", "0")}, Elem: &Spec{Elem: &Spec{Rules: []Rule{r("required")}}}},
		},
		{
			tag:  "dive,keys,min=1,endkeys",
			want: Spec{Keys: &Spec{Rules: []Rule{rp("min", "1")}}, Elem: &Spec{}},
		},
		{
			tag: "gt=0,dive,keys,eq=testkey|eq=testkeyok,endkeys,eq=testval",
			want: Spec{
				Rules: []Rule{rp("gt", "0")},
				Keys:  &Spec{Rules: []Rule{or(rp("eq", "testkey"), rp("eq", "testkeyok"))}},
				Elem:  &Spec{Rules: []Rule{rp("eq", "testval")}},
			},
		},
		{
			// Nested dive inside a keys block.
			tag: "gt=0,dive,keys,dive,eq=innertestkey,endkeys,eq=outertestval",
			want: Spec{
				Rules: []Rule{rp("gt", "0")},
				Keys:  &Spec{Elem: &Spec{Rules: []Rule{rp("eq", "innertestkey")}}},
				Elem:  &Spec{Rules: []Rule{rp("eq", "outertestval")}},
			},
		},
		{
			// A missing endkeys takes the rest of the tag as keys rules, as the validator does.
			tag:  "dive,keys,required",
			want: Spec{Keys: &Spec{Rules: []Rule{r("required")}}, Elem: &Spec{}},
		},
		{
			// A trailing endkeys without keys ends the tag; the validator accepts it.
			tag:  "dive,endkeys",
			want: Spec{Elem: &Spec{}},
		},
		{tag: "required,endkeys", want: Spec{Rules: []Rule{r("required")}}},
		{
			// The validator does not trim: " " is a (custom or unknown) rule name.
			tag:  "required, ",
			want: Spec{Rules: []Rule{r("required"), r(" ")}},
		},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			got, err := Parse(tc.tag)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// Each of these makes the validator panic, whatever validations are registered.
func TestParse_Malformed(t *testing.T) {
	for _, tag := range []string{
		"required,,len=2",
		"required,",
		",required",
		"=3",
		"rgb|",
		"|rgb",
		"keys,eq=1,endkeys",
		"endkeys,dive,eq=val",
		"dive,keys,,endkeys",
		"dive,keys,min=1,endkeys,,",
	} {
		t.Run(tag, func(t *testing.T) {
			_, err := Parse(tag)
			require.ErrorIs(t, err, ErrMalformed)
		})
	}
}

func TestSpec_Has(t *testing.T) {
	spec, err := Parse("required|omitempty,min=1,dive,required")
	require.NoError(t, err)

	assert.False(t, spec.Has("required"), "required inside a disjunction does not count")
	assert.True(t, spec.Has("min"))
	assert.False(t, spec.Has("max"))
	assert.True(t, spec.Elem.Has("required"), "dive rules are on Elem")
}
