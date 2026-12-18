package app

import "encoding/json"

// GenesisState is the raw module-genesis map used by the SDK.
type GenesisState map[string]json.RawMessage
