// This module exists to name what goes into the published export-data bundle.
//
// Its requirements ARE the manifest: whatever is imported below is what a scan can resolve without
// reading source. Keeping it a module of its own means the versions are pinned and visible, rather
// than inherited from whichever module the generator happened to run in.
module github.com/go-openapi/codescan/hack/genexportdata/bundle

go 1.26.0

require (
	github.com/go-openapi/runtime v0.36.0
	github.com/go-openapi/spec v1.0.5
	github.com/go-openapi/strfmt v0.29.0
	github.com/go-openapi/swag v0.31.0
)

require (
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/errors v0.23.0 // indirect
	github.com/go-openapi/go-yaml v0.1.0 // indirect
	github.com/go-openapi/jsonpointer v1.0.5 // indirect
	github.com/go-openapi/jsonreference v1.0.5 // indirect
	github.com/go-openapi/swag/cmdutils v0.31.0 // indirect
	github.com/go-openapi/swag/conv v0.31.0 // indirect
	github.com/go-openapi/swag/fileutils v0.31.0 // indirect
	github.com/go-openapi/swag/jsonutils v0.31.0 // indirect
	github.com/go-openapi/swag/loading v0.31.0 // indirect
	github.com/go-openapi/swag/mangling v0.31.0 // indirect
	github.com/go-openapi/swag/netutils v0.31.0 // indirect
	github.com/go-openapi/swag/pools v0.31.0 // indirect
	github.com/go-openapi/swag/stringutils v0.31.0 // indirect
	github.com/go-openapi/swag/typeutils v0.31.0 // indirect
	github.com/go-openapi/swag/yamlutils v0.31.0 // indirect
	github.com/go-openapi/validate v1.2.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.6.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
