package main

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGitLabExampleAllowsFailureOnlyOnTargetBranch(t *testing.T) {
	raw, err := os.ReadFile("../../examples/gitlab-ci.yml")
	if err != nil {
		t.Fatalf("чтение примера: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, "needs: [test]") || !strings.Contains(text, "заказчик добавляет сам") {
		t.Fatal("нет комментария, что needs: [test] заказчик добавляет сам")
	}
	if strings.ContainsRune(text, '\u2014') || strings.ContainsRune(text, '\u2013') {
		t.Fatal("в примере длинное тире")
	}

	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("yaml: %v", err)
	}
	if len(doc) != 1 {
		t.Fatalf("в примере должна быть одна job, ключи %v", keys(doc))
	}
	job, ok := doc["docs"].(map[string]any)
	if !ok {
		t.Fatalf("нет job docs, ключи %v", keys(doc))
	}
	if job["stage"] != "docs" {
		t.Fatalf("stage %v", job["stage"])
	}
	if job["image"] != "daas-ci-runner:local" {
		t.Fatalf("image %v", job["image"])
	}
	if job["allow_failure"] != true {
		t.Fatalf("allow_failure %v", job["allow_failure"])
	}
	if _, hasNeeds := job["needs"]; hasNeeds {
		t.Fatal("в примере не должно быть needs")
	}
	rules, ok := job["rules"].([]any)
	if !ok || len(rules) != 1 {
		t.Fatalf("rules %v", job["rules"])
	}
	rule, ok := rules[0].(map[string]any)
	if !ok {
		t.Fatalf("правило %T", rules[0])
	}
	if len(rule) != 1 {
		t.Fatalf("правило должно содержать только if, получено %v", rule)
	}
	if rule["if"] != "$CI_COMMIT_BRANCH == $DAAS_TARGET_BRANCH" {
		t.Fatalf("if %v", rule["if"])
	}
	script, ok := job["script"].([]any)
	if !ok || len(script) != 1 || script[0] != "daas-ci-runner update" {
		t.Fatalf("script %v", job["script"])
	}
}

func keys(doc map[string]any) []string {
	out := make([]string, 0, len(doc))
	for key := range doc {
		out = append(out, key)
	}
	return out
}
