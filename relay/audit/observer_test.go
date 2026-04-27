package audit

import (
	"testing"

	"github.com/QuantumNous/new-api/dto"
)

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
		t.Fatalf("unexpected end reason: %q", s.StreamEndReason)
	}
	if s.HasErrors {
		t.Fatal("expected has_errors to be false")
	}
}

func TestObserverUpdatesToolCallsAndUsage(t *testing.T) {
	o := NewObserver()
	o.OnToolCall("weather", "call_1", map[string]any{"city": "Shanghai"})
	o.OnToolCall("", "call_1", map[string]any{"city": "Hangzhou"})
	o.OnUsage(dto.Usage{PromptTokens: 3, CompletionTokens: 5, TotalTokens: 8})

	s := o.Snapshot()
	if len(s.ToolCalls) != 1 {
		t.Fatalf("expected one tool call, got %d", len(s.ToolCalls))
	}
	if s.ToolCalls[0].Name != "weather" {
		t.Fatalf("unexpected tool name: %#v", s.ToolCalls[0])
	}
	if s.ToolCalls[0].Payload["city"] != "Hangzhou" {
		t.Fatalf("expected payload update, got %#v", s.ToolCalls[0].Payload)
	}
	if s.Usage == nil || s.Usage.TotalTokens != 8 {
		t.Fatalf("expected usage snapshot, got %#v", s.Usage)
	}
}

func TestToolPayloadFromJSONStringParsesJSONObject(t *testing.T) {
	payload := ToolPayloadFromJSONString(`{"city":"Shanghai","count":1}`)
	if payload["city"] != "Shanghai" {
		t.Fatalf("unexpected payload: %#v", payload)
	}
	if payload["count"] != float64(1) {
		t.Fatalf("unexpected numeric payload: %#v", payload)
	}
}
