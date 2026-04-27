package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
)

func TestWriterAppendsSingleJSONLRecord(t *testing.T) {
	w := NewWriter(t.TempDir())
	rec := &Record{
		Type:      "relay_audit",
		Timestamp: "2026-04-24T10:00:00+08:00",
		RequestID: "req-1",
		Status:    "ok",
	}

	if err := w.Append(rec); err != nil {
		t.Fatalf("append failed: %v", err)
	}

	path := filepath.Join(w.BaseDir(), "audit-20260424.log")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one line, got %d", len(lines))
	}
}

func TestDefaultWriterReturnsSharedInstance(t *testing.T) {
	dir := t.TempDir()
	oldLogDir := *common.LogDir
	*common.LogDir = dir
	t.Cleanup(func() {
		*common.LogDir = oldLogDir
	})

	first := DefaultWriter()
	second := DefaultWriter()

	firstJSONL, ok := first.(*JSONLWriter)
	if !ok {
		t.Fatalf("expected JSONLWriter, got %T", first)
	}
	secondJSONL, ok := second.(*JSONLWriter)
	if !ok {
		t.Fatalf("expected JSONLWriter, got %T", second)
	}
	if firstJSONL != secondJSONL {
		t.Fatal("expected shared default writer instance")
	}
}
