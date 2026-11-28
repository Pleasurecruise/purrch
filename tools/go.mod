module github.com/Pleasurecruise/purrch/tools

go 1.27.4

require (
	aead.dev/minisign v0.3.0
	github.com/Pleasurecruise/purrch/sdk v0.0.0
)

require (
	github.com/go-json-experiment/json v1.27.2 // indirect
	golang.org/x/crypto v0.13.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/telemetry v0.0.0-20261116191925-e77a43154acb // indirect
	golang.org/x/tools v0.53.0 // indirect
	golang.org/x/vuln v1.10.0 // indirect
)

tool golang.org/x/vuln/cmd/govulncheck

replace github.com/Pleasurecruise/purrch/sdk => ../sdk
