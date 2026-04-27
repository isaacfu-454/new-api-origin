# Relay Audit Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为 `relayV1Router` 下已实现接口补齐统一审计日志，记录脱敏后的客户端请求、上游请求、最终响应摘要与归档状态，并按天落盘到 `logs/audit/`。

**Architecture:** 在 `controller.Relay` 创建请求级审计上下文，各类 `helper` 补齐“真实上游请求”，流式接口通过公共 observer 聚合最终摘要，统一在请求结束时一次性写入一条 JSONL。后台任务按节点执行压缩、上传、校验与保留期删除，状态记录在同目录 sidecar 元数据文件中。

**Tech Stack:** Go 1.22+, Gin, existing `common/json.go`, existing `BodyStorage`, existing ticker-style background tasks, local filesystem under `*common.LogDir`.

## Status Snapshot

- [x] Task 1 已完成：审计设置与基础记录结构已落地。
- [x] Task 2 已完成：请求级审计上下文、JSONL writer、controller 收口已落地。
- [x] Task 3 已完成：客户端请求脱敏、multipart 文件元数据快照已落地。
- [x] Task 4 已完成：helper 上游请求快照、header 脱敏、websocket metadata 回填已落地。
- [x] Task 5 已完成：stream observer、scanner 终态回填、主流 stream handler 接入已落地。
- [x] Task 6 已完成：非流式响应 usage/summary/error 收口已覆盖 OpenAI、Claude、Gemini、embedding、image、audio、rerank 等路径。
- [x] Task 7 已完成：按天压缩、sidecar 状态机、verified 前不删、本地归档后台任务已落地；具体云存储 provider 仍通过 `Uploader` 接口预留。
- [x] Task 8 已完成：补充了 JSONL 产出级、archive task 边界、scanner-observer 集成回归测试，并通过定向与高相关包验证。
- [x] 手工联调验收已在本地会话中执行（2026-04-27）。
- [ ] `git commit` 未执行。

### Latest Verification

```bash
go test ./relay/audit -run 'TestFinalizePersistsMultipartRequestAndStreamSummaryToJSONL|TestMaintainArchiveSkipsTodayFile|TestUploadDayMarksVerifiedAfterUploaderSucceeds' -count=1
go test ./service -run TestRunAuditArchiveTaskOnceCompressesPreviousDayOnly -count=1
go test ./relay/helper -run 'TestStreamScannerHandler_StreamStatus_PreInitialized|TestStreamScannerHandler_ObserverCapturesFinalStatus' -count=1
go test ./relay/audit ./relay/helper ./controller ./service ./setting/operation_setting -count=1
go test ./controller ./relay/... ./service ./setting/operation_setting -run TestDoesNotExist -count=1
```

### Manual Acceptance 2026-04-27

- 启动本地服务：`go run main.go`，本机 `http://127.0.0.1:3000/api/status` 返回 `200`。
- 执行非流式 `/v1/chat/completions` 实际请求，模型 `qwen3-32b`，请求包含 `text` + `image_url`；HTTP 返回 `200 OK`，`logs/audit/audit-20260427.log` 从 26 行增加到 27 行。
- 非流式审计记录确认：客户端请求与上游请求均保留 `messages[0].content[1].type=image_url`，`Authorization` 为 `[REDACTED]`，`response.summary.type=text`，`response.status_code=200`。
- 执行流式 `/v1/chat/completions` 实际请求；HTTP 返回 `200 OK`，审计日志从 27 行增加到 28 行。
- 流式审计记录确认：`request.body.json.stream=true`，仅记录最终 `response.stream` 聚合摘要，`stream_end_reason=done`，`finish_reason=stop`，无非流式 `response.summary`。
- 归档状态机定向验证通过：`TestCleanerDeletesOnlyVerifiedExpiredFiles`、`TestMaintainArchiveSkipsTodayFile`、`TestUploadDayMarksVerifiedAfterUploaderSucceeds`、`TestRunAuditArchiveTaskOnceCompressesPreviousDayOnly`。

### Latest Additions

