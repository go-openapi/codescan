---
title: Inferring required fields
weight: 25
description: |
  Mark struct fields required from their Go type and json tag, via
  InferRequired, instead of writing required: true on each one.
---

By default a property is `required` only when its field carries
`required: true`. A client generator then makes every other field optional, and
annotating hundreds of structs by hand is slow. `Options.InferRequired` makes a
field required unless something about it allows the key to be missing:

| The field… | Required? |
|---|---|
| is a pointer | no |
| has `,omitempty` or `,omitzero` in its json tag | no |
| sets `x-nullable: true` or `x-isnullable: true` in its comment | no |
| sets `read only: true` in its comment | no |
| sets a `default:` in its comment | no |
| has a `required:` line in its comment | the line wins, true or false |
| none of the above — scalars, structs, slices, maps, interfaces | **yes** |

The model below has one field per row:

{{< code file="shaping/inferrequired/inferrequired.go" lang="go" region="model" >}}

Scanned with the option off (default) and on, only `id` and `lines` become
required:

{{< compare left="shaping/inferrequired/testdata/off.json" leftlabel="Default"
            right="shaping/inferrequired/testdata/on.json" rightlabel="InferRequired: true" >}}

```go
codescan.Run(&codescan.Options{
    Packages:      []string{"./..."},
    ScanModels:    true,
    InferRequired: true,
})
```

On the command line, pass `-infer-required`.

The rule applies to schema properties built from struct fields: models, inline
structs, and the schema of a body parameter. It leaves alone the other
`swagger:parameters` fields (`in: query`, `in: header`, …), response headers, and
properties built from interface methods.

{{% callout style="warning" %}}
**A nil slice or map is written as `null`.** encoding/json writes a nil
`[]string` without `omitempty` as `"lines": null`. The key is present, so the
property is required, but `null` fails the `type: array` check of a validator.
This was true before `InferRequired`; the option does not cause it. Add
`omitempty` if an empty list may be left out, or `x-nullable: true` if it may be
`null`.
{{% /callout %}}
