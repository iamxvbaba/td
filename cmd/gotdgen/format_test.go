package main

import (
	"bytes"
	"go/format"
	"testing"
)

// TestFormatSourceCanonicalReachesGofmtFixpoint guards the generator against
// the doc-comment formatting trap that used to require a manual `gofmt` after
// every schema bump. A rendered comment that still carries the CRLF of a
// Windows template checkout is not reflowed by a single go/format.Source pass,
// so formatSourceCanonical must iterate to the canonical form; the fixture is
// deliberately CRLF so the fixpoint branch runs on every toolchain.
func TestFormatSourceCanonicalReachesGofmtFixpoint(t *testing.T) {
	const fixture = `package p

// Thing represents a thing.
//
// Links:
//  1) https://example.com
//
// Example:
//  x := 1
//  _ = x
//
// See https://example.com for reference.
type Thing struct{}
`
	raw := bytes.ReplaceAll([]byte(fixture), []byte("\n"), []byte("\r\n"))

	got, err := formatSourceCanonical(raw)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.ContainsRune(got, '\r') {
		t.Fatalf("canonical output still contains CR:\n%s", got)
	}
	again, err := format.Source(got)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, again) {
		t.Fatalf("formatSourceCanonical is not a gofmt fixpoint:\n%s", got)
	}
	if !bytes.Contains(got, []byte("//  1. https://example.com")) {
		t.Fatalf("numbered link list was not reflowed:\n%s", got)
	}
	if !bytes.Contains(got, []byte("//\tx := 1")) {
		t.Fatalf("indented example was not reflowed:\n%s", got)
	}
	if !hasReflowableDocComment(got) {
		t.Fatal("reflowable doc-comment marker was not detected")
	}
}