- `relay/audit/e2e_test.go`：验证 multipart 请求只落文件元数据、stream 最终摘要进入单条 JSONL。
- `relay/audit/archive_test.go`：验证 `MaintainArchive` 跳过当天文件、`UploadDay` 成功后写入 `verified` 状态。
- `service/audit_archive_task_test.go`：验证后台任务入口只压缩前一天文件。
- `relay/helper/stream_scanner_test.go`：验证 scanner 与 observer 的最终状态回填。

---

### Task 1: 审计设置与数据模型

**Files:**
- Create: `setting/operation_setting/audit_setting.go`
- Create: `relay/audit/types.go`
- Test: `relay/audit/types_test.go`

- [ ] **Step 1: 写失败测试，锁定默认配置和记录字段约束**

```go
package audit

import (
	"testing"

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
	if cfg.MaxTextBytes <= 0 {
		t.Fatalf("expected positive max text bytes")
	}
}

func TestAuditRecordRequiresCoreFields(t *testing.T) {
	r := &Record{}
	if err := r.Validate(); err == nil {
		t.Fatalf("expected validation error for incomplete record")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit -run 'TestDefaultAuditSetting|TestAuditRecordRequiresCoreFields' -count=1`
Expected: FAIL，提示 `GetAuditSetting` / `Record` / `Validate` 不存在。

- [ ] **Step 3: 实现审计设置与记录结构**

```go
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

type Record struct {
	Type      string          `json:"type"`
	Timestamp string          `json:"ts"`
	RequestID string          `json:"request_id"`
	Node      string          `json:"node"`
	Status    string          `json:"status"`
	Route     RouteInfo       `json:"route"`
	Subject   SubjectInfo     `json:"subject"`
	Channel   ChannelInfo     `json:"channel"`
	Request   RequestInfo     `json:"request"`
	Upstream  UpstreamInfo    `json:"upstream_request"`
	Response  ResponseInfo    `json:"response"`
	Error     ErrorInfo       `json:"error"`
	Timing    TimingInfo      `json:"timing"`
}

func (r *Record) Validate() error
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit -run 'TestDefaultAuditSetting|TestAuditRecordRequiresCoreFields' -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add setting/operation_setting/audit_setting.go relay/audit/types.go relay/audit/types_test.go
git commit -m "feat: add relay audit settings and record schema"
```

### Task 2: 请求级审计上下文与一次性落盘

**Files:**
- Create: `relay/audit/context.go`
- Create: `relay/audit/writer.go`
- Create: `relay/audit/context_test.go`
- Create: `relay/audit/writer_test.go`
- Modify: `controller/relay.go`

- [ ] **Step 1: 写失败测试，锁定“只写一条 JSONL”与按天命名**

```go
func TestWriterAppendsSingleJSONLRecord(t *testing.T) {
	w := NewWriter(t.TempDir())
	rec := &Record{Type: "relay_audit", Timestamp: "2026-04-24T10:00:00+08:00", RequestID: "req-1", Status: "ok"}
	if err := w.Append(rec); err != nil {
		t.Fatalf("append failed: %v", err)
	}
	path := filepath.Join(w.BaseDir(), "audit-20260424.log")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one line, got %d", len(lines))
	}
}

func TestContextFinalizeIsIdempotent(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a"}, &WriterMock{})
	ctx.MarkStatus("ok")
	if err := ctx.Finalize(); err != nil {
		t.Fatalf("first finalize failed: %v", err)
	}
	if err := ctx.Finalize(); err != nil {
		t.Fatalf("second finalize should be noop: %v", err)
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit -run 'TestWriterAppendsSingleJSONLRecord|TestContextFinalizeIsIdempotent' -count=1`
Expected: FAIL，提示 `NewWriter` / `NewContext` / `Finalize` 未实现。

- [ ] **Step 3: 实现上下文、writer 与 controller 接入点**

```go
type Context struct {
	record     *Record
	writer     Writer
	finalized  atomic.Bool
	startTime  time.Time
	endTime    time.Time
}

func NewContext(cfg Config, writer Writer) *Context
func (c *Context) CaptureClientRequest(*gin.Context, dto.Request) error
func (c *Context) CaptureRelayInfo(*relaycommon.RelayInfo)
func (c *Context) MarkStatus(status string)
func (c *Context) MarkError(err *types.NewAPIError)
func (c *Context) Finalize() error
```

