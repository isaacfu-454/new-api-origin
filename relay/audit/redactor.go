package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/gin-gonic/gin"
)

const auditMultipartFileHashMaxBytes = 1 << 20

var maskedHeaderKeys = []string{
	"authorization",
	"x-api-key",
	"api-key",
	"cookie",
	"set-cookie",
}

type RedactConfig struct {
	MaxHeaderValueBytes int
	MaxTextBytes        int
	MaxBodyBytes        int
}

type FileMeta struct {
	FieldName string `json:"field_name,omitempty"`
	Name      string `json:"name,omitempty"`
	MimeType  string `json:"mime_type,omitempty"`
	Size      int64  `json:"size,omitempty"`
	SHA256    string `json:"sha256,omitempty"`
}

type RequestBody struct {
	RawBody string         `json:"raw_body,omitempty"`
	JSON    map[string]any `json:"json,omitempty"`
	Files   []FileMeta     `json:"files,omitempty"`
}

type ClientRequestSnapshot struct {
	Method  string            `json:"method,omitempty"`
	Path    string            `json:"path,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    RequestBody       `json:"body,omitempty"`
}

func RedactHeaders(in map[string]string, maxValueBytes int) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		if shouldMaskKey(key) {
			out[key] = "[REDACTED]"
			continue
		}
		out[key] = truncateUTF8(value, maxValueBytes)
	}
	return out
}

func RedactJSONBytes(body []byte, cfg RedactConfig) (map[string]any, error) {
	if len(body) == 0 {
		return nil, nil
	}
	limited := limitBytes(body, cfg.MaxBodyBytes)
	var payload map[string]any
	if err := common.Unmarshal(limited, &payload); err != nil {
		return nil, err
	}
	return redactJSONObject(payload, cfg.MaxTextBytes), nil
}

func RedactRequestBody(body RequestBody, maxTextBytes, maxBodyBytes int) RequestBody {
	body.RawBody = truncateUTF8(body.RawBody, minPositive(maxTextBytes, maxBodyBytes))
	if len(body.JSON) > 0 {
		body.JSON = redactJSONObject(body.JSON, maxTextBytes)
	}
	if len(body.Files) > 0 {
		body.RawBody = ""
	}
	return body
}

func BuildClientRequestSnapshot(c *gin.Context, req dto.Request, storage common.BodyStorage, cfg RedactConfig) (ClientRequestSnapshot, error) {
	var headers map[string]string
	if c != nil && c.Request != nil {
		headers = RedactHeaders(flattenHeaders(c.Request.Header), cfg.MaxHeaderValueBytes)
	}
	snapshot := ClientRequestSnapshot{Headers: headers}
	if c != nil && c.Request != nil {
		snapshot.Method = c.Request.Method
		if c.Request.URL != nil {
			snapshot.Path = c.Request.URL.Path
		}
	}
	if c == nil || c.Request == nil || storage == nil {
		return snapshot, nil
	}

	contentType := c.Request.Header.Get("Content-Type")
	switch {
	case strings.Contains(contentType, gin.MIMEMultipartPOSTForm):
		body, err := buildMultipartRequestBody(c, cfg)
		if err != nil {
			return snapshot, err
		}
		snapshot.Body = RedactRequestBody(body, cfg.MaxTextBytes, cfg.MaxBodyBytes)
	case strings.HasPrefix(contentType, gin.MIMEJSON):
		bodyBytes, err := storage.Bytes()
		if err != nil {
			return snapshot, err
		}
		jsonBody, err := RedactJSONBytes(bodyBytes, cfg)
		if err != nil {
			snapshot.Body = safeUnparsedJSONPlaceholder(len(bodyBytes), cfg.MaxBodyBytes)
			return snapshot, nil
		}
		snapshot.Body = RedactRequestBody(RequestBody{JSON: jsonBody}, cfg.MaxTextBytes, cfg.MaxBodyBytes)
	default:
		bodyBytes, err := storage.Bytes()
		if err != nil {
			return snapshot, err
		}
		snapshot.Body = RedactRequestBody(RequestBody{RawBody: string(limitBytes(bodyBytes, cfg.MaxBodyBytes))}, cfg.MaxTextBytes, cfg.MaxBodyBytes)
	}

	return snapshot, nil
}

func shouldMaskKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	normalized := strings.ReplaceAll(key, "_", "-")
	return strings.Contains(normalized, "token") ||
		strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "password") ||
		slicesContains(maskedHeaderKeys, normalized)
}

func flattenHeaders(header http.Header) map[string]string {
	if len(header) == 0 {
		return nil
	}
	out := make(map[string]string, len(header))
	for key, values := range header {
		out[key] = strings.Join(values, ", ")
	}
	return out
}

func buildMultipartRequestBody(c *gin.Context, cfg RedactConfig) (RequestBody, error) {
	form, err := common.ParseMultipartFormReusable(c)
	if err != nil {
		return RequestBody{}, err
	}
	body := RequestBody{
		JSON:  redactMultipartValues(form.Value, cfg.MaxTextBytes),
		Files: collectMultipartFiles(form.File),
	}
	return body, nil
}

func redactMultipartValues(values map[string][]string, maxTextBytes int) map[string]any {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]any, len(values))
	for key, list := range values {
		if len(list) == 1 {
			if shouldMaskKey(key) {
				out[key] = "[REDACTED]"
			} else {
				out[key] = truncateUTF8(list[0], maxTextBytes)
			}
			continue
		}
		items := make([]any, 0, len(list))
		for _, value := range list {
			if shouldMaskKey(key) {
				items = append(items, "[REDACTED]")
			} else {
				items = append(items, truncateUTF8(value, maxTextBytes))
			}
		}
		out[key] = items
	}
	return out
}

func collectMultipartFiles(files map[string][]*multipart.FileHeader) []FileMeta {
	if len(files) == 0 {
		return nil
	}
	var out []FileMeta
	for fieldName, headers := range files {
		for _, header := range headers {
			out = append(out, FileMeta{
				FieldName: fieldName,
				Name:      header.Filename,
				MimeType:  header.Header.Get("Content-Type"),
				Size:      header.Size,
				SHA256:    hashMultipartFile(header, auditMultipartFileHashMaxBytes),
			})
		}
	}
	return out
}

func hashMultipartFile(header *multipart.FileHeader, maxBytes int64) string {
	if header == nil {
		return ""
	}
	if maxBytes > 0 && header.Size > maxBytes {
		return ""
	}
	file, err := header.Open()
	if err != nil {
		return ""
	}
	defer file.Close()

	hasher := sha256.New()
	reader := io.Reader(file)
	if maxBytes > 0 {
		reader = io.LimitReader(file, maxBytes+1)
	}
	written, err := io.Copy(hasher, reader)
	if err != nil {
		return ""
	}
	if maxBytes > 0 && written > maxBytes {
		return ""
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func safeUnparsedJSONPlaceholder(sizeBytes int, maxBodyBytes int) RequestBody {
	return RequestBody{
		JSON: map[string]any{
			"type":       "unparsed_json",
			"reason":     "redaction_unavailable",
			"size_bytes": sizeBytes,
			"truncated":  maxBodyBytes > 0 && sizeBytes > maxBodyBytes,
		},
	}
}

func redactJSONObject(in map[string]any, maxTextBytes int) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = redactJSONValue(key, value, maxTextBytes)
	}
	return out
}

func redactJSONValue(key string, value any, maxTextBytes int) any {
	if shouldMaskKey(key) {
		return "[REDACTED]"
	}
	switch typed := value.(type) {
	case string:
		return truncateUTF8(typed, maxTextBytes)
	case map[string]any:
		return redactJSONObject(typed, maxTextBytes)
	case []any:
		items := make([]any, 0, len(typed))
		for _, item := range typed {
			items = append(items, redactJSONValue("", item, maxTextBytes))
		}
		return items
	default:
		return typed
	}
}

func truncateUTF8(value string, maxBytes int) string {
	if maxBytes <= 0 || len(value) <= maxBytes {
		return value
	}
	return string(limitBytes([]byte(value), maxBytes))
}

func limitBytes(data []byte, maxBytes int) []byte {
	if maxBytes <= 0 || len(data) <= maxBytes {
		return data
	}
	return data[:maxBytes]
}

func minPositive(values ...int) int {
	min := 0
	for _, value := range values {
		if value <= 0 {
			continue
		}
		if min == 0 || value < min {
			min = value
		}
	}
	return min
}

func slicesContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
