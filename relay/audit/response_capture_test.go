package audit

import (
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/types"
)

func TestEmbeddingSummaryOmitsVectors(t *testing.T) {
	summary := BuildEmbeddingSummary([][]float32{{1, 2, 3}}, 1, 3)
	if summary.Type != "embedding" {
		t.Fatalf("unexpected summary type: %#v", summary)
	}
	if summary.VectorCount != 1 || summary.VectorDimension != 3 {
		t.Fatalf("unexpected embedding summary: %#v", summary)
	}
	if len(summary.Results) != 0 {
		t.Fatalf("expected no rerank results in embedding summary: %#v", summary)
	}
}

func TestErrorStatusCapturedFromNewAPIError(t *testing.T) {
	ctx := NewContext(Config{NodeName: "node-a"}, nil)
	err := types.NewError(fmt.Errorf("boom"), types.ErrorCodeDoRequestFailed)
	ctx.MarkError(err)
	if ctx.record == nil || ctx.record.Error == nil {
		t.Fatal("expected error to be captured")
	}
	if ctx.record.Error.Message == "" {
		t.Fatalf("expected error message in record: %#v", ctx.record.Error)
	}
	if ctx.record.Status != "error" {
		t.Fatalf("expected error status, got %q", ctx.record.Status)
	}
}

func TestBuildRerankSummaryCapturesScoresOnly(t *testing.T) {
	summary := BuildRerankSummary([]any{
		map[string]any{"index": float64(1), "relevance_score": 0.9, "document": "secret"},
	})
	if summary.Type != "rerank" {
		t.Fatalf("unexpected summary type: %#v", summary)
	}
	if len(summary.Results) != 1 {
		t.Fatalf("expected one result, got %#v", summary.Results)
	}
	if summary.Results[0].Index != 1 || summary.Results[0].RelevanceScore != 0.9 {
		t.Fatalf("unexpected rerank summary: %#v", summary.Results[0])
	}
}

func TestBuildOpenAITextResponseSummaryCapturesTextAndToolCalls(t *testing.T) {
	resp := &dto.OpenAITextResponse{
		Choices: []dto.OpenAITextResponseChoice{
			{
				Message: dto.Message{
					Role:    "assistant",
					Content: "hello",
				},
				FinishReason: "tool_calls",
			},
		},
	}
	resp.Choices[0].Message.SetToolCalls([]dto.ToolCallResponse{
		{
			ID:   "call_1",
			Type: "function",
			Function: dto.FunctionResponse{
				Name:      "weather",
				Arguments: `{"city":"Shanghai"}`,
			},
		},
	})

	summary := BuildOpenAITextResponseSummary(resp)
	if summary.Text != "hello" {
		t.Fatalf("unexpected summary text: %#v", summary)
	}
	if summary.FinishReason != "tool_calls" {
		t.Fatalf("unexpected finish reason: %#v", summary)
	}
	if len(summary.ToolCalls) != 1 {
		t.Fatalf("expected one tool call, got %#v", summary.ToolCalls)
	}
	if summary.ToolCalls[0].Name != "weather" || summary.ToolCalls[0].Payload["city"] != "Shanghai" {
		t.Fatalf("unexpected tool call summary: %#v", summary.ToolCalls[0])
	}
}