在 `controller/relay.go` 中引入如下调用顺序：

```go
auditCtx := audit.NewContext(audit.ConfigFromEnv(), audit.DefaultWriter())
defer func() {
	if auditCtx != nil {
		_ = auditCtx.Finalize()
	}
}()

request, err := helper.GetAndValidateRequest(c, relayFormat)
if err == nil {
	_ = auditCtx.CaptureClientRequest(c, request)
}

relayInfo, err := relaycommon.GenRelayInfo(c, relayFormat, request, ws)
if err == nil {
	auditCtx.CaptureRelayInfo(relayInfo)
}
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit ./controller -run 'TestWriterAppendsSingleJSONLRecord|TestContextFinalizeIsIdempotent' -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add relay/audit/context.go relay/audit/writer.go relay/audit/context_test.go relay/audit/writer_test.go controller/relay.go
git commit -m "feat: add relay audit context and jsonl writer"
```

### Task 3: 脱敏器与客户端请求快照

**Files:**
- Create: `relay/audit/redactor.go`
- Create: `relay/audit/redactor_test.go`
- Modify: `common/gin.go`
- Modify: `relay/helper/valid_request.go`

- [ ] **Step 1: 写失败测试，锁定头、body、multipart 文件元数据脱敏**

```go
func TestRedactHeadersMasksSecrets(t *testing.T) {
	h := map[string]string{
		"Authorization": "Bearer abc",
		"X-Api-Key":     "secret",
		"Content-Type":  "application/json",
	}
	got := RedactHeaders(h, 64)
	if got["Authorization"] == "Bearer abc" {
		t.Fatalf("authorization should be masked")
	}
	if got["Content-Type"] != "application/json" {
		t.Fatalf("content-type should be preserved")
	}
}

func TestRedactMultipartKeepsFileMetadataOnly(t *testing.T) {
	files := []FileMeta{{Name: "a.png", MimeType: "image/png", Size: 12, SHA256: "abc"}}
	body := RequestBody{Files: files}
	got := RedactRequestBody(body, 128, 256)
	if len(got.Files) != 1 || got.Files[0].Name != "a.png" {
		t.Fatalf("expected file metadata to remain")
	}
	if got.RawBody != "" {
		t.Fatalf("raw file body must not be preserved")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit -run 'TestRedactHeadersMasksSecrets|TestRedactMultipartKeepsFileMetadataOnly' -count=1`
Expected: FAIL

- [ ] **Step 3: 实现脱敏与原始请求提取**

```go
func RedactHeaders(in map[string]string, maxValueBytes int) map[string]string
func RedactJSONBytes(body []byte, cfg RedactConfig) (map[string]any, error)
func RedactRequestBody(body RequestBody, maxTextBytes, maxBodyBytes int) RequestBody
func BuildClientRequestSnapshot(c *gin.Context, req dto.Request, storage common.BodyStorage, cfg RedactConfig) (RequestInfo, error)
```

要求：

```go
var maskedHeaderKeys = []string{
	"authorization", "x-api-key", "api-key", "cookie", "set-cookie",
}

func shouldMaskKey(key string) bool {
	key = strings.ToLower(key)
	return strings.Contains(key, "token") ||
		strings.Contains(key, "secret") ||
		strings.Contains(key, "password") ||
		slices.Contains(maskedHeaderKeys, key)
}
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit -run 'TestRedactHeadersMasksSecrets|TestRedactMultipartKeepsFileMetadataOnly' -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add relay/audit/redactor.go relay/audit/redactor_test.go common/gin.go relay/helper/valid_request.go
git commit -m "feat: add relay audit redaction and request snapshotting"
```

### Task 4: 上游请求快照与 helper 补点

