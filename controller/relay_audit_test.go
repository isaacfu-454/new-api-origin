package controller

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relay/audit"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

func TestRelayRealtimeUpgradeFailureAuditsErrorStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logDir := t.TempDir()
	oldLogDir := *common.LogDir
	*common.LogDir = logDir
	t.Cleanup(func() {
		*common.LogDir = oldLogDir
	})

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, "/v1/realtime", nil)
	c.Request = req
	c.Set(common.RequestIdKey, "req-rt-fail")

	Relay(c, types.RelayFormatOpenAIRealtime)

	entries, err := os.ReadDir(filepath.Join(logDir, "audit"))
	if err != nil {
		t.Fatalf("read audit dir failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one audit file, got %d", len(entries))
	}

	data, err := os.ReadFile(filepath.Join(logDir, "audit", entries[0].Name()))
	if err != nil {
		t.Fatalf("read audit file failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one audit record, got %d", len(lines))
	}

	var record audit.Record
	if err := common.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("unmarshal audit record failed: %v", err)
	}
	if record.Status != "error" {
		t.Fatalf("expected error audit status, got %q", record.Status)
	}
}

func TestRelayLogsAuditFinalizeFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(logDir, []byte("x"), 0o644); err != nil {
		t.Fatalf("write temp file failed: %v", err)
	}

	oldLogDir := *common.LogDir
	*common.LogDir = logDir
	t.Cleanup(func() {
		*common.LogDir = oldLogDir
	})

	var errBuf bytes.Buffer
	common.LogWriterMu.Lock()
	oldErrorWriter := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = &errBuf
	common.LogWriterMu.Unlock()
	t.Cleanup(func() {
		common.LogWriterMu.Lock()
		gin.DefaultErrorWriter = oldErrorWriter
		common.LogWriterMu.Unlock()
	})

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, "/v1/realtime", nil)
	c.Request = req
	c.Set(common.RequestIdKey, "req-audit-log-fail")

	Relay(c, types.RelayFormatOpenAIRealtime)

	if !strings.Contains(errBuf.String(), "audit finalize failed") {
		t.Fatalf("expected finalize failure to be logged, got %q", errBuf.String())
	}
}
