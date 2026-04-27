package audit

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/gin-gonic/gin"
)

type writerMock struct {
	appendCount int
	record      *Record
	errs        []error
}

func (m *writerMock) Append(record *Record) error {
	m.appendCount++
	m.record = record
	if len(m.errs) == 0 {
		return nil
	}
	err := m.errs[0]
	m.errs = m.errs[1:]
	return err
}

func TestContextFinalizeIsIdempotent(t *testing.T) {
	mock := &writerMock{}
	ctx := NewContext(Config{NodeName: "node-a"}, mock)
	ctx.MarkStatus("ok")

	if err := ctx.Finalize(); err != nil {
		t.Fatalf("first finalize failed: %v", err)
	}
	if err := ctx.Finalize(); err != nil {
		t.Fatalf("second finalize should be noop: %v", err)
	}

	if mock.appendCount != 1 {
		t.Fatalf("expected one append, got %d", mock.appendCount)
	}
	if mock.record == nil {
		t.Fatal("expected finalized record")
	}
}

func TestContextFinalizeRetriesAfterWriterFailure(t *testing.T) {
	mock := &writerMock{
		errs: []error{
			errors.New("disk full"),
			nil,
		},
	}
	ctx := NewContext(Config{NodeName: "node-a"}, mock)
	ctx.MarkStatus("ok")

	if err := ctx.Finalize(); err == nil {
		t.Fatal("expected first finalize to fail")
	}
	if mock.appendCount != 1 {
		t.Fatalf("expected one append attempt, got %d", mock.appendCount)
	}

	if err := ctx.Finalize(); err != nil {
		t.Fatalf("expected second finalize to retry and succeed: %v", err)
	}
	if mock.appendCount != 2 {
		t.Fatalf("expected two append attempts, got %d", mock.appendCount)
	}

	if err := ctx.Finalize(); err != nil {
		t.Fatalf("expected third finalize to be noop: %v", err)
	}
	if mock.appendCount != 2 {
		t.Fatalf("expected no append after successful finalize, got %d", mock.appendCount)
	}
}

func TestContextMutatorsAreSafeDuringConcurrentFinalize(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mock := &writerMock{}
	ctx := NewContext(Config{NodeName: "node-a"}, mock)

	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginCtx.Request = httptest.NewRequest("POST", "/v1/chat/completions", nil)
	ginCtx.Set(common.RequestIdKey, "req-concurrent")
	request := &dto.GeneralOpenAIRequest{Model: "gpt-4o-mini"}

	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ctx.SetRequestID("req-concurrent")
			_ = ctx.CaptureClientRequest(ginCtx, request)
			ctx.CaptureResponseStatus(200)
			ctx.MarkStatus("ok")
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		if err := ctx.Finalize(); err != nil {
			t.Errorf("finalize failed: %v", err)
		}
	}()

	close(start)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent finalize test timed out")
	}

	if mock.appendCount != 1 {
		t.Fatalf("expected one append, got %d", mock.appendCount)
	}
	if mock.record == nil {
		t.Fatal("expected finalized record")
	}
}

func TestCaptureClientRequestUsesRedactedSnapshotWithoutBreakingRecordFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mock := &writerMock{}
	ctx := NewContext(Config{NodeName: "node-a"}, mock)

	body := []byte(`{"model":"gpt-4o-mini","api_key":"secret","messages":[{"role":"user","content":"hi"}]}`)
	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginCtx.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	ginCtx.Request.Header.Set("Content-Type", "application/json")
	ginCtx.Request.Header.Set("Authorization", "Bearer abc")
	ginCtx.Request.Header.Set("X-Trace-Id", "trace-123")
	ginCtx.Set(common.RequestIdKey, "req-redacted")

	request := &dto.GeneralOpenAIRequest{Model: "gpt-4o-mini"}

	if err := ctx.CaptureClientRequest(ginCtx, request); err != nil {
		t.Fatalf("capture client request failed: %v", err)
	}

	if ctx.record == nil || ctx.record.Request == nil {
		t.Fatal("expected record request to be set")
	}
	if ctx.record.Request.Model != "gpt-4o-mini" {
		t.Fatalf("expected model preserved, got %q", ctx.record.Request.Model)
	}
	if ctx.record.Request.Headers["Authorization"] == "Bearer abc" {
		t.Fatalf("expected persisted authorization header masked")
	}
	if ctx.record.Request.Headers["X-Trace-Id"] != "trace-123" {
		t.Fatalf("expected persisted x-trace-id preserved, got %q", ctx.record.Request.Headers["X-Trace-Id"])
	}
	if ctx.record.Request.Body == nil {
		t.Fatal("expected persisted request body snapshot")
	}
	if ctx.record.Request.Body.JSON["api_key"] == "secret" {
		t.Fatalf("expected persisted request body secret to be masked")
	}
	if ctx.clientRequest == nil {
		t.Fatal("expected client snapshot to be captured")
	}
	if ctx.clientRequest.Headers["Authorization"] == "Bearer abc" {
		t.Fatalf("expected authorization header masked")
	}
	if ctx.clientRequest.Headers["X-Trace-Id"] != "trace-123" {
		t.Fatalf("expected x-trace-id preserved, got %q", ctx.clientRequest.Headers["X-Trace-Id"])
	}
	if ctx.clientRequest.Body.JSON["api_key"] == "secret" {
		t.Fatalf("expected request body secret to be masked")
	}
}

func TestCaptureStreamSummaryPersistsObserverSnapshot(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a", RequestID: "req-stream"}, nil)
	summary := StreamSummary{
		Text:            "hello",
		FinishReason:    "stop",
		StreamEndReason: "done",
		Usage: &dto.Usage{
			PromptTokens:     3,
			CompletionTokens: 5,
			TotalTokens:      8,
		},
	}

	ctx.CaptureStreamSummary(summary)

	if ctx.record == nil || ctx.record.Response == nil || ctx.record.Response.Stream == nil {
		t.Fatal("expected stream summary to be captured")
	}
	if ctx.record.Response.Stream.Text != "hello" {
		t.Fatalf("unexpected stream text: %#v", ctx.record.Response.Stream)
	}
	if ctx.record.Response.Stream.Usage == nil || ctx.record.Response.Stream.Usage.TotalTokens != 8 {
		t.Fatalf("unexpected stream usage: %#v", ctx.record.Response.Stream.Usage)
	}
}

func TestCaptureResponseStatusPreservesExistingStreamSummary(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a", RequestID: "req-stream-status"}, nil)
	ctx.CaptureStreamSummary(StreamSummary{Text: "hello", FinishReason: "stop"})

	ctx.CaptureResponseStatus(http.StatusOK)

	if ctx.record == nil || ctx.record.Response == nil {
		t.Fatal("expected response info to be present")
	}
	if ctx.record.Response.StatusCode != http.StatusOK {
		t.Fatalf("expected status code preserved, got %d", ctx.record.Response.StatusCode)
	}
	if ctx.record.Response.Stream == nil || ctx.record.Response.Stream.Text != "hello" {
		t.Fatalf("expected stream summary preserved, got %#v", ctx.record.Response.Stream)
	}
}
