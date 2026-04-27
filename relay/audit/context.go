package audit

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

const GinContextKey = "relay_audit_context"

type Config struct {
	NodeName  string
	RequestID string
}

type Context struct {
	record        *Record
	writer        Writer
	clientRequest *ClientRequestSnapshot
	mu            sync.Mutex
	finalized     bool
	startTime     time.Time
	endTime       time.Time
}

func ConfigFromEnv() Config {
	return Config{
		NodeName: common.NodeName,
	}
}

func NewContext(cfg Config, writer Writer) *Context {
	now := time.Now()
	record := &Record{
		Type:      "relay_audit",
		Timestamp: now.Format(time.RFC3339),
		RequestID: strings.TrimSpace(cfg.RequestID),
		Node:      strings.TrimSpace(cfg.NodeName),
		Status:    "pending",
	}
	return &Context{
		record:    record,
		writer:    writer,
		startTime: now,
	}
}

func FromGin(ginCtx *gin.Context) *Context {
	if ginCtx == nil {
		return nil
	}
	value, ok := ginCtx.Get(GinContextKey)
	if !ok || value == nil {
		return nil
	}
	auditCtx, _ := value.(*Context)
	return auditCtx
}

func (c *Context) SetRequestID(requestID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	c.record.RequestID = strings.TrimSpace(requestID)
}

func (c *Context) CaptureClientRequest(ginCtx *gin.Context, request dto.Request) error {
	if c == nil || ginCtx == nil {
		return nil
	}

	modelName, err := extractRequestModel(request)
	if err != nil {
		return err
	}

	requestID := strings.TrimSpace(ginCtx.GetString(common.RequestIdKey))
	var route *RouteInfo
	if ginCtx.Request != nil && ginCtx.Request.URL != nil {
		route = &RouteInfo{
			Method: ginCtx.Request.Method,
			Path:   ginCtx.Request.URL.Path,
		}
	}

	requestInfo := &RequestInfo{Model: modelName}
	var snapshot *ClientRequestSnapshot
	if storage, storageErr := common.GetBodyStorage(ginCtx); storageErr == nil {
		cfg := operation_setting.GetAuditSetting()
		builtSnapshot, snapshotErr := BuildClientRequestSnapshot(ginCtx, request, storage, RedactConfig{
			MaxHeaderValueBytes: cfg.MaxHeaderValueBytes,
			MaxTextBytes:        cfg.MaxTextBytes,
			MaxBodyBytes:        cfg.MaxBodyBytes,
		})
		if snapshotErr == nil {
			snapshot = &builtSnapshot
			requestInfo = &RequestInfo{
				Model:   modelName,
				Headers: builtSnapshot.Headers,
			}
			if hasRequestBodySnapshot(builtSnapshot.Body) {
				body := builtSnapshot.Body
				requestInfo.Body = &body
			}
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return nil
	}

	c.record.RequestID = requestID
	c.record.Route = route
	if modelName != "" || len(requestInfo.Headers) > 0 || requestInfo.Body != nil {
		c.record.Request = requestInfo
	}
	if snapshot != nil {
		c.clientRequest = snapshot
	}
	return nil
}

func (c *Context) CaptureRelayInfo(info *relaycommon.RelayInfo) {
	if c == nil || info == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}

	c.captureRelayInfoLocked(info, nil)
}

func (c *Context) CaptureUpstreamRequest(info *relaycommon.RelayInfo, body []byte, passThrough bool) error {
	if c == nil || info == nil {
		return nil
	}

	cfg := operation_setting.GetAuditSetting()
	upstreamHeaders := RedactHeaders(info.RequestHeaders, cfg.MaxHeaderValueBytes)
	upstreamBody, err := buildUpstreamRequestBody(body, passThrough, RedactConfig{
		MaxHeaderValueBytes: cfg.MaxHeaderValueBytes,
		MaxTextBytes:        cfg.MaxTextBytes,
		MaxBodyBytes:        cfg.MaxBodyBytes,
	})
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return nil
	}

	c.captureRelayInfoLocked(info, upstreamHeaders)
	c.record.Upstream.RequestFormat = string(info.GetFinalRequestRelayFormat())
	c.record.Upstream.ConversionChain = relayFormatsToStrings(info.RequestConversionChain)
	c.record.Upstream.ParamOverrideAudit = cloneStrings(info.ParamOverrideAudit)
	c.record.Upstream.PassThrough = passThrough
	c.record.Upstream.Body = upstreamBody
	return nil
}

func (c *Context) captureRelayInfoLocked(info *relaycommon.RelayInfo, upstreamHeaders map[string]string) {
	if c == nil || c.record == nil || info == nil {
		return
	}

	if c.record.Upstream == nil {
		c.record.Upstream = &UpstreamInfo{}
	}

	upstreamURL := ""
	if info.ChannelMeta != nil {
		upstreamURL = info.ChannelBaseUrl
	}
	c.record.Upstream.Provider = string(info.RelayFormat)
	c.record.Upstream.URL = upstreamURL
	c.record.Upstream.Model = info.OriginModelName
	if len(upstreamHeaders) > 0 {
		c.record.Upstream.Headers = upstreamHeaders
	}

	if info.ChannelMeta != nil {
		c.record.Channel = &ChannelInfo{
			ID:   info.ChannelId,
			Type: fmt.Sprintf("%d", info.ChannelType),
		}
	}
}

