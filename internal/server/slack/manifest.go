package slack

import _ "embed"

// Manifest is the Slack app manifest uniflow needs.
//
//go:embed manifest.yaml
var Manifest []byte
