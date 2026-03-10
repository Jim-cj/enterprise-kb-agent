package main

import (
"context"
"encoding/json"
"fmt"
"log"
"time"

"github.com/jackc/pgx/v5/pgxpool"
"github.com/redis/go-redis/v9"
"github.com/segmentio/kafka-go"
"github.com/sashabaranov/go-openai"
"github.com/unidoc/unipdf/v3/extractor"

"enterprise-kb-agent/internal/utils"
"enterprise-kb-agent/pkg/vectorstore"
)

// FileTask 文件处理任务
type FileTask struct {
ID        string    `json:"id"`
Filename  string    `json:"filename"`
Status    string    `json:"status"`
CreatedAt time.Time `json:"created_at"`
}

func main() {
// 配置
brokers := []string{"localhost:9092"}
topic := "file-process-topic"
groupID := "file-worker-group"

// 初始化数据库
connStr := "postgres://postgres:postgres@localhost:5432/enterprise_kb?sslmode=disable"
pool, err := pgxpool.New(context.Background(), connStr)
if err != nil {
log.Fatalf("连接数据库失败: %v", err)
}
defer pool.Close()

// 初始化Redis
redisClient := redis.NewClient(&redis.Options{
Addr: "localhost:6379",
})
defer redisClient.Close()

// 初始化OpenAI
openaiClient := openai.NewClient("your-api-key")

// 初始化向量存储
store := vectorstore.NewStore(pool, redisClient, openaiClient, "text-embedding-v2")

// 初始化Kafka消费者
reader := kafka.NewReader(kafka.ReaderConfig{
Brokers:  brokers,
Topic:    topic,
GroupID:  groupID,
MinBytes: 10e3,
MaxBytes: 10e6,
})

log.Println("文件处理worker已启动...")
defer reader.Close()

for {
msg, err := reader.ReadMessage(context.Background())
if err != nil {
log.Printf("读取消息失败: %v", err)
continue
}

log.Printf("收到任务: %s", msg.Key)

// 解析任务
var taskData map[string]interface{}
if err := json.Unmarshal(msg.Value, &taskData); err != nil {
log.Printf("解析任务失败: %v", err)
continue
}

// 处理文件
title := taskData["title"].(string)
category := taskData["category"].(string)
content := taskData["content"].(string)
task := taskData["task"].(map[string]interface{})
taskID := task["id"].(string)

// 更新任务状态为处理中
updateTaskStatus(pool, taskID, "processing")

// 处理文档
err = processDocument(store, taskID, title, content, category)

if err != nil {
log.Printf("处理文档失败: %v", err)
updateTaskFailed(pool, taskID, err.Error())
continue
}

// 更新任务状态为完成
updateTaskCompleted(pool, taskID)
log.Printf("任务完成: %s", taskID)
}
}

func processDocument(store *vectorstore.Store, docID, title, content, category string) error {
// 文本分块
chunks := utils.SplitText(content, 500)
log.Printf("文档 %s 分为 %d 个块", docID, len(chunks))

// 保存每个块
for i, chunk := range chunks {
chunkTitle := fmt.Sprintf("%s (第%d部分)", title, i+1)
err := store.SaveKnowledge(docID, chunkTitle, chunk, category)
if err != nil {
return fmt.Errorf("保存知识块失败: %w", err)
}
}

// 清除相关缓存
clearCache(store, docID)

return nil
}

func extractPDFText(fileData []byte) (string, error) {
// 使用unipdf解析PDF（简化实现）
// 实际项目中需要将fileData写入临时文件
// 这里返回简化结果
return string(fileData), nil
}

func updateTaskStatus(pool *pgxpool.Pool, taskID, status string) {
sql := `UPDATE file_tasks SET status = $1 WHERE id = $2`
pool.Exec(context.Background(), sql, status, taskID)
}

func updateTaskFailed(pool *pgxpool.Pool, taskID, errMsg string) {
sql := `UPDATE file_tasks SET status = 'failed', error = $1, completed_at = NOW() WHERE id = $2`
pool.Exec(context.Background(), sql, errMsg, taskID)
}

func updateTaskCompleted(pool *pgxpool.Pool, taskID string) {
sql := `UPDATE file_tasks SET status = 'completed', completed_at = NOW() WHERE id = $1`
pool.Exec(context.Background(), sql, taskID)
}

func clearCache(store *vectorstore.Store, docID string) {
// 清除知识库相关缓存
ctx := context.Background()
store.SetCache("search:"+docID, "", 0)
}

// extractTextFromPDF 从PDF提取文本
func extractTextFromPDF(filePath string) (string, error) {
reader, err := extractor.NewFileReader(filePath)
if err != nil {
return "", err
}

text, err := reader.ExtractText()
if err != nil {
return "", err
}

return text, nil
}