func (c *Context) CaptureResponseStatus(statusCode int) {
	if c == nil || statusCode <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	if c.record.Response == nil {
		c.record.Response = &ResponseInfo{}
	}
	c.record.Response.StatusCode = statusCode
}

func (c *Context) CaptureStreamSummary(summary StreamSummary) {
	if c == nil || !hasStreamSummary(summary) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	if c.record.Response == nil {
		c.record.Response = &ResponseInfo{}
	}
	summaryCopy := summary
	if summary.Usage != nil {
		usageCopy := *summary.Usage
		summaryCopy.Usage = &usageCopy
	}
	summaryCopy.ToolCalls = cloneToolCalls(summary.ToolCalls)
	c.record.Response.Stream = &summaryCopy
}

func (c *Context) CaptureUsage(usage *dto.Usage) {
	if c == nil || usage == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	if c.record.Response == nil {
		c.record.Response = &ResponseInfo{}
	}
	usageCopy := *usage
	c.record.Response.Usage = &usageCopy
}

func (c *Context) CaptureResponseSummary(summary ResponseSummary) {
	if c == nil || !hasResponseSummary(summary) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	if c.record.Response == nil {
		c.record.Response = &ResponseInfo{}
	}
	summaryCopy := summary
	if len(summary.Results) > 0 {
		summaryCopy.Results = append([]RerankResultSummary(nil), summary.Results...)
	}
	if len(summary.ToolCalls) > 0 {
		summaryCopy.ToolCalls = cloneToolCalls(summary.ToolCalls)
	}
	c.record.Response.Summary = &summaryCopy
}

func (c *Context) MarkStatus(status string) {
	if c == nil {
		return
	}
	status = strings.TrimSpace(status)
	if status == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	c.record.Status = status
}

func (c *Context) MarkError(err *types.NewAPIError) {
	if c == nil || err == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.record == nil || c.finalized {
		return
	}
	c.record.Status = "error"
	c.record.Error = &ErrorInfo{
		Type:    string(err.GetErrorType()),
		Message: err.MaskSensitiveError(),
	}
	if c.record.Response == nil && err.StatusCode > 0 {
		c.record.Response = &ResponseInfo{StatusCode: err.StatusCode}
	}
}

func (c *Context) Finalize() error {
	if c == nil {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.finalized {
		return nil
	}

	c.endTime = time.Now()
	if c.record == nil {
		c.finalized = true
		return nil
	}

	if c.record.Timestamp == "" {
		c.record.Timestamp = c.startTime.Format(time.RFC3339)
	}
	if c.record.Timing == nil {
		c.record.Timing = &TimingInfo{
			DurationMs: c.endTime.Sub(c.startTime).Milliseconds(),
		}
	}
	if c.record.Response == nil && c.record.Status == "ok" {
		c.record.Response = &ResponseInfo{StatusCode: http.StatusOK}
	}
	if c.writer == nil {
		c.finalized = true
		return nil
	}

	if err := c.writer.Append(c.record); err != nil {
		return err
	}
	c.finalized = true
	return nil
}

func extractRequestModel(request dto.Request) (string, error) {
	if request == nil {
		return "", nil
	}
	switch r := request.(type) {
	case *dto.GeneralOpenAIRequest:
		return r.Model, nil
	case *dto.OpenAIResponsesRequest:
		return r.Model, nil
	case *dto.OpenAIResponsesCompactionRequest:
		return r.Model, nil
	case *dto.ClaudeRequest:
		return r.Model, nil
	case *dto.ImageRequest:
		return r.Model, nil
	case *dto.EmbeddingRequest:
		return r.Model, nil
	case *dto.RerankRequest:
		return r.Model, nil
	case *dto.AudioRequest:
		return r.Model, nil
	default:
		return "", nil
	}
}

func hasRequestBodySnapshot(body RequestBody) bool {
	return body.RawBody != "" || len(body.JSON) > 0 || len(body.Files) > 0
}

func buildUpstreamRequestBody(body []byte, passThrough bool, cfg RedactConfig) (*RequestBody, error) {
	if len(body) == 0 {
		return nil, nil
	}
	if passThrough {
		raw := RedactRequestBody(RequestBody{RawBody: string(limitBytes(body, cfg.MaxBodyBytes))}, cfg.MaxTextBytes, cfg.MaxBodyBytes)
		return &raw, nil
	}

	jsonBody, err := RedactJSONBytes(body, cfg)
	if err != nil {
		raw := RedactRequestBody(RequestBody{RawBody: string(limitBytes(body, cfg.MaxBodyBytes))}, cfg.MaxTextBytes, cfg.MaxBodyBytes)
		return &raw, nil
	}

	redacted := RedactRequestBody(RequestBody{JSON: jsonBody}, cfg.MaxTextBytes, cfg.MaxBodyBytes)
	return &redacted, nil
}

func relayFormatsToStrings(formats []types.RelayFormat) []string {
	if len(formats) == 0 {
		return nil
	}
	out := make([]string, 0, len(formats))
	for _, format := range formats {
		if format == "" {
			continue
		}
		out = append(out, string(format))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cloneStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, len(values))
	copy(out, values)
	return out
}

func hasStreamSummary(summary StreamSummary) bool {
	return summary.Text != "" ||
		summary.FinishReason != "" ||
		summary.StreamEndReason != "" ||
		summary.HasErrors ||
		len(summary.ToolCalls) > 0 ||
		summary.Usage != nil
}
