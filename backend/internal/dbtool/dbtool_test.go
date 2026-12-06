package dbtool

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"  Hell's Gate Safari  ": "hells-gate-safari",
		"Tsavo East & West":      "tsavo-east-west",
		"already-a-slug":         "already-a-slug",
	}
	for input, expected := range tests {
		if got := slugify(input); got != expected {
			t.Errorf("slugify(%q) = %q, want %q", input, got, expected)
		}
	}
	if got := destinationSlug("Hell's Gate"); got != "hell's-gate" {
		t.Fatalf("destinationSlug does not preserve punctuation: %q", got)
	}
}

func TestSettingsImageReplacement(t *testing.T) {
	index := 0
	value := map[string]any{
		"hero": []any{
			map[string]any{"image": "https://images.unsplash.com/photo-example", "thumbnail": "https://images.unsplash.com/photo-thumb"},
			map[string]any{"image": "https://example.test/image.jpg"},
		},
	}
	if !replaceImageValues(value, &index) {
		t.Fatal("expected replacement")
	}
	if index != 2 {
		t.Fatalf("replacements = %d, want 2", index)
	}
	hero := value["hero"].([]any)
	first := hero[0].(map[string]any)
	if first["image"] != cloudinaryImages[0] || first["thumbnail"] != cloudinaryImages[1] {
		t.Fatalf("first entry was not replaced in traversal order: %#v", first)
	}
	if hero[1].(map[string]any)["image"] != "https://example.test/image.jpg" {
		t.Fatal("non-Unsplash image was changed")
	}
}

func TestSyncRequiresExplicitConfirmation(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := App{Out: output{stdout: &stdout, stderr: &stderr}}
	err := app.sync(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "--confirm-sync") {
		t.Fatalf("sync error = %v, want explicit confirmation requirement", err)
	}
}

func TestRestoreDumpPatterns(t *testing.T) {
	dump := []byte("CREATE TABLE public.hotels (\n    id uuid NOT NULL\n);\n" +
		"COPY public.hotels (id, name) FROM stdin;\n00000000-0000-0000-0000-000000000001\tHotel\n\\.\n")
	if matches := createTablePattern.FindAllStringSubmatch(string(dump), -1); len(matches) != 1 || matches[0][1] != "hotels" {
		t.Fatalf("unexpected CREATE TABLE matches: %#v", matches)
	}
	if match := hotelsCopyPattern.FindSubmatch(dump); match == nil || !strings.Contains(string(match[0]), "Hotel") {
		t.Fatalf("hotels COPY payload was not recognized")
	}
}

func TestAddRequireSSL(t *testing.T) {
	got, err := addRequireSSL("postgres://user:pass@db.example/app")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "sslmode=require") {
		t.Fatalf("connection URL missing sslmode: %s", got)
	}
	got, err = addRequireSSL("postgres://user@db.example/app?sslmode=verify-full")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "sslmode=verify-full") {
		t.Fatalf("existing sslmode was changed: %s", got)
	}
}
