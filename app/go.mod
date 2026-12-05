module github.com/Pleasurecruise/purrch/app

go 1.27.4

require (
	aead.dev/minisign v0.3.0
	github.com/Pleasurecruise/purrch/sdk v0.0.0
	github.com/ebitengine/purego v0.11.3
	github.com/egoist/mygo v0.11.1
	github.com/go-json-experiment/json v1.27.2
	github.com/holoplot/go-evdev v0.0.0-20260909133534-d873ed210bda
	github.com/jezek/xgb v1.3.1
	golang.org/x/image v0.48.0
	golang.org/x/sys v0.50.0
)

require (
	github.com/ProtonMail/go-crypto v1.5.2 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/ulikunitz/xz v0.5.17 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.59.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

tool github.com/egoist/mygo/cmd/mygo

replace github.com/Pleasurecruise/purrch/sdk => ../sdk
