package audit

import (
	"errors"
	"strings"

	"github.com/QuantumNous/new-api/dto"
)

type RouteInfo struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

type SubjectInfo struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type ChannelInfo struct {
	ID   int    `json:"id,omitempty"`
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
}

type RequestInfo struct {
	Model   string            `json:"model,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    *RequestBody      `json:"body,omitempty"`
}

type UpstreamInfo struct {
	Provider           string            `json:"provider,omitempty"`
	URL                string            `json:"url,omitempty"`
	Model              string            `json:"model,omitempty"`
	Headers            map[string]string `json:"headers,omitempty"`
	RequestFormat      string            `json:"request_format,omitempty"`
	ConversionChain    []string          `json:"conversion_chain,omitempty"`
	ParamOverrideAudit []string          `json:"param_override_audit,omitempty"`
	PassThrough        bool              `json:"pass_through,omitempty"`
	Body               *RequestBody      `json:"body,omitempty"`
}

type ToolCallSummary struct {
	Name    string         `json:"name,omitempty"`
	CallID  string         `json:"call_id,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}

type StreamSummary struct {
	Text            string            `json:"text,omitempty"`
	FinishReason    string            `json:"finish_reason,omitempty"`
	StreamEndReason string            `json:"stream_end_reason,omitempty"`
	HasErrors       bool              `json:"has_errors,omitempty"`
	ToolCalls       []ToolCallSummary `json:"tool_calls,omitempty"`
	Usage           *dto.Usage        `json:"usage,omitempty"`
}

type RerankResultSummary struct {
	Index          int     `json:"index,omitempty"`
	RelevanceScore float64 `json:"relevance_score,omitempty"`
}

type ResponseSummary struct {
	Type            string                `json:"type,omitempty"`
	Text            string                `json:"text,omitempty"`
	FinishReason    string                `json:"finish_reason,omitempty"`
	ToolCalls       []ToolCallSummary     `json:"tool_calls,omitempty"`
	ImageCount      int                   `json:"image_count,omitempty"`
	ImageQuality    string                `json:"image_quality,omitempty"`
	ImageSize       string                `json:"image_size,omitempty"`
	VectorCount     int                   `json:"vector_count,omitempty"`
	VectorDimension int                   `json:"vector_dimension,omitempty"`
	Results         []RerankResultSummary `json:"results,omitempty"`
}

type ResponseInfo struct {
	StatusCode int              `json:"status_code"`
	Usage      *dto.Usage       `json:"usage,omitempty"`
	Summary    *ResponseSummary `json:"summary,omitempty"`
	Stream     *StreamSummary   `json:"stream,omitempty"`
}

type ErrorInfo struct {
	Type    string `json:"type,omitempty"`
	Message string `json:"message,omitempty"`
}

type TimingInfo struct {
	DurationMs int64 `json:"duration_ms"`
}

type Record struct {
	Type      string        `json:"type"`
	Timestamp string        `json:"ts"`
	RequestID string        `json:"request_id"`
	Node      string        `json:"node,omitempty"`
	Status    string        `json:"status"`
	Route     *RouteInfo    `json:"route,omitempty"`
	Subject   *SubjectInfo  `json:"subject,omitempty"`
	Channel   *ChannelInfo  `json:"channel,omitempty"`
	Request   *RequestInfo  `json:"request,omitempty"`
	Upstream  *UpstreamInfo `json:"upstream_request,omitempty"`
	Response  *ResponseInfo `json:"response,omitempty"`
	Error     *ErrorInfo    `json:"error,omitempty"`
	Timing    *TimingInfo   `json:"timing,omitempty"`
}

func (r *Record) Validate() error {
	if r == nil {
		return errors.New("record is nil")
	}
	if strings.TrimSpace(r.Type) == "" {
		return errors.New("type is required")
	}
	if strings.TrimSpace(r.Timestamp) == "" {
		return errors.New("timestamp is required")
	}
	if strings.TrimSpace(r.RequestID) == "" {
		return errors.New("request_id is required")
	}
	if strings.TrimSpace(r.Status) == "" {
		return errors.New("status is required")
	}
	return nil
}
