package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
)

type Writer interface {
	Append(record *Record) error
}

type JSONLWriter struct {
	baseDir string
	mu      sync.Mutex
}

var defaultWriterCache = struct {
	mu      sync.Mutex
	writers map[string]*JSONLWriter
}{
	writers: make(map[string]*JSONLWriter),
}

func NewWriter(baseDir string) *JSONLWriter {
	return &JSONLWriter{baseDir: baseDir}
}

func DefaultWriter() Writer {
	baseDir := filepath.Join(*common.LogDir, "audit")
	defaultWriterCache.mu.Lock()
	defer defaultWriterCache.mu.Unlock()

	if writer, ok := defaultWriterCache.writers[baseDir]; ok {
		return writer
	}

	writer := NewWriter(baseDir)
	defaultWriterCache.writers[baseDir] = writer
	return writer
}

func (w *JSONLWriter) BaseDir() string {
	return w.baseDir
}

func (w *JSONLWriter) Append(record *Record) error {
	if record == nil {
		return fmt.Errorf("record is nil")
	}
	if err := record.Validate(); err != nil {
		return err
	}

	ts, err := time.Parse(time.RFC3339, record.Timestamp)
	if err != nil {
		return fmt.Errorf("parse record timestamp: %w", err)
	}

	data, err := common.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal audit record: %w", err)
	}

	line := append(data, '\n')
	filePath := filepath.Join(w.baseDir, fmt.Sprintf("audit-%s.log", ts.Format("20060102")))

	w.mu.Lock()
	defer w.mu.Unlock()

	if err := os.MkdirAll(w.baseDir, 0o755); err != nil {
		return fmt.Errorf("create audit dir: %w", err)
	}

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(line); err != nil {
		return fmt.Errorf("write audit log: %w", err)
	}

	return nil
}
