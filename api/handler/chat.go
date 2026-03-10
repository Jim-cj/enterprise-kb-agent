package handler

import (
	"io"
	"net/http"

	"enterprise-kb-agent/agent"

	"github.com/gin-gonic/gin"
)

// ChatHandler 负责处理对话相关的HTTP请求
type ChatHandler struct {
	agent *agent.Agent
}

// NewChatHandler 创建一个新的 ChatHandler
func NewChatHandler(agent *agent.Agent) *ChatHandler {
	return &ChatHandler{agent: agent}
}

// ChatRequest 对话请求的结构体
type ChatRequest struct {
	Query string `json:"query"`
}

// Chat 是处理 /chat 请求的方法，使用 SSE 进行流式响应
func (h *ChatHandler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 获取 agent 返回的流
	stream, err := h.agent.ChatStream(c.Request.Context(), req.Query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建对话流失败"})
		return
	}

	// 设置 SSE Headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*") // 允许跨域

	// 使用 Gin 的 Stream 方法来写入流式数据
	c.Stream(func(w io.Writer) bool {
		// 从 channel 中读取数据
		if msg, ok := <-stream; ok {
			// 按照 SSE 格式写入数据
			// 格式: data: {your_json_string}\n\n
			c.SSEvent("message", msg)
			return true // 保持连接
		}
		return false // 关闭连接
	})
}
