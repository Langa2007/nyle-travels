package main

import (
	"strings"
	"testing"
)

func TestDatabaseURLUsesLegacyPriorityAndRequiresTLS(t *testing.T) {
	t.Setenv("DATABASE_URL_NEON", "postgres://neon/db")
	t.Setenv("DATABASE_URL_LOCAL", "postgres://local/db")
	t.Setenv("DATABASE_URL", "postgres://default/db")

	got, err := databaseURL()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "postgres://neon/db?") || !strings.Contains(got, "sslmode=require") {
		t.Fatalf("databaseURL() = %q; want Neon URL with sslmode=require", got)
	}
}

func TestDatabaseURLPreservesExplicitSSLMode(t *testing.T) {
	t.Setenv("DATABASE_URL_NEON", "")
	t.Setenv("DATABASE_URL_LOCAL", "")
	t.Setenv("DATABASE_URL", "postgres://default/db?sslmode=verify-full")

	got, err := databaseURL()
	if err != nil {
		t.Fatal(err)
	}
	if got != "postgres://default/db?sslmode=verify-full" {
		t.Fatalf("databaseURL() = %q, want explicit SSL mode preserved", got)
	}
}
