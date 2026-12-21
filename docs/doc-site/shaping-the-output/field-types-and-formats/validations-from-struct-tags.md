---
title: Validations from struct tags
weight: 27
description: |
  Turn gin binding: or go-playground validate: struct tags into Swagger
  validations, via ValidationTags.
---

gin and go-playground/validator check request structs at run time from a struct
tag: `binding:"…"` for gin, `validate:"…"` for go-playground. Both use the same
rule syntax. `Options.ValidationTags` names the tag keys codescan reads, and the
rules that have a Swagger 2.0 equivalent become validations in the spec, on
schema properties, `swagger:parameters` fields and response headers.

The model below mixes the cases:

{{< code file="shaping/validationtags/validationtags.go" lang="go" region="model" >}}

Scanned without and with `ValidationTags: []string{"binding"}`:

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
With both keys on one field, they apply in the order you list them: a later key
overwrites an earlier one.

## What each rule becomes

The validator decides what a size rule means from the field's Go type, and so
does codescan:

| Rule | string | number | slice / array | map |
|---|---|---|---|---|
| `required` | `required` | `required` | `required` | `required` |
| `min` / `max` | `minLength` / `maxLength` | `minimum` / `maximum` | `minItems` / `maxItems` | `minProperties` / `maxProperties` |
| `gte` / `lte` | as `min` / `max` | as `min` / `max` | as `min` / `max` | as `min` / `max` |
| `gt` / `lt` | length + 1 / − 1 | exclusive bounds | count + 1 / − 1 | size + 1 / − 1 |
| `len=N` | both lengths = N | — | both counts = N | both sizes = N |
| `oneof=a b c` | `enum` | `enum` | — | — |
| `unique` | — | — | `uniqueItems` | — |
| `dive` | — | — | the rules after it go to `items` | the rules after it go to `additionalProperties` |

`oneof` splits its values the way the validator does: on spaces, with
`'single quotes'` around a value that holds one.

Formats, on a string:

| Rule | `format` |
|---|---|
| `email`, `hostname`, `ipv4`, `ipv6`, `cidr`, `mac`, `ssn`, `hexcolor`, `isbn`, `isbn10`, `isbn13` | same name |
| `uuid`, `uuid3`, `uuid4`, `uuid5` | same name |
| `url`, `http_url`, `uri` | `uri` |
| `hostname_rfc1123` | `hostname` |
| `credit_card` | `creditcard` |
| `rgb` | `rgbcolor` |
| `base64` | `byte` |
| `datetime=2006-01-02` | `date` |
| `datetime=2006-01-02T15:04:05Z07:00` | `date-time` |

Rules with no Swagger equivalent (`required_if`, `eq`, `ne`, `len` on a number,
`keys … endkeys`, a `|` choice, custom validators, other `datetime` layouts) are
skipped without a message.

## Which source wins

| Source | Effect |
|---|---|
| an annotation in the field's comment (`required:`, `min length:`, `enum:`, `swagger:strfmt`, …) | always wins |
| a `swagger:strfmt` or `swagger:type` on the field type's declaration | wins over a tag format |
| a validation tag | fills what the annotations leave |
| a format codescan infers, [`InferRequired`]({{% relref "inferring-required-fields" %}}) | come last |

A tag never makes a field optional: a tag without `required` leaves the field
to the comment and to `InferRequired`. `required` after `dive` applies to the
elements, so it does not make the list required.

## When a rule is not applied

codescan raises a `scan.unapplied-validation-tag` hint and skips the rule when:

- **the Go type and the emitted type disagree.** A `[16]byte` UUID is emitted as
  a string, so `len=16` (16 elements) has no Swagger equivalent there. The same
  goes for a type with a `MarshalText` method.
- **the field is emitted as a `$ref`**, for example a field whose type is a
  `swagger:model` slice. Nothing can be written beside a `$ref`; put the
  validations in the model's own comment instead.

A rule with a bad parameter (`min=abc`, `lt=0` on a length) is skipped with a
`scan.invalid-validation-tag` warning, and the rest of the tag still applies. A
tag the validator itself would refuse, such as `required,,min=1`, is skipped
whole, with the same warning.

{{% callout style="warning" %}}
**The validator's `required` checks more than Swagger's.** On a non-pointer field,
go-playground's `required` also rejects the zero value: `0`, `""`, `false`.
Swagger `required` checks only that the key is present, so a client that sends
`"age": 0` passes the spec and fails your handler. codescan does not add a
`minimum` or `minLength` to bridge the gap.
{{% /callout %}}

Validation tags do not change how a field is named: use
[`NameFromTags`]({{% relref "naming-from-tags" %}}) to take names from gin's
`form:` tag.
