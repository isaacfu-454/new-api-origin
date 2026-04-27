package audit

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/klauspost/compress/zstd"
)

const (
	StatusActive     = "active"
	StatusCompressed = "compressed"
	StatusUploaded   = "uploaded"
	StatusVerified   = "verified"
	StatusDeleted    = "deleted"
)

type Meta struct {
	Status     string `json:"status,omitempty"`
	SHA256     string `json:"sha256,omitempty"`
	ObjectKey  string `json:"object_key,omitempty"`
	UploadedAt string `json:"uploaded_at,omitempty"`
	VerifiedAt string `json:"verified_at,omitempty"`
	DeletedAt  string `json:"deleted_at,omitempty"`
	LastError  string `json:"last_error,omitempty"`
}

type UploadResult struct {
	ObjectKey string
}

type Uploader interface {
	Upload(ctx context.Context, localPath string, objectKey string) (UploadResult, error)
	Verify(ctx context.Context, objectKey string, checksum string) error
}

func (m *Meta) MarkCompressed(checksum string) {
	if m == nil {
		return
	}
	m.Status = StatusCompressed
	m.SHA256 = strings.TrimSpace(checksum)
	m.LastError = ""
}

func (m *Meta) MarkUploaded(objectKey string) {
	if m == nil {
		return
	}
	m.Status = StatusUploaded
	m.ObjectKey = strings.TrimSpace(objectKey)
	m.UploadedAt = time.Now().Format(time.RFC3339)
	m.LastError = ""
}

func (m *Meta) MarkVerified() {
	if m == nil {
		return
	}
	m.Status = StatusVerified
	m.VerifiedAt = time.Now().Format(time.RFC3339)
	m.LastError = ""
}

func (m *Meta) MarkDeleted() {
	if m == nil {
		return
	}
	m.Status = StatusDeleted
	m.DeletedAt = time.Now().Format(time.RFC3339)
	m.LastError = ""
}

func (m *Meta) MarkError(err error) {
	if m == nil || err == nil {
		return
	}
	m.LastError = err.Error()
}

func AuditBaseDir() string {
	return filepath.Join(*common.LogDir, "audit")
}

func DayLogPath(baseDir string, day time.Time) string {
	return filepath.Join(baseDir, fmt.Sprintf("audit-%s.log", day.Format("20060102")))
}

func DayArchivePath(baseDir string, day time.Time) string {
	return filepath.Join(baseDir, fmt.Sprintf("audit-%s.log.tar.zst", day.Format("20060102")))
}

func DayMetaPath(baseDir string, day time.Time) string {
	return filepath.Join(baseDir, fmt.Sprintf("audit-%s.meta.json", day.Format("20060102")))
}

func ReadMeta(baseDir string, day time.Time) (*Meta, error) {
	path := DayMetaPath(baseDir, day)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Meta{Status: StatusActive}, nil
		}
		return nil, err
	}
	var meta Meta
	if err := common.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	if strings.TrimSpace(meta.Status) == "" {
		meta.Status = StatusActive
	}
	return &meta, nil
}

func WriteMeta(baseDir string, day time.Time, meta *Meta) error {
	if meta == nil {
		return nil
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}
	data, err := common.Marshal(meta)
	if err != nil {
		return err
	}
	return os.WriteFile(DayMetaPath(baseDir, day), data, 0o644)
}

func CompressDay(baseDir string, day time.Time) (string, string, error) {
	logPath := DayLogPath(baseDir, day)
	archivePath := DayArchivePath(baseDir, day)

	source, err := os.Open(logPath)
	if err != nil {
		return "", "", err
	}
	defer source.Close()

	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return "", "", err
	}

	out, err := os.Create(archivePath)
	if err != nil {
		return "", "", err
	}
	defer out.Close()

	hasher := sha256.New()
	multiWriter := io.MultiWriter(out, hasher)
	encoder, err := zstd.NewWriter(multiWriter)
	if err != nil {
		return "", "", err
	}
	defer encoder.Close()

	tarWriter := tar.NewWriter(encoder)
	defer tarWriter.Close()

	stat, err := source.Stat()
	if err != nil {
		return "", "", err
	}
	header := &tar.Header{
		Name:    filepath.Base(logPath),
		Mode:    0o644,
		Size:    stat.Size(),
		ModTime: stat.ModTime(),
	}
	if err := tarWriter.WriteHeader(header); err != nil {
		return "", "", err
	}
	if _, err := io.Copy(tarWriter, source); err != nil {
		return "", "", err
	}
	if err := tarWriter.Close(); err != nil {
		return "", "", err
	}
	if err := encoder.Close(); err != nil {
		return "", "", err
	}

	return archivePath, hex.EncodeToString(hasher.Sum(nil)), nil
}

