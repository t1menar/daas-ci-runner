package main

import (
	"os"
	"strings"
	"testing"
)

func TestSpecLockPinsTag(t *testing.T) {
	raw, err := os.ReadFile("../../spec.lock")
	if err != nil {
		t.Fatalf("чтение spec.lock: %v", err)
	}
	const want = "repo=https://github.com/t1menar/daas-infra.git\ntag=spec-v1.0\n"
	if string(raw) != want {
		t.Fatalf("spec.lock %q", string(raw))
	}
	if strings.Contains(string(raw), "sha=") {
		t.Fatal("после появления тега допустим только tag=")
	}
}
