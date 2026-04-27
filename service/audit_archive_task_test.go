package service

import (
	"os"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relay/audit"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

func TestRunAuditArchiveTaskOnceCompressesPreviousDayOnly(t *testing.T) {
	cfg := operation_setting.GetAuditSetting()
	originalCfg := *cfg
	cfg.Enabled = true
	cfg.UploadEnabled = false
	cfg.RetentionDays = 30
	t.Cleanup(func() {
		*cfg = originalCfg
	})

	logDir := t.TempDir()
	oldLogDir := *common.LogDir
	*common.LogDir = logDir
	t.Cleanup(func() {
		*common.LogDir = oldLogDir
	})

	baseDir := audit.AuditBaseDir()
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatalf("create audit base dir failed: %v", err)
	}

	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	if err := os.WriteFile(audit.DayLogPath(baseDir, yesterday), []byte("yesterday"), 0o644); err != nil {
		t.Fatalf("write yesterday log failed: %v", err)
	}
	if err := os.WriteFile(audit.DayLogPath(baseDir, now), []byte("today"), 0o644); err != nil {
		t.Fatalf("write today log failed: %v", err)
	}

	auditArchiveTaskRunning.Store(false)
	runAuditArchiveTaskOnce()

	if _, err := os.Stat(audit.DayArchivePath(baseDir, yesterday)); err != nil {
		t.Fatalf("expected previous day archive created, err=%v", err)
	}
	if _, err := os.Stat(audit.DayArchivePath(baseDir, now)); !os.IsNotExist(err) {
		t.Fatalf("expected today archive skipped, err=%v", err)
	}
}
