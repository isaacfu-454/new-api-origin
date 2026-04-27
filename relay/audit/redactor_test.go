package audit

import (
	"bytes"
	"encoding/hex"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
)

func TestRedactHeadersMasksSecrets(t *testing.T) {
	headers := map[string]string{
		"Authorization": "Bearer abc",
		"X-Api-Key":     "secret",
		"api-key":       "another-secret",
		"Cookie":        "session=abc",
		"Set-Cookie":    "session=def",
		"X-Secret-Id":   "hidden",
		"Content-Type":  "application/json",
	}

	got := RedactHeaders(headers, 64)

	for _, key := range []string{"Authorization", "X-Api-Key", "api-key", "Cookie", "Set-Cookie", "X-Secret-Id"} {
		if got[key] == headers[key] {
			t.Fatalf("expected %s to be masked", key)
		}
		if got[key] == "" {
			t.Fatalf("expected %s to keep a masked marker", key)
		}
	}
	if got["Content-Type"] != "application/json" {
		t.Fatalf("expected content-type preserved, got %q", got["Content-Type"])
	}
}

func TestRedactMultipartKeepsFileMetadataOnly(t *testing.T) {
	body := RequestBody{
		RawBody: "must be removed",
		JSON: map[string]any{
			"prompt": "draw a cat",
		},
		Files: []FileMeta{
			{
				FieldName: "image",
				Name:      "a.png",
				MimeType:  "image/png",
				Size:      12,
				SHA256:    "abc",
			},
		},
	}

	got := RedactRequestBody(body, 128, 256)

	if got.RawBody != "" {
		t.Fatalf("expected raw body cleared for multipart, got %q", got.RawBody)
	}
	if len(got.Files) != 1 {
		t.Fatalf("expected one file entry, got %d", len(got.Files))
	}
	if got.Files[0].Name != "a.png" || got.Files[0].MimeType != "image/png" || got.Files[0].Size != 12 {
		t.Fatalf("expected file metadata preserved, got %+v", got.Files[0])
	}
}

func TestBuildClientRequestSnapshotRedactsHeadersAndMultipartBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	bodyBuf := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuf)
	if err := writer.WriteField("prompt", "draw a cat"); err != nil {
		t.Fatalf("write prompt failed: %v", err)
	}
	part, err := writer.CreateFormFile("image", "cat.png")
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	if _, err := part.Write([]byte("file-bytes")); err != nil {
		t.Fatalf("write file content failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer failed: %v", err)
	}

	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/v1/images/edits", bytes.NewReader(bodyBuf.Bytes()))
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer abc")
	req.Header.Set("X-Trace-Id", "trace-123")
	ginCtx.Request = req

	storage, err := common.GetBodyStorage(ginCtx)
	if err != nil {
		t.Fatalf("get body storage failed: %v", err)
	}

	snapshot, err := BuildClientRequestSnapshot(ginCtx, nil, storage, RedactConfig{
		MaxHeaderValueBytes: 64,
		MaxTextBytes:        128,
		MaxBodyBytes:        256,
	})
	if err != nil {
		t.Fatalf("build snapshot failed: %v", err)
	}

	if snapshot.Headers["Authorization"] == "Bearer abc" {
		t.Fatalf("expected authorization to be masked")
	}
	if snapshot.Headers["X-Trace-Id"] != "trace-123" {
		t.Fatalf("expected x-trace-id preserved, got %q", snapshot.Headers["X-Trace-Id"])
	}
	if snapshot.Body.RawBody != "" {
		t.Fatalf("expected multipart raw body removed, got %q", snapshot.Body.RawBody)
	}
	if len(snapshot.Body.Files) != 1 || snapshot.Body.Files[0].Name != "cat.png" {
		t.Fatalf("expected multipart file metadata, got %+v", snapshot.Body.Files)
	}
}

func TestBuildClientRequestSnapshotJSONParseFailureUsesSafePlaceholder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	body := []byte(`{"api_key":"secret-value","nested":{"password":"top-secret"},"tail":"`)
	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ginCtx.Request = req

	storage, err := common.GetBodyStorage(ginCtx)
	if err != nil {
		t.Fatalf("get body storage failed: %v", err)
	}

	snapshot, err := BuildClientRequestSnapshot(ginCtx, nil, storage, RedactConfig{
		MaxHeaderValueBytes: 64,
		MaxTextBytes:        16,
		MaxBodyBytes:        24,
	})
	if err != nil {
		t.Fatalf("build snapshot failed: %v", err)
	}

	if snapshot.Body.RawBody != "" {
		t.Fatalf("expected no raw body fallback for invalid json, got %q", snapshot.Body.RawBody)
	}
	if len(snapshot.Body.JSON) == 0 {
		t.Fatal("expected safe placeholder json body")
	}
	if snapshot.Body.JSON["type"] != "unparsed_json" {
		t.Fatalf("expected unparsed_json placeholder, got %#v", snapshot.Body.JSON["type"])
	}
	if snapshot.Body.JSON["reason"] == nil {
		t.Fatal("expected placeholder reason")
	}
	if payload := stringifyValue(snapshot.Body.JSON); bytes.Contains([]byte(payload), []byte("secret-value")) {
		t.Fatalf("expected placeholder to avoid leaking secret, got %q", payload)
	}
}

