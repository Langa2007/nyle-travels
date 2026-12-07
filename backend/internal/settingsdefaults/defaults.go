package settingsdefaults

import (
	_ "embed"
	"encoding/json"
)

// Entry is one default application setting with its JSON value.
type Entry struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

//go:embed controller_defaults.json
var controllerDefaultsJSON []byte

//go:embed cli_defaults.json
var cliDefaultsJSON []byte

// ControllerDefaults returns the API/controller seed values as freshly decoded entries.
func ControllerDefaults() ([]Entry, error) {
	return decode(controllerDefaultsJSON)
}

// CLIDefaults returns the CLI seed values as freshly decoded entries.
func CLIDefaults() ([]Entry, error) {
	return decode(cliDefaultsJSON)
}

func decode(data []byte) ([]Entry, error) {
	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}