**Files:**
- Modify: `relay/compatible_handler.go`
- Modify: `relay/claude_handler.go`
- Modify: `relay/gemini_handler.go`
- Modify: `relay/responses_handler.go`
- Modify: `relay/audio_handler.go`
- Modify: `relay/embedding_handler.go`
- Modify: `relay/rerank_handler.go`
- Modify: `relay/websocket.go`
- Create: `relay/audit/upstream_test.go`

- [ ] **Step 1: 写失败测试，锁定转换后请求和 override 审计会进入日志**

```go
func TestCaptureUpstreamRequestStoresConversionChain(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a"}, &WriterMock{})
	ctx.CaptureUpstreamJSON(
		[]byte(`{"model":"gpt-4.1-mini","messages":[{"role":"user","content":"hi"}]}`),
		[]string{"openai", "claude"},
		[]string{"set model -> claude-sonnet"},
	)
	if len(ctx.record.Upstream.ConversionChain) != 2 {
		t.Fatalf("expected conversion chain")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit -run 'TestCaptureUpstreamRequestStoresConversionChain' -count=1`
Expected: FAIL

- [ ] **Step 3: 在各 helper 中补齐上游请求捕获**

```go
if auditCtx := audit.FromGinContext(c); auditCtx != nil {
	auditCtx.CaptureUpstreamJSON(jsonData, info.RequestConversionChain, info.ParamOverrideAudit)
	auditCtx.CaptureUpstreamHeaders(info.RequestHeaders)
}
```

各文件接入要求：

```go
// JSON 请求路径：在 Convert*Request + ApplyParamOverride 之后调用 CaptureUpstreamJSON。
// PassThroughBodyEnabled 路径：从 BodyStorage 读取原始请求并标记 Upstream.PassThrough = true。
// websocket 路径：记录 session 级元数据，不要求帧级上游内容。
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit ./relay/... -run 'TestCaptureUpstreamRequestStoresConversionChain' -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add relay/compatible_handler.go relay/claude_handler.go relay/gemini_handler.go relay/responses_handler.go relay/audio_handler.go relay/embedding_handler.go relay/rerank_handler.go relay/websocket.go relay/audit/upstream_test.go
git commit -m "feat: capture upstream relay requests for audit"
```

### Task 5: 流式摘要 observer 与最终响应收口

**Files:**
- Create: `relay/audit/observer.go`
- Create: `relay/audit/observer_test.go`
- Modify: `relay/helper/stream_scanner.go`
- Modify: `relay/channel/openai/relay_responses.go`
- Modify: `relay/channel/claude/relay-claude.go`
- Modify: `relay/channel/gemini/relay-gemini.go`

- [ ] **Step 1: 写失败测试，锁定 stream 只产出最终摘要，不逐 chunk 落盘**

```go
func TestObserverAggregatesTextAndFinishReason(t *testing.T) {
	o := NewObserver()
	o.OnTextDelta("Hel")
	o.OnTextDelta("lo")
	o.OnFinish("stop")
	s := o.Snapshot()
	if s.Text != "Hello" {
		t.Fatalf("unexpected text: %q", s.Text)
	}
	if s.FinishReason != "stop" {
		t.Fatalf("unexpected finish reason: %q", s.FinishReason)
	}
}

func TestObserverCapturesStreamEndReason(t *testing.T) {
	o := NewObserver()
	o.OnStreamStatus("done", false)
	s := o.Snapshot()
	if s.StreamEndReason != "done" {
		t.Fatalf("unexpected end reason")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit -run 'TestObserverAggregatesTextAndFinishReason|TestObserverCapturesStreamEndReason' -count=1`
Expected: FAIL

- [ ] **Step 3: 实现 observer 并接入公共 scanner 与主流 handler**

```go
type Observer struct {
	textBuilder      strings.Builder
	toolCalls        []ToolCallSummary
	finishReason     string
	streamEndReason  string
	includeUsage     bool
	usage            dto.Usage
}

func NewObserver() *Observer
func (o *Observer) OnTextDelta(delta string)
func (o *Observer) OnToolCall(name, callID string, payload map[string]any)
func (o *Observer) OnUsage(usage dto.Usage)
func (o *Observer) OnFinish(reason string)
func (o *Observer) OnStreamStatus(reason string, hasErrors bool)
func (o *Observer) Snapshot() StreamSummary
```

