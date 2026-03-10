package tools

import (
	"context"

	"github.com/sashabaranov/go-openai"
)

// Tool 定义了Agent可以使用的工具接口
type Tool interface {
	Name() string
	Schema() openai.Tool
	Execute(ctx context.Context, args []byte) (string, error)
}

// Registry 是工具的注册表
type Registry struct {
	tools map[string]Tool
}

// NewRegistry 创建一个新的注册表
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

// Register 注册一个新工具
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Execute 执行指定名称的工具
func (r *Registry) Execute(ctx context.Context, name string, args []byte) (string, error) {
	tool, ok := r.tools[name]
	if !ok {
		return "", nil // or return an error
	}
	return tool.Execute(ctx, args)
}

// List 返回所有已注册工具的OpenAI schema
func (r *Registry) List() []openai.Tool {
	var schemas []openai.Tool
	for _, tool := range r.tools {
		schemas = append(schemas, tool.Schema())
	}
	return schemas
}
