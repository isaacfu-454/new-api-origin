package audit

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

func TestDefaultAuditSetting(t *testing.T) {
	cfg := operation_setting.GetAuditSetting()
	if !cfg.Enabled {
		t.Fatalf("expected audit enabled by default")
	}
	if cfg.RetentionDays <= 0 {
		t.Fatalf("expected positive retention days")
	}
	if cfg.MaxTextBytes != 10*1024*1024 {
		t.Fatalf("expected default max text bytes 10MB, got %d", cfg.MaxTextBytes)
	}
	if cfg.MaxBodyBytes != 100*1024*1024 {
		t.Fatalf("expected default max body bytes 100MB, got %d", cfg.MaxBodyBytes)
	}
}

func TestAuditRecordRequiresCoreFields(t *testing.T) {
	r := &Record{}
	if err := r.Validate(); err == nil {
		t.Fatalf("expected validation error for incomplete record")
	}
}

func TestAuditRecordValidatePassesWithMinimalCoreFields(t *testing.T) {
	r := &Record{
		Type:      "relay_audit",
		Timestamp: "2026-04-24T10:00:00+08:00",
		RequestID: "req-1",
		Status:    "ok",
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("expected validation success, got %v", err)
	}
}

func TestAuditRecordMarshalOmitsOptionalSections(t *testing.T) {
	r := &Record{
		Type:      "relay_audit",
		Timestamp: "2026-04-24T10:00:00+08:00",
		RequestID: "req-1",
		Status:    "ok",
	}

	data, err := common.Marshal(r)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var payload map[string]any
	if err := common.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	optionalKeys := []string{
		"route",
		"subject",
		"channel",
		"request",
		"upstream_request",
		"response",
		"error",
		"timing",
	}
	for _, key := range optionalKeys {
		if _, ok := payload[key]; ok {
			t.Fatalf("expected %q to be omitted", key)
		}
	}
}

func TestGetAuditSettingNormalizesNonPositiveValues(t *testing.T) {
	cfg := operation_setting.GetAuditSetting()
	original := *cfg
	defer func() {
		*cfg = original
	}()

	cfg.RetentionDays = 0
	cfg.MaxTextBytes = -1
	cfg.MaxBodyBytes = 0
	cfg.MaxHeaderValueBytes = -1
	cfg.ArchiveTickMinutes = 0

	normalized := operation_setting.GetAuditSetting()
	if normalized.RetentionDays <= 0 {
		t.Fatalf("expected positive retention days, got %d", normalized.RetentionDays)
	}
	if normalized.MaxTextBytes != 10*1024*1024 {
		t.Fatalf("expected normalized max text bytes 10MB, got %d", normalized.MaxTextBytes)
	}
	if normalized.MaxBodyBytes != 100*1024*1024 {
		t.Fatalf("expected normalized max body bytes 100MB, got %d", normalized.MaxBodyBytes)
	}
	if normalized.MaxHeaderValueBytes <= 0 {
		t.Fatalf("expected positive max header value bytes, got %d", normalized.MaxHeaderValueBytes)
	}
	if normalized.ArchiveTickMinutes <= 0 {
		t.Fatalf("expected positive archive tick minutes, got %d", normalized.ArchiveTickMinutes)
	}
}

func TestAuditRecordMarshalPersistsRedactedClientRequestSnapshot(t *testing.T) {
	r := &Record{
		Type:      "relay_audit",
		Timestamp: "2026-04-24T10:00:00+08:00",
		RequestID: "req-1",
		Status:    "ok",
		Request: &RequestInfo{
			Model: "gpt-4o-mini",
			Headers: map[string]string{
				"Authorization": "[REDACTED]",
				"Content-Type":  "application/json",
			},
			Body: &RequestBody{
				JSON: map[string]any{
					"api_key": "[REDACTED]",
					"prompt":  "hi",
				},
			},
		},
	}

	data, err := common.Marshal(r)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var payload map[string]any
	if err := common.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	request, ok := payload["request"].(map[string]any)
	if !ok {
		t.Fatalf("expected request object, got %#v", payload["request"])
	}
	if request["model"] != "gpt-4o-mini" {
		t.Fatalf("expected model preserved, got %#v", request["model"])
	}
	headers, ok := request["headers"].(map[string]any)
	if !ok {
		t.Fatalf("expected headers object, got %#v", request["headers"])
	}
	if headers["Authorization"] != "[REDACTED]" {
		t.Fatalf("expected redacted authorization, got %#v", headers["Authorization"])
	}
	body, ok := request["body"].(map[string]any)
	if !ok {
		t.Fatalf("expected body object, got %#v", request["body"])
	}
	jsonBody, ok := body["json"].(map[string]any)
	if !ok {
		t.Fatalf("expected json body object, got %#v", body["json"])
	}
	if jsonBody["api_key"] != "[REDACTED]" {
		t.Fatalf("expected redacted api_key, got %#v", jsonBody["api_key"])
	}
}
