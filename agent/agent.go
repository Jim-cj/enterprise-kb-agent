package agent

import (
	"context"
	"fmt"

	"enterprise-kb-agent/mcp/tools"
	"enterprise-kb-agent/pkg/vectorstore"

	"github.com/sashabaranov/go-openai"
)

// Agent 定义了智能体的核心结构
type Agent struct {
	client   *openai.Client
	registry *tools.Registry
	store    *vectorstore.Store
	model    string
}

// NewAgent 创建一个新的 Agent 实例
func NewAgent(client *openai.Client, registry *tools.Registry, store *vectorstore.Store, model string) *Agent {
	return &Agent{
		client:   client,
		registry: registry,
		store:    store,
		model:    model,
	}
}

// ChatStream 执行 RAG 对话并返回一个流
func (a *Agent) ChatStream(ctx context.Context, userInput string) (<-chan string, error) {
	out := make(chan string)

	// 1. 使用 retriever 工具进行搜索
	retriever, _ := a.registry.Execute(ctx, "search_knowledge", []byte(fmt.Sprintf(`{"query": "%s"}`, userInput)))

	go func() {
		defer close(out)

		// 2. 构建 Prompt
		systemPrompt := `你是一个企业知识库AI助手。请根据下面提供的“知识库上下文”来回答用户的问题。上下文用三引号分隔。如果上下文中没有足够信息，就回答“根据现有知识库信息，我无法回答您的问题”。`
		prompt := fmt.Sprintf("知识库上下文:\n\"\"\"\n%s\n\"\"\"\n\n用户问题: %s", retriever, userInput)

		// 3. 创建与 LLM 的对话
		messages := []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		}

		// 4. 创建流式请求
		req := openai.ChatCompletionRequest{
			Model:    a.model,
			Messages: messages,
			Stream:   true,
		}

		stream, err := a.client.CreateChatCompletionStream(ctx, req)
		if err != nil {
			// 在流中发送错误信息
			out <- fmt.Sprintf("Error: %v", err)
			return
		}
		defer stream.Close()

		// 5. 处理流式响应
		for {
			response, err := stream.Recv()
			if err != nil { // 包括 io.EOF
				return
			}
			out <- response.Choices[0].Delta.Content
		}
	}()

	return out, nil
}
