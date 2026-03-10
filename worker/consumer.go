package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/ledongthuc/pdf"
	"github.com/segmentio/kafka-go"

	"enterprise-kb-agent/api/handler" // To get UploadMessage struct
	"enterprise-kb-agent/config"
	"enterprise-kb-agent/pkg/vectorstore"
	"enterprise-kb-agent/splitter"
)

// Consumer 负责从 Kafka 消费消息并处理文件
type Consumer struct {
	reader *kafka.Reader
	store  *vectorstore.Store
}

// NewConsumer 创建一个新的 Consumer
func NewConsumer(cfg *config.Config, store *vectorstore.Store) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Kafka.Brokers,
		Topic:    cfg.Kafka.Topic,
		GroupID:  "enterprise-kb-workers",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	return &Consumer{
		reader: reader,
		store:  store,
	}
}

// Start 开始消费消息
func (c *Consumer) Start(ctx context.Context) {
	log.Println("Kafka 消费者启动...")
	defer c.reader.Close()

	for {
		select {
		case <-ctx.Done():
			log.Println("Kafka 消费者正在关闭...")
			return
		default:
			m, err := c.reader.ReadMessage(ctx)
			if err != nil {
				log.Printf("读取 Kafka 消息失败: %v", err)
				continue
			}
			go c.handleMessage(m) // 使用 goroutine 并发处理消息
		}
	}
}

// handleMessage 处理单条 Kafka 消息
func (c *Consumer) handleMessage(m kafka.Message) {
	log.Printf("开始处理任务: %s", string(m.Key))

	var msg handler.UploadMessage
	if err := json.Unmarshal(m.Value, &msg); err != nil {
		log.Printf("任务 %s: 消息反序列化失败: %v", string(m.Key), err)
		return
	}

	// 使用 go-pdf 从 PDF 中提取文本
	allText, err := c.extractPDFText(msg.Content)
	if err != nil {
		log.Printf("任务 %s: 提取PDF文本失败: %v", msg.TaskID, err)
		return
	}

	log.Printf("任务 %s (%s) 文本提取完成，总长度: %d", msg.TaskID, msg.FileName, len(allText))

	// 文本分块
	splitter := splitter.NewSimpleSplitter(1000, 200) // 块大小1000，重叠200（暂未实现）
	chunks := splitter.Split(allText)
	log.Printf("任务 %s: 文本被分割成 %d 个块", msg.TaskID, len(chunks))

	if len(chunks) == 0 {
		log.Printf("任务 %s: 没有提取到有效文本", msg.TaskID)
		return
	}

	// 为每个块生成向量
	embeddings, err := c.store.CreateEmbeddings(context.Background(), chunks)
	if err != nil {
		log.Printf("任务 %s: 生成向量失败: %v", msg.TaskID, err)
		return
	}
	log.Printf("任务 %s: 成功生成 %d 个向量", msg.TaskID, len(embeddings))

	// 将块和向量存入数据库
	var chunksToInsert []vectorstore.Chunk
	for i, chunkText := range chunks {
		chunksToInsert = append(chunksToInsert, vectorstore.Chunk{
			Content:   chunkText,
			Embedding: embeddings[i],
		})
	}

	if err := c.store.BatchInsertChunks(context.Background(), chunksToInsert); err != nil {
		log.Printf("任务 %s: 批量插入数据库失败: %v", msg.TaskID, err)
		return
	}
	log.Printf("任务 %s: 成功将 %d 个块存入数据库", msg.TaskID, len(chunksToInsert))

	// TODO: 下一步 - 更新任务状态到 Redis
}

// extractPDFText 使用 go-pdf 从 PDF 内容中提取文本
func (c *Consumer) extractPDFText(content []byte) (string, error) {
	// 将内容写入临时文件
	tmpFile, err := os.CreateTemp("", "*.pdf")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(content); err != nil {
		tmpFile.Close()
		return "", err
	}
	tmpFile.Close()

	// 打开 PDF 文件
	f, r, err := pdf.Open(tmpFile.Name())
	if err != nil {
		return "", err
	}
	defer f.Close()

	// 读取所有页面的文本
	var buf bytes.Buffer
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}

		text, err := p.GetPlainText(nil)
		if err != nil {
			log.Printf("提取第 %d 页文本失败: %v", i, err)
			continue
		}

		if text != "" {
			buf.WriteString(text)
			buf.WriteString("\n")
		}
	}

	return buf.String(), nil
}
