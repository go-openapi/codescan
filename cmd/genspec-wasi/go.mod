module github.com/go-openapi/codescan/cmd/genspec-wasi

// A module of its own so that the playground library stays out of codescan's go.mod. The command
// still imports internal/exportdata and cmd/internal/cliopts: Go checks internal imports by path,
// and this module's path sits under the library's.
go 1.26.0

require (
	github.com/go-openapi/codescan v0.36.10
	github.com/go-openapi/playground v0.1.2
	github.com/go-openapi/testify/v2 v2.9.0
)

require (
	github.com/go-openapi/codegen/mangling v0.0.11 // indirect
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/go-yaml v0.0.6 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.4 // indirect
	github.com/go-openapi/spec v1.0.3 // indirect
	github.com/go-openapi/swag/conv v0.30.0 // indirect
	github.com/go-openapi/swag/jsonutils v0.30.0 // indirect
	github.com/go-openapi/swag/loading v0.30.0 // indirect
	github.com/go-openapi/swag/pools v0.30.0 // indirect
	github.com/go-openapi/swag/stringutils v0.30.0 // indirect
	github.com/go-openapi/swag/typeutils v0.30.0 // indirect
	github.com/go-openapi/swag/yamlutils v0.30.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/go-openapi/codescan => ../..
