package vectorstore

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
	"github.com/redis/go-redis/v9"
	"github.com/sashabaranov/go-openai"
)

// Chunk 代表一个文本块及其向量
type Chunk struct {
	Content   string
	Embedding []float32
}

// Store 封装了与数据库和缓存的交互
type Store struct {
	db             *pgxpool.Pool
	cache          *redis.Client
	openaiClient   *openai.Client
	embeddingModel openai.EmbeddingModel
}

// NewStore 创建一个新的 Store 实例
func NewStore(db *pgxpool.Pool, cache *redis.Client, openaiClient *openai.Client, embeddingModel string) *Store {
	return &Store{
		db:             db,
		cache:          cache,
		openaiClient:   openaiClient,
		embeddingModel: openai.EmbeddingModel(embeddingModel),
	}
}

// CreateEmbeddings 为一批文本块创建向量嵌入
func (s *Store) CreateEmbeddings(ctx context.Context, chunks []string) ([][]float32, error) {
	req := openai.EmbeddingRequest{
		Input: chunks,
		Model: s.embeddingModel,
	}

	resp, err := s.openaiClient.CreateEmbeddings(ctx, req)
	if err != nil {
		return nil, err
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, item := range resp.Data {
		embeddings[i] = item.Embedding
	}

	return embeddings, nil
}

// BatchInsertChunks 批量将文本块和向量插入数据库
func (s *Store) BatchInsertChunks(ctx context.Context, chunks []Chunk) error {
	batch := &pgx.Batch{}
	for _, chunk := range chunks {
		batch.Queue(`INSERT INTO knowledge_chunks (content, embedding) VALUES ($1, $2)`, chunk.Content, pgvector.NewVector(chunk.Embedding))
	}

	br := s.db.SendBatch(ctx, batch)
	defer br.Close()

	_, err := br.Exec()
	return err
}

// Query 接收一个查询向量，并返回数据库中最相似的 K 个文本块
func (s *Store) Query(ctx context.Context, queryEmbedding []float32, topK int) ([]string, error) {
	rows, err := s.db.Query(ctx, `SELECT content FROM knowledge_chunks ORDER BY embedding <-> $1 LIMIT $2`, pgvector.NewVector(queryEmbedding), topK)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		results = append(results, content)
	}

	return results, nil
}

// TODO: 在此添加与数据库交互的方法，例如：
// - SaveMessage(sessionID, role, content string, metadata map[string]interface{}) error
// - GetMessages(sessionID string, limit int) ([]Message, error)
