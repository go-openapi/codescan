---
title: Required from validation tags
weight: 27
description: |
  Read required from gin binding: or go-playground validate: struct tags,
  via ValidationTags.
---

gin and go-playground/validator check request structs at run time from a struct
tag: `binding:"required"` for gin, `validate:"required"` for go-playground. Both
use the same rule syntax. `Options.ValidationTags` names the tag keys codescan
reads; a field whose tag carries `required` becomes required in the spec:

- a schema property joins the enclosing object's `required` list;
- a `swagger:parameters` field (query, path, header, form or body) becomes a
  required parameter.

The model below mixes the cases:

{{< code file="shaping/validationtags/validationtags.go" lang="go" region="model" >}}

Scanned without and with `ValidationTags: []string{"binding"}`, only `email` and
`name` become required:

{{< compare left="shaping/validationtags/testdata/off.json" leftlabel="Default"
            right="shaping/validationtags/testdata/on.json" rightlabel="ValidationTags: binding" >}}

```go
codescan.Run(&codescan.Options{
    Packages:       []string{"./..."},
    ScanModels:     true,
    ValidationTags: []string{"binding"}, // gin; use "validate" for go-playground, or both
})
```

On the command line, pass `-validation-tags binding` (or `binding,validate`).

## Which rule wins

| Source | Effect |
|---|---|
| a `required:` line in the field's comment | always wins, true or false |
| `required` in a validation tag | makes the field required |
| [`InferRequired`]({{% relref "inferring-required-fields" %}}) | adds what the tag leaves out |

A tag never makes a field optional: a tag without `required` leaves the field to
the comment and to `InferRequired`. Only a `required` on the value itself counts.
`dive,required` applies to the elements of a list, and `required|eq=none` is one
side of a choice, so neither makes the field required.

{{% notice style="warning" %}}
**The validator's `required` checks more than Swagger's.** On a non-pointer field,
go-playground's `required` also rejects the zero value: `0`, `""`, `false`.
Swagger `required` checks only that the key is present, so a client that sends
`"age": 0` passes the spec and fails your handler. codescan does not add a
`minimum` or `minLength` to bridge the gap.
{{% /notice %}}

Rules with no Swagger equivalent (`required_if`, custom validators, …) are
skipped. A tag the validator itself would refuse, such as `required,,min=1`,
is skipped with a `scan.invalid-validation-tag` warning.

Validation tags do not change how a field is named: use
[`NameFromTags`]({{% relref "naming-from-tags" %}}) to take names from gin's
`form:` tag.