func UploadDay(ctx context.Context, baseDir string, day time.Time, uploader Uploader) error {
	if uploader == nil {
		return nil
	}
	meta, err := ReadMeta(baseDir, day)
	if err != nil {
		return err
	}
	archivePath := DayArchivePath(baseDir, day)
	if meta.Status != StatusCompressed && meta.Status != StatusUploaded {
		return nil
	}
	objectKey := filepath.Join(common.NodeName, day.Format("20060102"), filepath.Base(archivePath))
	result, err := uploader.Upload(ctx, archivePath, objectKey)
	if err != nil {
		meta.MarkError(err)
		_ = WriteMeta(baseDir, day, meta)
		return err
	}
	meta.MarkUploaded(result.ObjectKey)
	if err := WriteMeta(baseDir, day, meta); err != nil {
		return err
	}
	cfg := operation_setting.GetAuditSetting()
	if cfg.VerifyUploadedObject {
		if err := uploader.Verify(ctx, meta.ObjectKey, meta.SHA256); err != nil {
			meta.MarkError(err)
			_ = WriteMeta(baseDir, day, meta)
			return err
		}
		meta.MarkVerified()
		return WriteMeta(baseDir, day, meta)
	}
	return nil
}

func CleanupExpired(baseDir string, retentionDays int, now time.Time) (int, error) {
	if retentionDays <= 0 {
		retentionDays = operation_setting.GetAuditSetting().RetentionDays
	}
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}

	deleted := 0
	cutoff := now.AddDate(0, 0, -retentionDays)
	for _, entry := range entries {
		day, ok := parseAuditDay(entry.Name())
		if !ok || !day.Before(startOfDay(cutoff)) {
			continue
		}
		meta, err := ReadMeta(baseDir, day)
		if err != nil {
			return deleted, err
		}
		if meta.Status != StatusVerified {
			continue
		}
		for _, path := range []string{DayLogPath(baseDir, day), DayArchivePath(baseDir, day)} {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return deleted, err
			}
		}
		meta.MarkDeleted()
		if err := WriteMeta(baseDir, day, meta); err != nil {
			return deleted, err
		}
		deleted++
	}
	return deleted, nil
}

func MaintainArchive(ctx context.Context, baseDir string, now time.Time, uploader Uploader) error {
	cfg := operation_setting.GetAuditSetting()
	if !cfg.Enabled {
		return nil
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}

	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return err
	}
	today := startOfDay(now)
	for _, entry := range entries {
		day, ok := parseAuditDay(entry.Name())
		if !ok || !day.Before(today) {
			continue
		}
		meta, err := ReadMeta(baseDir, day)
		if err != nil {
			return err
		}
		archivePath := DayArchivePath(baseDir, day)
		if meta.Status == StatusActive {
			if _, statErr := os.Stat(archivePath); errors.Is(statErr, os.ErrNotExist) {
				_, checksum, compressErr := CompressDay(baseDir, day)
				if compressErr != nil {
					meta.MarkError(compressErr)
					_ = WriteMeta(baseDir, day, meta)
					continue
				}
				meta.MarkCompressed(checksum)
				if err := WriteMeta(baseDir, day, meta); err != nil {
					return err
				}
			}
		}
		if cfg.UploadEnabled && uploader != nil && (meta.Status == StatusCompressed || meta.Status == StatusUploaded) {
			if err := UploadDay(ctx, baseDir, day, uploader); err != nil {
				continue
			}
		}
	}
	_, err = CleanupExpired(baseDir, cfg.RetentionDays, now)
	return err
}

func parseAuditDay(name string) (time.Time, bool) {
	if !strings.HasPrefix(name, "audit-") {
		return time.Time{}, false
	}
	if len(name) < len("audit-20060102") {
		return time.Time{}, false
	}
	dayPart := name[len("audit-") : len("audit-")+8]
	day, err := time.ParseInLocation("20060102", dayPart, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return startOfDay(day), true
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
