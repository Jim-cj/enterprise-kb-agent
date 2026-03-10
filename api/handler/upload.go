package handler

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// UploadHandler 负责处理文件上传相关的HTTP请求
type UploadHandler struct {
	kafkaProducer *kafka.Writer
}

// NewUploadHandler 创建一个新的 UploadHandler
func NewUploadHandler(producer *kafka.Writer) *UploadHandler {
	return &UploadHandler{kafkaProducer: producer}
}

// UploadMessage 是发送到 Kafka 的消息结构
type UploadMessage struct {
	TaskID   string `json:"task_id"`
	FileName string `json:"file_name"`
	Content  []byte `json:"content"`
}

// Upload 是处理 /upload 请求的方法
func (h *UploadHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法获取上传的文件"})
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法读取文件内容"})
		return
	}

	taskID := uuid.New().String()

	msg := UploadMessage{
		TaskID:   taskID,
		FileName: header.Filename,
		Content:  fileBytes,
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "消息序列化失败"})
		return
	}

	err = h.kafkaProducer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(taskID),
		Value: msgBytes,
	})

	if err != nil {
		log.Printf("发送消息到 Kafka 失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "文件处理任务创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_id": taskID})
}

// GetTaskStatus 是处理 /task/:task_id 请求的方法
func (h *UploadHandler) GetTaskStatus(c *gin.Context) {
	// TODO: 实现从Redis或数据库查询任务状态的逻辑
	taskID := c.Param("task_id")
	c.JSON(http.StatusOK, gin.H{"task_id": taskID, "status": "pending"})
}
