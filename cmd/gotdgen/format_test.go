package main

import (
	"bytes"
	"go/format"
	"testing"
)

// TestFormatSourceCanonicalReachesGofmtFixpoint guards the generator against
// the doc-comment formatting trap that used to require a manual `gofmt` after
// every schema bump. go/format.Source is not always idempotent for the links,
// numbered references and indented examples emitted by the templates, so a
// single pass can leave output that differs from the committed canonical form.
func TestFormatSourceCanonicalReachesGofmtFixpoint(t *testing.T) {
	raw := []byte(`package p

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
`)

	first, err := format.Source(raw)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := format.Source(first); err != nil {
		t.Fatal(err)
	} else if bytes.Equal(first, second) {
		t.Skip("single gofmt pass is already stable on this toolchain")
	}

	got, err := formatSourceCanonical(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, err := format.Source(got)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, again) {
		t.Fatalf("formatSourceCanonical is not a gofmt fixpoint:\n%s", got)
	}
	if !hasReflowableDocComment(got) {
		t.Fatal("reflowable doc-comment marker was not detected")
	}
}
