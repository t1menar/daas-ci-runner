package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const secretToken = "super-secret-token"

func TestUpdateWritesStructuralLog(t *testing.T) {
	t.Setenv("DAAS_LOG_LEVEL", "error")
	var stdout bytes.Buffer

	code := run([]string{"update"}, nil, &stdout)

	if code != 0 {
		t.Fatalf("код %d, stdout %q", code, stdout.String())
	}
	rec := decodeOneLog(t, stdout.String())
	assertLogBase(t, rec)
	if rec["level"] != "info" {
		t.Fatalf("level %v", rec["level"])
	}
	if rec["msg"] != "каркас ci-runner запущен" {
		t.Fatalf("msg %v", rec["msg"])
	}
	if _, ok := rec["time"]; ok {
		t.Fatal("поле time вместо ts")
	}
}

func TestLogLevelDefaultInfo(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update"}, []string{"DAAS_LOG_LEVEL="}, &stdout)
	if code != 0 {
		t.Fatalf("код %d", code)
	}
	rec := decodeOneLog(t, stdout.String())
	if rec["level"] != "info" {
		t.Fatalf("level %v", rec["level"])
	}
}

func TestLogLevelLastValueWins(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update"}, []string{
		"DAAS_LOG_LEVEL=debug",
		"DAAS_LOG_LEVEL=error",
	}, &stdout)
	if code != 0 {
		t.Fatalf("код %d, stdout %q", code, stdout.String())
	}
	if strings.TrimSpace(stdout.String()) != "" {
		t.Fatalf("уровень error не должен писать info, stdout %q", stdout.String())
	}
}

func TestWarnHidesInfo(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update"}, []string{"DAAS_LOG_LEVEL=warn"}, &stdout)
	if code != 0 {
		t.Fatalf("код %d", code)
	}
	if strings.TrimSpace(stdout.String()) != "" {
		t.Fatalf("stdout %q", stdout.String())
	}
}

func TestDebugAcceptsInfoRecord(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update"}, []string{"DAAS_LOG_LEVEL=debug"}, &stdout)
	if code != 0 {
		t.Fatalf("код %d", code)
	}
	rec := decodeOneLog(t, stdout.String())
	if rec["level"] != "info" {
		t.Fatalf("level %v", rec["level"])
	}
}

func TestRejectsUnknownLogLevelWithoutSecret(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update"}, []string{
		"DAAS_LOG_LEVEL=" + secretToken,
		"DAAS_LLM_API_KEY=" + secretToken,
		"AUTHORIZATION=Bearer " + secretToken,
	}, &stdout)
	if code != 1 {
		t.Fatalf("код %d", code)
	}
	if strings.Contains(stdout.String(), secretToken) {
		t.Fatalf("секрет в stdout %q", stdout.String())
	}
	if strings.Contains(strings.ToLower(stdout.String()), "authorization") {
		t.Fatalf("заголовок Authorization в stdout %q", stdout.String())
	}
	rec := decodeOneLog(t, stdout.String())
	assertLogBase(t, rec)
	if rec["level"] != "error" {
		t.Fatalf("level %v", rec["level"])
	}
	if rec["code"] != "CONFIG_INVALID" {
		t.Fatalf("code %v", rec["code"])
	}
	if rec["msg"] != "Переменная DAAS_LOG_LEVEL не разобрана" {
		t.Fatalf("msg %v", rec["msg"])
	}
}

func TestRejectsUpperCaseLogLevel(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update"}, []string{"DAAS_LOG_LEVEL=INFO"}, &stdout)
	if code != 1 {
		t.Fatalf("код %d, stdout %q", code, stdout.String())
	}
	if strings.Contains(stdout.String(), "INFO") {
		t.Fatalf("значение переменной в stdout %q", stdout.String())
	}
}

func TestRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	code := run([]string{"update", secretToken}, []string{}, &stdout)
	if code != 1 {
		t.Fatalf("код %d", code)
	}
	if strings.Contains(stdout.String(), secretToken) {
		t.Fatalf("аргумент в stdout %q", stdout.String())
	}
	rec := decodeOneLog(t, stdout.String())
	if rec["msg"] != "Нужна команда update" {
		t.Fatalf("msg %v", rec["msg"])
	}
	if rec["level"] != "error" {
		t.Fatalf("level %v", rec["level"])
	}
}

func TestUsageErrorVisibleAtErrorLevel(t *testing.T) {
	var stdout bytes.Buffer
	code := run(nil, []string{"DAAS_LOG_LEVEL=error"}, &stdout)
	if code != 1 {
		t.Fatalf("код %d", code)
	}
	rec := decodeOneLog(t, stdout.String())
	if rec["msg"] != "Нужна команда update" {
		t.Fatalf("msg %v", rec["msg"])
	}
}

func decodeOneLog(t *testing.T, stdout string) map[string]any {
	t.Helper()
	line := strings.TrimSpace(stdout)
	if line == "" || strings.Contains(line, "\n") {
		t.Fatalf("ожидалась одна строка JSON, получено %q", stdout)
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(line), &rec); err != nil {
		t.Fatalf("json: %v, строка %q", err, line)
	}
	return rec
}

func assertLogBase(t *testing.T, rec map[string]any) {
	t.Helper()
	ts, ok := rec["ts"].(string)
	if !ok {
		t.Fatalf("нет ts: %v", rec)
	}
	parsed, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		t.Fatalf("ts %q: %v", ts, err)
	}
	if parsed.Location() != time.UTC {
		t.Fatalf("ts не UTC: %s", parsed.Location())
	}
	if rec["service"] != "ci-runner" {
		t.Fatalf("service %v", rec["service"])
	}
	if _, ok := rec["msg"].(string); !ok {
		t.Fatalf("msg %v", rec["msg"])
	}
}
