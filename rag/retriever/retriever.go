package retriever

import (
	"context"
	"strings"
	"time"

	"enterprise-kb-agent/pkg/vectorstore"
)

// KnowledgeRetriever 负责从知识库中检索信息
type KnowledgeRetriever struct {
	store    *vectorstore.Store
	cacheTTL time.Duration
	workers  int
	topK     int
}

// NewKnowledgeRetriever 创建一个新的 KnowledgeRetriever
func NewKnowledgeRetriever(store *vectorstore.Store, cacheTTL time.Duration, workers int, topK int) *KnowledgeRetriever {
	return &KnowledgeRetriever{
		store:    store,
		cacheTTL: cacheTTL,
		workers:  workers,
		topK:     topK,
	}
}

// Search 执行完整的 RAG 检索流程
func (r *KnowledgeRetriever) Search(ctx context.Context, query string) (string, error) {
	// 1. 为查询生成向量
	embeddings, err := r.store.CreateEmbeddings(ctx, []string{query})
	if err != nil || len(embeddings) == 0 {
		return "", err
	}
	queryEmbedding := embeddings[0]

	// 2. 在数据库中进行向量相似度搜索
	retrievedChunks, err := r.store.Query(ctx, queryEmbedding, r.topK)
	if err != nil {
		return "", err
	}

	// 3. 将检索到的文本块组合成上下文
	return strings.Join(retrievedChunks, "\n\n---\n\n"), nil
}
