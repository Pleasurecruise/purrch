package plugin

import (
	"net/http"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// Saved is what the host keeps for a plugin across runs.
type Saved struct {
	Enabled bool
	Config  protocol.Configuration
	State   []byte
}

// Callbacks tell the app what changed. They run on host goroutines.
type Callbacks struct {
	Output func(id string, out protocol.PluginOutput, err error)
	Save   func(id string, s Saved)
}

// Installed is a plugin on disk.
type Installed struct {
	Manifest protocol.Manifest
	Dir      string
	Enabled  bool
	Running  bool
	Err      error
}

// Catalog is the signed catalog's source.
type Catalog struct {
	URL    string
	Base   string
	Client *http.Client
}
