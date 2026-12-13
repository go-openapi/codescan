module github.com/go-openapi/codescan/cmd/genspec

// The library is required at the version that will carry internal/cliopts, which this command reads
// its flag surface from. Until codescan releases it, this module builds through the workspace at the
// repository root - which is how CI tests it - and `go install .../cmd/genspec@latest` will resolve
// once that release is out.
go 1.26.0

require (
	github.com/SladkyCitron/slogcolor v1.9.0
	github.com/charmbracelet/x/term v0.2.2
	github.com/go-openapi/codescan v0.36.10
	github.com/go-openapi/go-yaml v0.0.5
	github.com/go-openapi/loads v0.26.0
	github.com/go-openapi/spec v1.0.3
	github.com/go-openapi/strfmt v0.28.0
	github.com/go-openapi/swag/conv v0.30.0
	github.com/go-openapi/testify/v2 v2.8.2
	github.com/go-openapi/validate v1.0.5
	github.com/knadh/koanf/providers/rawbytes v1.0.1
	github.com/knadh/koanf/v2 v2.4.1
)

replace github.com/go-openapi/codescan => ../..

require (
	github.com/fatih/color v1.19.0 // indirect
	github.com/go-openapi/analysis v1.0.3 // indirect
	github.com/go-openapi/codegen/mangling v0.0.11 // indirect
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/errors v0.22.9 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.4 // indirect
	github.com/go-openapi/swag/fileutils v0.30.0 // indirect
	github.com/go-openapi/swag/jsonutils v0.30.0 // indirect
	github.com/go-openapi/swag/loading v0.30.0 // indirect
	github.com/go-openapi/swag/mangling v0.30.0 // indirect
	github.com/go-openapi/swag/pools v0.30.0 // indirect
	github.com/go-openapi/swag/stringutils v0.30.0 // indirect
	github.com/go-openapi/swag/typeutils v0.30.0 // indirect
	github.com/go-openapi/swag/yamlutils v0.30.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/knadh/koanf/maps v0.1.3 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