func TestBuildClientRequestSnapshotDefaultAuditSettingKeepsLargeJSONBodyParsed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := operation_setting.GetAuditSetting()
	prompt := strings.Repeat("a", 128*1024)
	body := []byte(`{"model":"gpt-4o","messages":[{"role":"user","content":"` + prompt + `"}]}`)

	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ginCtx.Request = req

	storage, err := common.GetBodyStorage(ginCtx)
	if err != nil {
		t.Fatalf("get body storage failed: %v", err)
	}

	snapshot, err := BuildClientRequestSnapshot(ginCtx, nil, storage, RedactConfig{
		MaxHeaderValueBytes: cfg.MaxHeaderValueBytes,
		MaxTextBytes:        cfg.MaxTextBytes,
		MaxBodyBytes:        cfg.MaxBodyBytes,
	})
	if err != nil {
		t.Fatalf("build snapshot failed: %v", err)
	}

	if snapshot.Body.JSON["type"] == "unparsed_json" {
		t.Fatalf("expected large json body to remain parsed under default audit setting")
	}
	messages, ok := snapshot.Body.JSON["messages"].([]any)
	if !ok || len(messages) != 1 {
		t.Fatalf("expected one message entry, got %#v", snapshot.Body.JSON["messages"])
	}
	message, ok := messages[0].(map[string]any)
	if !ok {
		t.Fatalf("expected message object, got %#v", messages[0])
	}
	if content, _ := message["content"].(string); len(content) != len(prompt) {
		t.Fatalf("expected prompt content length %d, got %d", len(prompt), len(content))
	}
}

func TestBuildClientRequestSnapshotSkipsHashForLargeMultipartFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	bodyBuf := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuf)
	part, err := writer.CreateFormFile("image", "huge.bin")
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	largeContent := bytes.Repeat([]byte("a"), auditMultipartFileHashMaxBytes+1)
	if _, err := part.Write(largeContent); err != nil {
		t.Fatalf("write file content failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer failed: %v", err)
	}

	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/v1/images/edits", bytes.NewReader(bodyBuf.Bytes()))
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ginCtx.Request = req

	storage, err := common.GetBodyStorage(ginCtx)
	if err != nil {
		t.Fatalf("get body storage failed: %v", err)
	}

	snapshot, err := BuildClientRequestSnapshot(ginCtx, nil, storage, RedactConfig{
		MaxHeaderValueBytes: 64,
		MaxTextBytes:        128,
		MaxBodyBytes:        256,
	})
	if err != nil {
		t.Fatalf("build snapshot failed: %v", err)
	}

	if len(snapshot.Body.Files) != 1 {
		t.Fatalf("expected one file entry, got %d", len(snapshot.Body.Files))
	}
	if snapshot.Body.Files[0].SHA256 != "" {
		t.Fatalf("expected large file hash to be skipped, got %q", snapshot.Body.Files[0].SHA256)
	}
}

func TestBuildClientRequestSnapshotHashesSmallMultipartFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	bodyBuf := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuf)
	part, err := writer.CreateFormFile("image", "small.bin")
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	content := []byte("hash-me")
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write file content failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer failed: %v", err)
	}

	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/v1/images/edits", bytes.NewReader(bodyBuf.Bytes()))
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ginCtx.Request = req

	storage, err := common.GetBodyStorage(ginCtx)
	if err != nil {
		t.Fatalf("get body storage failed: %v", err)
	}

	snapshot, err := BuildClientRequestSnapshot(ginCtx, nil, storage, RedactConfig{
		MaxHeaderValueBytes: 64,
		MaxTextBytes:        128,
		MaxBodyBytes:        256,
	})
	if err != nil {
		t.Fatalf("build snapshot failed: %v", err)
	}

	if len(snapshot.Body.Files) != 1 {
		t.Fatalf("expected one file entry, got %d", len(snapshot.Body.Files))
	}
	expectedHash := "4d11186aed035cc624d553e10db358492c84a7cd6b9670d92123c144930450aa"
	if snapshot.Body.Files[0].SHA256 != expectedHash {
		t.Fatalf("expected file hash %s, got %s", expectedHash, snapshot.Body.Files[0].SHA256)
	}
}

func stringifyValue(v any) string {
	data, err := common.Marshal(v)
	if err != nil {
		return hex.EncodeToString([]byte("marshal-error"))
	}
	return string(data)
}
