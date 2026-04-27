package audit

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/types"
)

func TestCaptureUpstreamRequestStoresConvertedJSONAndConversionMetadata(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a", RequestID: "req-upstream"}, nil)
	info := &relaycommon.RelayInfo{
		RelayFormat:             types.RelayFormatOpenAI,
		RequestConversionChain:  []types.RelayFormat{types.RelayFormatOpenAI, types.RelayFormatClaude},
		FinalRequestRelayFormat: types.RelayFormatClaude,
		OriginModelName:         "gpt-4o-mini",
		ParamOverrideAudit:      []string{"set temperature=0"},
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl: "https://example.com",
		},
	}

	ctx.CaptureRelayInfo(info)
	if err := ctx.CaptureUpstreamRequest(info, []byte(`{"model":"claude-3-5-sonnet","temperature":0,"api_key":"secret"}`), false); err != nil {
		t.Fatalf("capture upstream request failed: %v", err)
	}

	if ctx.record == nil || ctx.record.Upstream == nil {
		t.Fatal("expected upstream record to be set")
	}
	if ctx.record.Upstream.RequestFormat != string(types.RelayFormatClaude) {
		t.Fatalf("expected request format %q, got %q", types.RelayFormatClaude, ctx.record.Upstream.RequestFormat)
	}
	if len(ctx.record.Upstream.ConversionChain) != 2 {
		t.Fatalf("expected conversion chain, got %#v", ctx.record.Upstream.ConversionChain)
	}
	if ctx.record.Upstream.ConversionChain[0] != string(types.RelayFormatOpenAI) || ctx.record.Upstream.ConversionChain[1] != string(types.RelayFormatClaude) {
		t.Fatalf("unexpected conversion chain: %#v", ctx.record.Upstream.ConversionChain)
	}
	if len(ctx.record.Upstream.ParamOverrideAudit) != 1 || ctx.record.Upstream.ParamOverrideAudit[0] != "set temperature=0" {
		t.Fatalf("unexpected param override audit: %#v", ctx.record.Upstream.ParamOverrideAudit)
	}
	if ctx.record.Upstream.PassThrough {
		t.Fatal("expected converted upstream request not to be marked pass-through")
	}
	if ctx.record.Upstream.Body == nil {
		t.Fatal("expected upstream body snapshot")
	}
	if ctx.record.Upstream.Body.JSON["api_key"] == "secret" {
		t.Fatalf("expected upstream body secret to be redacted")
	}
	if value, ok := ctx.record.Upstream.Body.JSON["temperature"]; !ok || value != float64(0) {
		t.Fatalf("expected explicit zero value preserved, got %#v", ctx.record.Upstream.Body.JSON["temperature"])
	}
}

func TestCaptureUpstreamRequestRedactsHeadersAndBackfillsChannelMeta(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a", RequestID: "req-upstream-headers"}, nil)
	initialInfo := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatOpenAI,
		OriginModelName: "gpt-4o-mini",
	}
	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatOpenAI,
		OriginModelName: "gpt-4o-mini",
		RequestHeaders: map[string]string{
			"Authorization": "Bearer secret",
			"X-Trace-Id":    "trace-123",
		},
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelId:      7,
			ChannelType:    11,
			ChannelBaseUrl: "https://example.com",
		},
	}

	ctx.CaptureRelayInfo(initialInfo)
	if ctx.record == nil || ctx.record.Channel != nil {
		t.Fatalf("expected channel metadata to be empty before helper backfill, got %#v", ctx.record.Channel)
	}

	if err := ctx.CaptureUpstreamRequest(info, []byte(`{"model":"gpt-4o-mini"}`), false); err != nil {
		t.Fatalf("capture upstream request failed: %v", err)
	}

	if ctx.record.Upstream == nil {
		t.Fatal("expected upstream record to be set")
	}
	if ctx.record.Upstream.Headers["Authorization"] != "[REDACTED]" {
		t.Fatalf("expected authorization header to be redacted, got %#v", ctx.record.Upstream.Headers)
	}
	if ctx.record.Upstream.Headers["X-Trace-Id"] != "trace-123" {
		t.Fatalf("expected non-secret header to be preserved, got %#v", ctx.record.Upstream.Headers)
	}
	if ctx.record.Channel == nil {
		t.Fatal("expected channel metadata to be backfilled")
	}
	if ctx.record.Channel.ID != 7 || ctx.record.Channel.Type != "11" {
		t.Fatalf("unexpected channel metadata: %#v", ctx.record.Channel)
	}
}

func TestCaptureUpstreamRequestMarksPassThroughWithoutPretendingJSONConversion(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a", RequestID: "req-pass-through"}, nil)
	info := &relaycommon.RelayInfo{
		RelayFormat:            types.RelayFormatOpenAIResponses,
		RequestConversionChain: []types.RelayFormat{types.RelayFormatOpenAIResponses},
		OriginModelName:        "gpt-4.1-mini",
	}

	ctx.CaptureRelayInfo(info)
	if err := ctx.CaptureUpstreamRequest(info, []byte(`{"model":"gpt-4.1-mini","input":"hello"}`), true); err != nil {
		t.Fatalf("capture upstream pass-through request failed: %v", err)
	}

	if ctx.record == nil || ctx.record.Upstream == nil {
		t.Fatal("expected upstream record to be set")
	}
	if !ctx.record.Upstream.PassThrough {
		t.Fatal("expected upstream request to be marked pass-through")
	}
	if ctx.record.Upstream.Body == nil {
		t.Fatal("expected upstream body snapshot")
	}
	if ctx.record.Upstream.Body.RawBody == "" {
		t.Fatal("expected raw body for pass-through request")
	}
	if ctx.record.Upstream.Body.JSON != nil {
		t.Fatalf("expected pass-through capture to avoid synthesized json snapshot, got %#v", ctx.record.Upstream.Body.JSON)
	}
	if ctx.record.Upstream.RequestFormat != string(types.RelayFormatOpenAIResponses) {
		t.Fatalf("expected request format %q, got %q", types.RelayFormatOpenAIResponses, ctx.record.Upstream.RequestFormat)
	}
}

func TestCaptureRelayInfoRefreshesChannelMetaOnSecondPass(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a", RequestID: "req-refresh"}, nil)
	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatOpenAIRealtime,
		OriginModelName: "gpt-4o-realtime-preview",
	}

	ctx.CaptureRelayInfo(info)
	if ctx.record == nil || ctx.record.Channel != nil {
		t.Fatalf("expected no channel metadata before init, got %#v", ctx.record.Channel)
	}

	info.ChannelMeta = &relaycommon.ChannelMeta{
		ChannelId:      9,
		ChannelType:    3,
		ChannelBaseUrl: "wss://realtime.example.com",
	}
	ctx.CaptureRelayInfo(info)

	if ctx.record.Channel == nil {
		t.Fatal("expected channel metadata after refresh")
	}
	if ctx.record.Channel.ID != 9 || ctx.record.Channel.Type != "3" {
		t.Fatalf("unexpected channel metadata after refresh: %#v", ctx.record.Channel)
	}
	if ctx.record.Upstream == nil || ctx.record.Upstream.URL != "wss://realtime.example.com" {
		t.Fatalf("expected upstream url to refresh with channel meta, got %#v", ctx.record.Upstream)
	}
}
