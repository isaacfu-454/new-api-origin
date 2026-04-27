package audit

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

func TestArchiveMetaTransitions(t *testing.T) {
	meta := Meta{Status: StatusActive}
	meta.MarkCompressed("sha-a")
	meta.MarkUploaded("oss://bucket/key")
	meta.MarkVerified()
	if meta.Status != StatusVerified {
		t.Fatalf("expected verified status, got %q", meta.Status)
	}
	if meta.SHA256 != "sha-a" {
		t.Fatalf("expected checksum persisted, got %#v", meta)
	}
	if meta.ObjectKey != "oss://bucket/key" {
		t.Fatalf("expected object key persisted, got %#v", meta)
	}
}

func TestCleanerDeletesOnlyVerifiedExpiredFiles(t *testing.T) {
	dir := t.TempDir()
	createAuditFixture(t, dir, "20260420", StatusVerified)
	createAuditFixture(t, dir, "20260421", StatusUploaded)

	deleted, err := CleanupExpired(dir, 2, time.Date(2026, 4, 24, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("expected one deleted day, got %d", deleted)
	}
	if _, err := os.Stat(filepath.Join(dir, "audit-20260420.log")); !os.IsNotExist(err) {
		t.Fatalf("expected verified expired log removed, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "audit-20260421.log")); err != nil {
		t.Fatalf("expected uploaded-only log preserved, err=%v", err)
	}
}

func TestMaintainArchiveSkipsTodayFile(t *testing.T) {
	dir := t.TempDir()
	cfg := operation_setting.GetAuditSetting()
	original := *cfg
	*cfg = original
	cfg.Enabled = true
	cfg.UploadEnabled = false
	cfg.RetentionDays = 30
	t.Cleanup(func() {
		*cfg = original
	})

	now := time.Date(2026, 4, 24, 10, 0, 0, 0, time.Local)
	yesterday := now.AddDate(0, 0, -1)
	if err := os.WriteFile(DayLogPath(dir, yesterday), []byte("yesterday"), 0o644); err != nil {
		t.Fatalf("write yesterday log failed: %v", err)
	}
	if err := os.WriteFile(DayLogPath(dir, now), []byte("today"), 0o644); err != nil {
		t.Fatalf("write today log failed: %v", err)
	}

	if err := MaintainArchive(context.Background(), dir, now, nil); err != nil {
		t.Fatalf("maintain archive failed: %v", err)
	}

	if _, err := os.Stat(DayArchivePath(dir, yesterday)); err != nil {
		t.Fatalf("expected yesterday archive created, err=%v", err)
	}
	if _, err := os.Stat(DayArchivePath(dir, now)); !os.IsNotExist(err) {
		t.Fatalf("expected today archive skipped, err=%v", err)
	}

	meta, err := ReadMeta(dir, yesterday)
	if err != nil {
		t.Fatalf("read yesterday meta failed: %v", err)
	}
	if meta.Status != StatusCompressed {
		t.Fatalf("expected yesterday meta compressed, got %#v", meta)
	}
}

func TestUploadDayMarksVerifiedAfterUploaderSucceeds(t *testing.T) {
	dir := t.TempDir()
	cfg := operation_setting.GetAuditSetting()
	original := *cfg
	*cfg = original
	cfg.VerifyUploadedObject = true
	t.Cleanup(func() {
		*cfg = original
	})

	oldNodeName := common.NodeName
	common.NodeName = "node-a"
	t.Cleanup(func() {
		common.NodeName = oldNodeName
	})

	day := time.Date(2026, 4, 23, 0, 0, 0, 0, time.Local)
	archivePath := DayArchivePath(dir, day)
	if err := os.WriteFile(archivePath, []byte("archive"), 0o644); err != nil {
		t.Fatalf("write archive failed: %v", err)
	}
	meta := &Meta{Status: StatusCompressed, SHA256: "sha-a"}
	if err := WriteMeta(dir, day, meta); err != nil {
		t.Fatalf("write meta failed: %v", err)
	}

	uploader := &uploaderStub{}
	if err := UploadDay(context.Background(), dir, day, uploader); err != nil {
		t.Fatalf("upload day failed: %v", err)
	}

	if uploader.uploadCalls != 1 {
		t.Fatalf("expected one upload call, got %d", uploader.uploadCalls)
	}
	if uploader.verifyCalls != 1 {
		t.Fatalf("expected one verify call, got %d", uploader.verifyCalls)
	}
	if !strings.Contains(uploader.lastObjectKey, filepath.Join("node-a", "20260423")) {
		t.Fatalf("unexpected object key: %q", uploader.lastObjectKey)
	}

	storedMeta, err := ReadMeta(dir, day)
	if err != nil {
		t.Fatalf("read stored meta failed: %v", err)
	}
	if storedMeta.Status != StatusVerified {
		t.Fatalf("expected verified meta after upload, got %#v", storedMeta)
	}
	if storedMeta.ObjectKey == "" {
		t.Fatalf("expected object key persisted, got %#v", storedMeta)
	}
}

type uploaderStub struct {
	uploadCalls   int
	verifyCalls   int
	lastObjectKey string
}

func (u *uploaderStub) Upload(_ context.Context, localPath string, objectKey string) (UploadResult, error) {
	u.uploadCalls++
	u.lastObjectKey = objectKey
	if _, err := os.Stat(localPath); err != nil {
		return UploadResult{}, err
	}
	return UploadResult{ObjectKey: objectKey}, nil
}

func (u *uploaderStub) Verify(_ context.Context, objectKey string, checksum string) error {
	u.verifyCalls++
	if objectKey == "" {
		return os.ErrInvalid
	}
	if checksum == "" {
		return os.ErrInvalid
	}
	return nil
}

func createAuditFixture(t *testing.T, dir string, day string, status string) {
	t.Helper()
	ts, err := time.ParseInLocation("20060102", day, time.Local)
	if err != nil {
		t.Fatalf("parse day failed: %v", err)
	}
	for _, path := range []string{DayLogPath(dir, ts), DayArchivePath(dir, ts)} {
		if err := os.WriteFile(path, []byte("fixture"), 0o644); err != nil {
			t.Fatalf("write fixture failed: %v", err)
		}
	}
	meta := &Meta{Status: status}
	if err := WriteMeta(dir, ts, meta); err != nil {
		t.Fatalf("write meta failed: %v", err)
	}
}
