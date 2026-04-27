package operation_setting

import "github.com/QuantumNous/new-api/setting/config"

const (
	defaultAuditRetentionDays       = 30
	defaultAuditMaxTextBytes        = 10 * 1024 * 1024
	defaultAuditMaxBodyBytes        = 100 * 1024 * 1024
	defaultAuditMaxHeaderValueBytes = 1024
	defaultAuditArchiveTickMinutes  = 10
)

type AuditSetting struct {
	Enabled              bool   `json:"enabled"`
	RetentionDays        int    `json:"retention_days"`
	MaxTextBytes         int    `json:"max_text_bytes"`
	MaxBodyBytes         int    `json:"max_body_bytes"`
	MaxHeaderValueBytes  int    `json:"max_header_value_bytes"`
	ArchiveTickMinutes   int    `json:"archive_tick_minutes"`
	UploadEnabled        bool   `json:"upload_enabled"`
	UploaderProvider     string `json:"uploader_provider"`
	VerifyUploadedObject bool   `json:"verify_uploaded_object"`
}

var auditSetting = AuditSetting{
	Enabled:              true,
	RetentionDays:        defaultAuditRetentionDays,
	MaxTextBytes:         defaultAuditMaxTextBytes,
	MaxBodyBytes:         defaultAuditMaxBodyBytes,
	MaxHeaderValueBytes:  defaultAuditMaxHeaderValueBytes,
	ArchiveTickMinutes:   defaultAuditArchiveTickMinutes,
	UploadEnabled:        false,
	UploaderProvider:     "",
	VerifyUploadedObject: true,
}

func init() {
	config.GlobalConfig.Register("audit_setting", &auditSetting)
}

func (s *AuditSetting) Normalize() {
	if s.RetentionDays <= 0 {
		s.RetentionDays = defaultAuditRetentionDays
	}
	if s.MaxTextBytes <= 0 {
		s.MaxTextBytes = defaultAuditMaxTextBytes
	}
	if s.MaxBodyBytes <= 0 {
		s.MaxBodyBytes = defaultAuditMaxBodyBytes
	}
	if s.MaxHeaderValueBytes <= 0 {
		s.MaxHeaderValueBytes = defaultAuditMaxHeaderValueBytes
	}
	if s.ArchiveTickMinutes <= 0 {
		s.ArchiveTickMinutes = defaultAuditArchiveTickMinutes
	}
}

func GetAuditSetting() *AuditSetting {
	auditSetting.Normalize()
	return &auditSetting
}
