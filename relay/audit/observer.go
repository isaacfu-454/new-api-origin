package audit

import (
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
)

type Observer struct {
	mu              sync.Mutex
	textBuilder     strings.Builder
	toolCalls       []ToolCallSummary
	finishReason    string
	streamEndReason string
	hasErrors       bool
	usage           *dto.Usage
}

func NewObserver() *Observer {
	return &Observer{}
}

func (o *Observer) OnTextDelta(delta string) {
	if o == nil || delta == "" {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.textBuilder.WriteString(delta)
}

func (o *Observer) OnToolCall(name, callID string, payload map[string]any) {
	if o == nil {
		return
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	summary := ToolCallSummary{
		Name:    strings.TrimSpace(name),
		CallID:  strings.TrimSpace(callID),
		Payload: cloneMap(payload),
	}
	for i := range o.toolCalls {
		if summary.CallID != "" && o.toolCalls[i].CallID == summary.CallID {
			if summary.Name != "" {
				o.toolCalls[i].Name = summary.Name
			}
			if len(summary.Payload) > 0 {
				o.toolCalls[i].Payload = summary.Payload
			}
			return
		}
	}
	o.toolCalls = append(o.toolCalls, summary)
}

func (o *Observer) OnUsage(usage dto.Usage) {
	if o == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	usageCopy := usage
	o.usage = &usageCopy
}

func (o *Observer) OnFinish(reason string) {
	if o == nil {
		return
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.finishReason = reason
}

func (o *Observer) OnStreamStatus(reason string, hasErrors bool) {
	if o == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.streamEndReason = strings.TrimSpace(reason)
	o.hasErrors = hasErrors
}

func (o *Observer) Snapshot() StreamSummary {
	if o == nil {
		return StreamSummary{}
	}
	o.mu.Lock()
	defer o.mu.Unlock()

	summary := StreamSummary{
		Text:            o.textBuilder.String(),
		FinishReason:    o.finishReason,
		StreamEndReason: o.streamEndReason,
		HasErrors:       o.hasErrors,
		ToolCalls:       cloneToolCalls(o.toolCalls),
	}
	if o.usage != nil {
		usageCopy := *o.usage
		summary.Usage = &usageCopy
	}
	return summary
}

func ToolPayloadFromJSONString(raw string) map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var payload map[string]any
	if err := common.UnmarshalJsonStr(raw, &payload); err != nil {
		return nil
	}
	return payload
}

func ToolPayloadFromValue(value any) map[string]any {
	if value == nil {
		return nil
	}
	switch typed := value.(type) {
	case map[string]any:
		return cloneMap(typed)
	default:
		data, err := common.Marshal(value)
		if err != nil {
			return nil
		}
		return ToolPayloadFromJSONString(string(data))
	}
}

func cloneToolCalls(in []ToolCallSummary) []ToolCallSummary {
	if len(in) == 0 {
		return nil
	}
	out := make([]ToolCallSummary, len(in))
	for i := range in {
		out[i] = ToolCallSummary{
			Name:    in[i].Name,
			CallID:  in[i].CallID,
			Payload: cloneMap(in[i].Payload),
		}
	}
	return out
}

func cloneMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
