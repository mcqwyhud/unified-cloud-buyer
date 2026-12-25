package toolhandler

import (
    _ "embed"
    "encoding/json"
)

// The manifest describes the public protocol-neutral tool contract.
//go:embed tools.json
var manifestJSON []byte

// Manifest returns a copy of the versioned machine-readable tool catalog.
func Manifest() json.RawMessage {
    return append(json.RawMessage(nil), manifestJSON...)
}