`relay/helper/stream_scanner.go` 补充 observer 回调点：

```go
if observer != nil && info.StreamStatus != nil {
	observer.OnStreamStatus(string(info.StreamStatus.EndReason), info.StreamStatus.HasErrors())
}
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit ./relay/helper ./relay/channel/openai ./relay/channel/claude ./relay/channel/gemini -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add relay/audit/observer.go relay/audit/observer_test.go relay/helper/stream_scanner.go relay/channel/openai/relay_responses.go relay/channel/claude/relay-claude.go relay/channel/gemini/relay-gemini.go
git commit -m "feat: aggregate stream responses for relay audit"
```

### Task 6: 非流式响应摘要、错误态与路由覆盖

**Files:**
- Create: `relay/audit/response_capture.go`
- Create: `relay/audit/response_capture_test.go`
- Modify: `relay/responses_handler.go`
- Modify: `relay/compatible_handler.go`
- Modify: `relay/claude_handler.go`
- Modify: `relay/gemini_handler.go`
- Modify: `relay/audio_handler.go`
- Modify: `relay/embedding_handler.go`
- Modify: `relay/rerank_handler.go`
- Modify: `controller/relay.go`

- [ ] **Step 1: 写失败测试，锁定不同接口的摘要策略**

```go
func TestEmbeddingSummaryOmitsVectors(t *testing.T) {
	summary := BuildEmbeddingSummary([][]float32{{1, 2, 3}}, 1, 3)
	if summary.VectorCount != 1 || summary.VectorDimension != 3 {
		t.Fatalf("unexpected embedding summary")
	}
	if len(summary.Vectors) != 0 {
		t.Fatalf("vectors must not be logged")
	}
}

func TestErrorStatusCapturedFromNewAPIError(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a"}, &WriterMock{})
	err := types.NewError(fmt.Errorf("boom"), types.ErrorCodeDoRequestFailed)
	ctx.MarkError(err)
	if ctx.record.Error.Message == "" {
		t.Fatalf("expected error message in record")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit -run 'TestEmbeddingSummaryOmitsVectors|TestErrorStatusCapturedFromNewAPIError' -count=1`
Expected: FAIL

- [ ] **Step 3: 实现响应摘要与错误收口**

```go
func (c *Context) CaptureUsage(*dto.Usage)
func (c *Context) CaptureResponseSummary(summary ResponseSummary)
func BuildEmbeddingSummary(vectors any, count, dim int) ResponseSummary
func BuildImageSummary(count int, quality, size string) ResponseSummary
func BuildRerankSummary(results []any) ResponseSummary
```

`controller/relay.go` 中统一设置最终状态：

```go
defer func() {
	if newAPIError != nil {
		auditCtx.MarkStatus("error")
		auditCtx.MarkError(newAPIError)
	} else {
		auditCtx.MarkStatus("ok")
	}
}()
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit ./relay/... ./controller -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add relay/audit/response_capture.go relay/audit/response_capture_test.go relay/responses_handler.go relay/compatible_handler.go relay/claude_handler.go relay/gemini_handler.go relay/audio_handler.go relay/embedding_handler.go relay/rerank_handler.go controller/relay.go
git commit -m "feat: capture relay response summaries and final error status"
```

### Task 7: 归档、上传状态机与保留期清理

**Files:**
- Create: `relay/audit/archive.go`
- Create: `relay/audit/archive_test.go`
- Create: `service/audit_archive_task.go`
- Create: `service/audit_archive_task_test.go`
- Modify: `main.go`

- [ ] **Step 1: 写失败测试，锁定 sidecar 状态机与删除前提**

```go
func TestArchiveMetaTransitions(t *testing.T) {
	meta := Meta{Status: StatusActive}
	meta.MarkCompressed("sha-a")
	meta.MarkUploaded("oss://bucket/key")
	meta.MarkVerified()
	if meta.Status != StatusVerified {
		t.Fatalf("expected verified status")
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
}
```

