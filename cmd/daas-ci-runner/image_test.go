package main

import (
	"os"
	"strings"
	"testing"
)

func TestDockerfileRuntime(t *testing.T) {
	raw, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatalf("чтение Dockerfile: %v", err)
	}
	text := string(raw)
	for _, needle := range []string{
		"golang:1.23.12-alpine",
		"alpine:3.20",
		"CGO_ENABLED=0",
		"git",
		"ca-certificates",
		"10001",
		"USER daas",
		"/usr/local/bin/daas-ci-runner",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("в Dockerfile нет %q", needle)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(trimmed), "HEALTHCHECK") {
			t.Fatalf("HEALTHCHECK не применяется к CLI без /healthz: %s", line)
		}
	}
	lastUser := ""
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "USER ") {
			lastUser = trimmed
		}
	}
	if lastUser != "USER daas" {
		t.Fatalf("последний USER %q", lastUser)
	}
}
