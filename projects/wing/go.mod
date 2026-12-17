module slt/wing

go 1.25.6

require (
	github.com/Masterminds/semver/v3 v3.2.1
	go.uber.org/multierr v1.11.0
	golang.org/x/exp v0.0.0-20260410095643-746e56fc9e2f
	golang.org/x/term v0.45.0
)

require github.com/gorilla/websocket v1.5.3

require (
	github.com/cavaliergopher/grab/v3 v3.0.1
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

require (
	github.com/stretchr/testify v1.11.1
	golang.org/x/sys v0.47.0 // indirect
)

require slt/slt_test_lib v0.0.0

require (
	github.com/fatih/color v1.18.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
)

replace slt/slt_test_lib => ../slt_test_lib
