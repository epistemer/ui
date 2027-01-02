module github.com/epistemer/ui/nav/navschema

go 1.27.0

tool github.com/epistemer/cfgx/cmd/cfgx

replace (
	github.com/epistemer/ui => ../..
	github.com/epistemer/ui/nav => ..
)

require (
	github.com/epistemer/cfgx v0.6.0
	github.com/epistemer/ui/nav v0.0.0-00010101000000-000000000000
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/a-h/templ v0.3.1118 // indirect
	github.com/epistemer/errors v0.1.0 // indirect
	github.com/epistemer/handlers v0.10.0 // indirect
	github.com/epistemer/i18n v0.7.0 // indirect
	github.com/epistemer/models v0.9.0 // indirect
	github.com/epistemer/ui v0.0.0-00010101000000-000000000000 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/yuin/goldmark v1.8.8 // indirect
	go.etcd.io/bbolt v1.5.0 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/tools v0.52.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	rsc.io/qr v0.2.0 // indirect
)
