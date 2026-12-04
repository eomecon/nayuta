package logx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestNewJSONShape(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, slog.LevelInfo)
	logger.Info("terminal created", "agent", "claude", "version", "2.1.332")
	logger.Debug("hidden at info level")

	lines := buf.String()
	if n := len(lines); n == 0 {
		t.Fatal("no output")
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(lines), &rec); err != nil {
		t.Fatalf("not one JSON object: %v: %q", err, lines)
	}
	if rec["msg"] != "terminal created" {
		t.Fatalf("msg: %v", rec["msg"])
	}
	if rec["agent"] != "claude" || rec["version"] != "2.1.332" {
		t.Fatalf("attrs: %v", rec)
	}
	if rec["level"] != "INFO" {
		t.Fatalf("level: %v", rec["level"])
	}
}
