package tools

import (
	"context"
	"encoding/json"

	"github.com/sashabaranov/go-openai"
	"enterprise-kb-agent/rag/retriever"
)

// SearchTool 知识库搜索工具
type SearchTool struct {
	retriever *retriever.KnowledgeRetriever
}

func NewSearchTool(retriever *retriever.KnowledgeRetriever) *SearchTool {
	return &SearchTool{retriever: retriever}
}

func (t *SearchTool) Name() string {
	return "search_knowledge"
}

func (t *SearchTool) Schema() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        t.Name(),
			Description: "在企业知识库中搜索与问题相关的信息",
			Parameters:  json.RawMessage(`{"type": "object", "properties": {"query": {"type": "string", "description": "要搜索的问题或关键词"}}, "required": ["query"]}`),
		},
	}
}

func (t *SearchTool) Execute(ctx context.Context, args []byte) (string, error) {
	type toolArgs struct {
		Query string `json:"query"`
	}
	var parsedArgs toolArgs
	if err := json.Unmarshal(args, &parsedArgs); err != nil {
		return "", err
	}

	return t.retriever.Search(ctx, parsedArgs.Query)
}
