package main

import (
	"os"
	"strings"
	"testing"
)

func TestCIWorkflowJobs(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatalf("чтение workflow: %v", err)
	}
	text := string(raw)
	for _, needle := range []string{
		"name: lint",
		"name: unit",
		"name: contracts",
		"name: image",
		"golangci-lint",
		"bash scripts/check-unit.sh",
		"bash scripts/check-contracts.sh",
		"docker/setup-qemu-action@v3",
		"docker/setup-buildx-action@v3",
		"docker buildx build --platform linux/amd64,linux/arm64 --output type=cacheonly .",
		"go-version: \"1.23.12\"",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("в workflow нет %q", needle)
		}
	}
	if strings.Contains(text, "docker push") || strings.Contains(text, "type=registry") {
		t.Fatal("workflow пушит образ в реестр")
	}
}