- [ ] **Step 2: 运行测试，确认失败**

Run: `go test ./relay/audit ./service -run 'TestArchiveMetaTransitions|TestCleanerDeletesOnlyVerifiedExpiredFiles' -count=1`
Expected: FAIL

- [ ] **Step 3: 实现归档器、uploader 接口与后台任务**

```go
type Uploader interface {
	Upload(ctx context.Context, localPath string, objectKey string) (UploadResult, error)
	Verify(ctx context.Context, objectKey string, checksum string) error
}

func CompressDay(baseDir string, day time.Time) (archivePath string, checksum string, err error)
func UploadDay(ctx context.Context, baseDir string, day time.Time, uploader Uploader) error
func CleanupExpired(baseDir string, retentionDays int, now time.Time) (int, error)
func StartAuditArchiveTask()
```

`main.go` 增加启动点：

```go
service.StartAuditArchiveTask()
```

要求：

```go
// 任务不受 IsMasterNode 限制。
// 当天文件不压缩。
// 只删除 status == verified 且超过 retention_days 的 .log 与 .tar.zst。
```

- [ ] **Step 4: 运行测试，确认通过**

Run: `go test ./relay/audit ./service -run 'TestArchiveMetaTransitions|TestCleanerDeletesOnlyVerifiedExpiredFiles' -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add relay/audit/archive.go relay/audit/archive_test.go service/audit_archive_task.go service/audit_archive_task_test.go main.go
git commit -m "feat: add relay audit archive and retention task"
```

### Task 8: 全链路验收与回归

**Files:**
- Modify: `relay/helper/stream_scanner_test.go`
- Modify: `relay/common/relay_info_test.go`
- Modify: `service/error_test.go`
- Modify: `docs/audit/2026-04-24-relay-audit-implementation-plan.md`

- [ ] **Step 1: 补充回归测试，覆盖关键路径**

```go
func TestRelayAuditEndToEnd_StreamRequestWritesSingleRecord(t *testing.T)
func TestRelayAuditEndToEnd_MultipartRequestStoresFileMetadataOnly(t *testing.T)
func TestRelayAuditEndToEnd_RetryRequestRecordsFinalRetryIndex(t *testing.T)
func TestRelayAuditEndToEnd_ArchiveTaskSkipsTodayFile(t *testing.T)
```

- [ ] **Step 2: 运行定向测试**

Run: `go test ./relay/audit ./relay/helper ./relay/common ./service -count=1`
Expected: PASS

- [ ] **Step 3: 运行高相关包回归**

Run: `go test ./controller ./relay/... ./service ./setting/operation_setting -count=1`
Expected: PASS

- [ ] **Step 4: 手工验收**

Run: `go test ./relay/audit ./relay/helper ./relay/common ./service ./setting/operation_setting -count=1`
Expected:
- 审计记录文件名为 `logs/audit/audit-YYYYMMDD.log`
- 每个请求只追加一行 JSONL
- `stream` 请求仅包含最终摘要
- `verified` 之前不会删除本地文件

- [ ] **Step 5: Commit**

```bash
git add relay/helper/stream_scanner_test.go relay/common/relay_info_test.go service/error_test.go docs/audit/2026-04-24-relay-audit-implementation-plan.md
git commit -m "test: verify relay audit end-to-end coverage"
```

## Assumptions

- 审计范围仅覆盖 `router/relay-router.go` 中 `relayV1Router` 下已实现的接口，不扩展到 `/mj`、`/suno`、`/v1beta` 之外的其他代理路径。
- 审计写入失败不得影响主请求；所有写盘、压缩、上传错误只写内部日志并体现在 sidecar 状态。
- 云存储实现以 `Uploader` 抽象隔离，本阶段先打通状态机和接口，具体 provider 可后续按配置补充。
- JSON 编解码在业务代码中继续统一使用 `common.Marshal` / `common.Unmarshal` / `common.UnmarshalJsonStr`。
- 计划中的 commit 步骤是执行建议；如果实现阶段需要合并多个小任务后再提交，可以在不丢失测试证据的前提下调整。
