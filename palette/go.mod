module github.com/epistemer/ui/palette

go 1.27.0

require (
	github.com/a-h/templ v0.3.1118
	github.com/epistemer/errors v0.1.0
	github.com/epistemer/handlers v0.5.0
	github.com/epistemer/i18n v0.3.1
	github.com/epistemer/models v0.4.0
	github.com/epistemer/ui v0.6.0
)

require (
	go.etcd.io/bbolt v1.5.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

// The nested module is built against ui's own tree until ui v0.6.0 is
// tagged; the release drops this line (as themeschema's did).
replace github.com/epistemer/ui => ../
