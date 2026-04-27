package audit

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/gin-gonic/gin"
)

func TestFinalizePersistsMultipartRequestAndStreamSummaryToJSONL(t *testing.T) {
	gin.SetMode(gin.TestMode)

	bodyBuf := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuf)
	if err := writer.WriteField("model", "whisper-1"); err != nil {
		t.Fatalf("write model field failed: %v", err)
	}
	if err := writer.WriteField("api_key", "secret-value"); err != nil {
		t.Fatalf("write secret field failed: %v", err)
	}
	filePart, err := writer.CreateFormFile("file", "sample.wav")
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	if _, err := filePart.Write([]byte("audio-bytes")); err != nil {
		t.Fatalf("write file content failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer failed: %v", err)
	}

	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/v1/audio/transcriptions", bytes.NewReader(bodyBuf.Bytes()))
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer abc")
	req.Header.Set("X-Trace-Id", "trace-123")
	ginCtx.Request = req
	ginCtx.Set(common.RequestIdKey, "req-e2e")

	logDir := t.TempDir()
	auditCtx := NewContext(Config{NodeName: "node-a", RequestID: "req-e2e"}, NewWriter(logDir))
	if err := auditCtx.CaptureClientRequest(ginCtx, &dto.AudioRequest{Model: "whisper-1"}); err != nil {
		t.Fatalf("capture client request failed: %v", err)
	}
	auditCtx.CaptureStreamSummary(StreamSummary{
		Text:            "partial transcript",
		FinishReason:    "stop",
		StreamEndReason: "done",
	})
	auditCtx.CaptureResponseStatus(http.StatusOK)
	auditCtx.MarkStatus("ok")

	if err := auditCtx.Finalize(); err != nil {
		t.Fatalf("finalize failed: %v", err)
	}

	record := readSingleAuditRecord(t, logDir)
	if record.Request == nil || record.Request.Body == nil {
		t.Fatal("expected request snapshot persisted")
	}
	if record.Request.Headers["Authorization"] != "[REDACTED]" {
		t.Fatalf("expected authorization redacted, got %#v", record.Request.Headers)
	}
	if record.Request.Headers["X-Trace-Id"] != "trace-123" {
		t.Fatalf("expected trace header preserved, got %#v", record.Request.Headers)
	}
	if record.Request.Body.RawBody != "" {
		t.Fatalf("expected multipart raw body omitted, got %q", record.Request.Body.RawBody)
	}
	if len(record.Request.Body.Files) != 1 {
		t.Fatalf("expected one multipart file entry, got %+v", record.Request.Body.Files)
	}
	if record.Request.Body.Files[0].Name != "sample.wav" {
		t.Fatalf("expected multipart filename persisted, got %+v", record.Request.Body.Files[0])
	}
	if value, ok := record.Request.Body.JSON["api_key"]; !ok || value != "[REDACTED]" {
		t.Fatalf("expected multipart secret field masked, got %#v", record.Request.Body.JSON)
	}
	if record.Response == nil || record.Response.Stream == nil {
		t.Fatal("expected stream summary persisted")
	}
	if record.Response.Stream.Text != "partial transcript" || record.Response.Stream.StreamEndReason != "done" {
		t.Fatalf("unexpected persisted stream summary: %#v", record.Response.Stream)
	}
}

func TestFinalizePersistsChatRequestWithImageContentToJSONL(t *testing.T) {
	gin.SetMode(gin.TestMode)

	body := []byte(`{
		"model":"gpt-4o-mini",
		"messages":[
			{
				"role":"user",
				"content":[
					{"type":"text","text":"describe this image"},
					{"type":"image_url","image_url":{"url":"https://example.com/cat.png","detail":"high"}}
				]
			}
		]
	}`)

	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer abc")
	req.Header.Set("X-Trace-Id", "trace-image")
	ginCtx.Request = req
	ginCtx.Set(common.RequestIdKey, "req-chat-image")

	logDir := t.TempDir()
	auditCtx := NewContext(Config{NodeName: "node-a", RequestID: "req-chat-image"}, NewWriter(logDir))
	if err := auditCtx.CaptureClientRequest(ginCtx, &dto.GeneralOpenAIRequest{Model: "gpt-4o-mini"}); err != nil {
		t.Fatalf("capture client request failed: %v", err)
	}
	auditCtx.CaptureResponseStatus(http.StatusOK)
	auditCtx.MarkStatus("ok")

	if err := auditCtx.Finalize(); err != nil {
		t.Fatalf("finalize failed: %v", err)
	}

	record := readSingleAuditRecord(t, logDir)
	if record.Request == nil || record.Request.Body == nil {
		t.Fatal("expected request snapshot persisted")
	}
	if record.Request.Headers["Authorization"] != "[REDACTED]" {
		t.Fatalf("expected authorization redacted, got %#v", record.Request.Headers)
	}
	if record.Request.Headers["X-Trace-Id"] != "trace-image" {
		t.Fatalf("expected trace header preserved, got %#v", record.Request.Headers)
	}
	if record.Request.Model != "gpt-4o-mini" {
		t.Fatalf("expected model persisted, got %#v", record.Request.Model)
	}

	messages, ok := record.Request.Body.JSON["messages"].([]any)
	if !ok || len(messages) != 1 {
		t.Fatalf("expected one message entry, got %#v", record.Request.Body.JSON["messages"])
	}
	message, ok := messages[0].(map[string]any)
	if !ok {
		t.Fatalf("expected message object, got %#v", messages[0])
	}
	if message["role"] != "user" {
		t.Fatalf("expected user role, got %#v", message["role"])
	}

	content, ok := message["content"].([]any)
	if !ok || len(content) != 2 {
		t.Fatalf("expected text and image content entries, got %#v", message["content"])
	}

	textPart, ok := content[0].(map[string]any)
	if !ok {
		t.Fatalf("expected first content part object, got %#v", content[0])
	}
	if textPart["type"] != "text" || textPart["text"] != "describe this image" {
		t.Fatalf("unexpected text content part: %#v", textPart)
	}

	imagePart, ok := content[1].(map[string]any)
	if !ok {
		t.Fatalf("expected second content part object, got %#v", content[1])
	}
	if imagePart["type"] != "image_url" {
		t.Fatalf("expected image_url content type, got %#v", imagePart["type"])
	}
	imageURL, ok := imagePart["image_url"].(map[string]any)
	if !ok {
		t.Fatalf("expected image_url object, got %#v", imagePart["image_url"])
	}
	if imageURL["url"] != "https://example.com/cat.png" {
		t.Fatalf("expected image url preserved, got %#v", imageURL["url"])
	}
	if imageURL["detail"] != "high" {
		t.Fatalf("expected image detail preserved, got %#v", imageURL["detail"])
	}
}

func readSingleAuditRecord(t *testing.T, dir string) Record {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read audit dir failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one audit file, got %d", len(entries))
	}

	data, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("read audit file failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected exactly one jsonl record, got %d", len(lines))
	}

	var record Record
	if err := common.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("unmarshal audit record failed: %v", err)
	}
	return record
}
