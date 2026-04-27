package openai

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relay/audit"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

type auditWriterMock struct {
	record *audit.Record
}

func (m *auditWriterMock) Append(record *audit.Record) error {
	m.record = record
	return nil
}

func TestOaiStreamHandlerCapturesAuditStreamSummary(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 30
	t.Cleanup(func() {
		constant.StreamingTimeout = oldTimeout
	})

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	c.Set(common.RequestIdKey, "req-openai-stream-audit")

	writer := &auditWriterMock{}
	auditCtx := audit.NewContext(audit.Config{
		NodeName:  "node-a",
		RequestID: "req-openai-stream-audit",
	}, writer)
	c.Set(audit.GinContextKey, auditCtx)

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body: io.NopCloser(strings.NewReader(strings.Join([]string{
			`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","created":1710000000,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{"role":"assistant","content":"Hel"},"finish_reason":null}]}`,
			``,
			`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","created":1710000000,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{"content":"lo"},"finish_reason":null}]}`,
			``,
			`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","created":1710000000,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`,
			``,
			`data: [DONE]`,
			``,
		}, "\n"))),
	}

	info := &relaycommon.RelayInfo{
		RelayFormat:        types.RelayFormatOpenAI,
		RelayMode:          relayconstant.RelayModeChatCompletions,
		OriginModelName:    "gpt-4o-mini",
		ShouldIncludeUsage: true,
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gpt-4o-mini",
		},
	}

	usage, err := OaiStreamHandler(c, info, resp)
	if err != nil {
		t.Fatalf("OaiStreamHandler failed: %v", err)
	}
	if usage == nil {
		t.Fatal("expected usage")
	}

	auditCtx.MarkStatus("ok")
	auditCtx.CaptureResponseStatus(http.StatusOK)
	if err := auditCtx.Finalize(); err != nil {
		t.Fatalf("Finalize failed: %v", err)
	}

	if writer.record == nil {
		t.Fatal("expected audit record")
	}
	if writer.record.Response == nil || writer.record.Response.Stream == nil {
		t.Fatalf("expected stream summary in audit record, got %#v", writer.record.Response)
	}
	if writer.record.Response.Stream.Text != "Hello" {
		t.Fatalf("expected stream text Hello, got %#v", writer.record.Response.Stream)
	}
	if writer.record.Response.Stream.FinishReason != "stop" {
		t.Fatalf("expected finish reason stop, got %#v", writer.record.Response.Stream)
	}
	if writer.record.Response.Stream.StreamEndReason != "done" {
		t.Fatalf("expected stream end reason done, got %#v", writer.record.Response.Stream)
	}
	if writer.record.Response.Stream.Usage == nil || writer.record.Response.Stream.Usage.TotalTokens != 5 {
		t.Fatalf("expected stream usage captured, got %#v", writer.record.Response.Stream)
	}
}
