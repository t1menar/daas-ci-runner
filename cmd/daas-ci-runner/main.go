package main

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Environ(), os.Stdout))
}

func run(args []string, environ []string, stdout io.Writer) int {
	level, ok := parseLogLevel(environ)
	if !ok {
		logger := newLogger(stdout, slog.LevelError)
		logger.Error("Переменная DAAS_LOG_LEVEL не разобрана", "code", "CONFIG_INVALID")
		return 1
	}
	logger := newLogger(stdout, level)
	if len(args) != 1 || args[0] != "update" {
		logger.Error("Нужна команда update")
		return 1
	}
	logger.Info("каркас ci-runner запущен")
	return 0
}

func parseLogLevel(environ []string) (slog.Level, bool) {
	raw, found := lookupEnv(environ, "DAAS_LOG_LEVEL")
	if !found {
		raw = ""
	}
	switch raw {
	case "", "info":
		return slog.LevelInfo, true
	case "debug":
		return slog.LevelDebug, true
	case "warn":
		return slog.LevelWarn, true
	case "error":
		return slog.LevelError, true
	default:
		return 0, false
	}
}

func lookupEnv(environ []string, key string) (string, bool) {
	prefix := key + "="
	found := false
	value := ""
	for _, item := range environ {
		if strings.HasPrefix(item, prefix) {
			found = true
			value = strings.TrimPrefix(item, prefix)
		}
	}
	return value, found
}

func newLogger(stdout io.Writer, level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(stdout, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return attr
			}
			switch attr.Key {
			case slog.TimeKey:
				return slog.String("ts", attr.Value.Time().UTC().Format(time.RFC3339Nano))
			case slog.LevelKey:
				return slog.String("level", strings.ToLower(attr.Value.String()))
			default:
				return attr
			}
		},
	})
	return slog.New(handler).With("service", "ci-runner")
}
