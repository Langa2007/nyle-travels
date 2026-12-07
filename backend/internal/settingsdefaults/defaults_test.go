package settingsdefaults

import (
	"encoding/json"
	"reflect"
	"testing"
)

var expectedKeys = []string{
	"hero_sections",
	"featured_safaris",
	"destinations_sections",
	"luxury_stays_sections",
	"exclusive_offers_sections",
	"blog_posts_sections",
	"showcase_video_section",
	"partners_section",
	"testimonials_section",
	"why_choose_us_section",
}

func TestDefaultSetsDecodeAndContainExpectedKeys(t *testing.T) {
	tests := []struct {
		name string
		load func() ([]Entry, error)
	}{
		{name: "controller", load: ControllerDefaults},
		{name: "CLI", load: CLIDefaults},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries, err := tt.load()
			if err != nil {
				t.Fatalf("load defaults: %v", err)
			}

			keys := make([]string, 0, len(entries))
			for _, entry := range entries {
				if entry.Key == "" {
					t.Fatal("found setting with empty key")
				}
				if !json.Valid(entry.Value) {
					t.Errorf("setting %q has invalid JSON value: %s", entry.Key, entry.Value)
				}
				keys = append(keys, entry.Key)
			}

			if !reflect.DeepEqual(keys, expectedKeys) {
				t.Errorf("setting keys = %v, want %v", keys, expectedKeys)
			}
		})
	}
}

func TestDefaultCallsReturnIndependentValues(t *testing.T) {
	first, err := ControllerDefaults()
	if err != nil {
		t.Fatalf("load first defaults: %v", err)
	}
	second, err := ControllerDefaults()
	if err != nil {
		t.Fatalf("load second defaults: %v", err)
	}

	first[0].Value[0] = ' '
	if !json.Valid(second[0].Value) {
		t.Fatal("mutating one result changed another result")
	}
}
