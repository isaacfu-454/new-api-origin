package audit

import (
	"reflect"
	"strings"

	"github.com/QuantumNous/new-api/dto"
)

func BuildEmbeddingSummary(vectors any, count, dim int) ResponseSummary {
	if count <= 0 {
		count = inferVectorCount(vectors)
	}
	if dim <= 0 {
		dim = inferVectorDimension(vectors)
	}
	return ResponseSummary{
		Type:            "embedding",
		VectorCount:     count,
		VectorDimension: dim,
	}
}

func BuildImageSummary(count int, quality, size string) ResponseSummary {
	return ResponseSummary{
		Type:         "image",
		ImageCount:   count,
		ImageQuality: strings.TrimSpace(quality),
		ImageSize:    strings.TrimSpace(size),
	}
}

func BuildRerankSummary(results []any) ResponseSummary {
	summary := ResponseSummary{
		Type:    "rerank",
		Results: make([]RerankResultSummary, 0, len(results)),
	}
	for _, result := range results {
		switch typed := result.(type) {
		case dto.RerankResponseResult:
			summary.Results = append(summary.Results, RerankResultSummary{
				Index:          typed.Index,
				RelevanceScore: typed.RelevanceScore,
			})
		case *dto.RerankResponseResult:
			if typed == nil {
				continue
			}
			summary.Results = append(summary.Results, RerankResultSummary{
				Index:          typed.Index,
				RelevanceScore: typed.RelevanceScore,
			})
		case map[string]any:
			item := RerankResultSummary{}
			if index, ok := typed["index"].(float64); ok {
				item.Index = int(index)
			}
			if score, ok := typed["relevance_score"].(float64); ok {
				item.RelevanceScore = score
			}
			summary.Results = append(summary.Results, item)
		}
	}
	return summary
}

func BuildTextSummary(text, finishReason string) ResponseSummary {
	return ResponseSummary{
		Type:         "text",
		Text:         strings.TrimSpace(text),
		FinishReason: strings.TrimSpace(finishReason),
	}
}

func BuildOpenAITextResponseSummary(resp *dto.OpenAITextResponse) ResponseSummary {
	if resp == nil {
		return ResponseSummary{}
	}

	summary := ResponseSummary{Type: "text"}
	var textBuilder strings.Builder
	for _, choice := range resp.Choices {
		content := strings.TrimSpace(choice.Message.StringContent())
		if content == "" && choice.Message.ReasoningContent != nil {
			content = strings.TrimSpace(*choice.Message.ReasoningContent)
		}
		if content == "" && choice.Message.Reasoning != nil {
			content = strings.TrimSpace(*choice.Message.Reasoning)
		}
		if content != "" {
			if textBuilder.Len() > 0 {
				textBuilder.WriteString("\n")
			}
			textBuilder.WriteString(content)
		}
		if summary.FinishReason == "" && choice.FinishReason != "" {
			summary.FinishReason = choice.FinishReason
		}
		for _, toolCall := range choice.Message.ParseToolCalls() {
			summary.ToolCalls = append(summary.ToolCalls, ToolCallSummary{
				Name:    strings.TrimSpace(toolCall.Function.Name),
				CallID:  strings.TrimSpace(toolCall.ID),
				Payload: ToolPayloadFromJSONString(toolCall.Function.Arguments),
			})
		}
	}
	summary.Text = textBuilder.String()
	return summary
}

func inferVectorCount(vectors any) int {
	value := reflect.ValueOf(vectors)
	if !value.IsValid() {
		return 0
	}
	if value.Kind() == reflect.Slice || value.Kind() == reflect.Array {
		return value.Len()
	}
	return 0
}

func inferVectorDimension(vectors any) int {
	value := reflect.ValueOf(vectors)
	if !value.IsValid() {
		return 0
	}
	if value.Kind() != reflect.Slice && value.Kind() != reflect.Array {
		return 0
	}
	if value.Len() == 0 {
		return 0
	}
	first := value.Index(0)
	if first.Kind() == reflect.Interface && !first.IsNil() {
		first = first.Elem()
	}
	if first.Kind() == reflect.Slice || first.Kind() == reflect.Array {
		return first.Len()
	}
	return 0
}

func usagePtr(usage *dto.Usage) *dto.Usage {
	if usage == nil {
		return nil
	}
	clone := *usage
	return &clone
}

func responseSummaryPtr(summary *ResponseSummary) *ResponseSummary {
	if summary == nil {
		return nil
	}
	clone := *summary
	if len(summary.Results) > 0 {
		clone.Results = append([]RerankResultSummary(nil), summary.Results...)
	}
	return &clone
}

func responseSummaryFromRerankResults(results []dto.RerankResponseResult) *ResponseSummary {
	if len(results) == 0 {
		return nil
	}
	items := make([]any, 0, len(results))
	for _, result := range results {
		items = append(items, result)
	}
	summary := BuildRerankSummary(items)
	return &summary
}

func normalizeEmbeddingDimension(request *dto.EmbeddingRequest) int {
	if request == nil || request.Dimensions == nil || *request.Dimensions <= 0 {
		return 0
	}
	return *request.Dimensions
}

func normalizeEmbeddingCount(request *dto.EmbeddingRequest) int {
	if request == nil {
		return 0
	}
	return len(request.ParseInput())
}

func normalizeImageCount(request *dto.ImageRequest) int {
	if request == nil || request.N == nil || *request.N == 0 {
		return 1
	}
	return int(*request.N)
}

func normalizeRerankResults(results []dto.RerankResponseResult) []any {
	if len(results) == 0 {
		return nil
	}
	items := make([]any, 0, len(results))
	for _, result := range results {
		items = append(items, result)
	}
	return items
}

func hasResponseSummary(summary ResponseSummary) bool {
	return summary.Type != "" ||
		summary.Text != "" ||
		summary.FinishReason != "" ||
		len(summary.ToolCalls) > 0 ||
		summary.ImageCount > 0 ||
		summary.ImageQuality != "" ||
		summary.ImageSize != "" ||
		summary.VectorCount > 0 ||
		summary.VectorDimension > 0 ||
		len(summary.Results) > 0
}
