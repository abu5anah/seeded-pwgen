package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestHandleGenerate(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/generate?length=10&seed=3&count=2", nil)
	rec := httptest.NewRecorder()
	handleGenerate(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var resp generateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Passwords) != 2 {
		t.Fatalf("count = %d", len(resp.Passwords))
	}
	if resp.Length != 10 || resp.Seed != 3 {
		t.Fatalf("response = %+v", resp)
	}
	for _, p := range resp.Passwords {
		if len([]rune(p)) != 10 {
			t.Fatalf("length = %d", len([]rune(p)))
		}
	}
}

func TestHandleGenerateBadLength(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/generate?length=0", nil)
	rec := httptest.NewRecorder()
	handleGenerate(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestHandleHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handleHealth(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != "ok" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}
