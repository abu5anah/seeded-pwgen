package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	a, err := Generate(20, DefaultCharset, 3)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(20, DefaultCharset, 3)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("same seed produced %q and %q", a, b)
	}
	if len([]rune(a)) != 20 {
		t.Fatalf("length = %d", len([]rune(a)))
	}
}

func TestGenerateDifferentSeeds(t *testing.T) {
	a, err := Generate(32, DefaultCharset, 3)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(32, DefaultCharset, 4)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("different seeds produced same password")
	}
}

func TestGenerateRejectsBadLength(t *testing.T) {
	if _, err := Generate(0, DefaultCharset, 1); err == nil {
		t.Fatal("expected error for zero length")
	}
	if _, err := Generate(257, DefaultCharset, 1); err == nil {
		t.Fatal("expected error for oversized length")
	}
}

func TestGenerateOnlyCharset(t *testing.T) {
	p, err := Generate(50, "abc", 7)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range p {
		if !strings.ContainsRune("abc", r) {
			t.Fatalf("unexpected character %q", r)
		}
	}
}

func TestGenerateMany(t *testing.T) {
	passwords, err := GenerateMany(3, 12, DefaultCharset, 9)
	if err != nil {
		t.Fatal(err)
	}
	if len(passwords) != 3 {
		t.Fatalf("count = %d", len(passwords))
	}
	for _, p := range passwords {
		if len([]rune(p)) != 12 {
			t.Fatalf("length = %d", len([]rune(p)))
		}
	}
}

func TestRunCLI(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--length", "8", "--seed", "3", "--count", "2"}, &buf); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d", len(lines))
	}
	for _, line := range lines {
		if len([]rune(line)) != 8 {
			t.Fatalf("password length = %d", len([]rune(line)))
		}
	}
}
