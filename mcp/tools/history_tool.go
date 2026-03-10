package tools

import (
	"context"
	"encoding/json"
	"enterprise-kb-agent/pkg/vectorstore"

	"github.com/sashabaranov/go-openai"
)

// HistoryTool 获取历史消息的工具
type HistoryTool struct {
	store *vectorstore.Store
}

func NewHistoryTool(store *vectorstore.Store) *HistoryTool {
	return &HistoryTool{store: store}
}

func (t *HistoryTool) Name() string {
	return "get_chat_history"
}

func (t *HistoryTool) Schema() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        t.Name(),
			Description: "获取当前用户的历史对话消息",
			Parameters:  json.RawMessage(`{"type": "object", "properties": {"limit": {"type": "integer", "description": "要获取的消息数量"}}, "required": ["limit"]}`),
		},
	}
}

func (t *HistoryTool) Execute(ctx context.Context, args []byte) (string, error) {
	// TODO: 实现从 store 中获取历史消息的逻辑
	return "history tool execution result", nil
}
