-- 启用 pgvector 扩展
CREATE EXTENSION IF NOT EXISTS vector;

-- 创建知识块表
CREATE TABLE IF NOT EXISTS knowledge_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID, -- 关联的原始文档ID（如果需要）
    content TEXT NOT NULL, -- 文本块内容
    embedding VECTOR(1536) NOT NULL, -- 向量，维度与 text-embedding-v2 匹配
    metadata JSONB, -- 其他元数据，如文件名、页码等
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 为向量列创建索引以加速相似度搜索
-- 使用 IVFFlat 索引，适用于大规模数据集
-- 在插入大量数据后创建索引效果更佳
CREATE INDEX IF NOT EXISTS idx_chunks_embedding_ivfflat ON knowledge_chunks USING ivfflat (embedding vector_l2_ops) WITH (lists = 100);

-- 或者，对于中小型数据集，使用 HNSW 索引，它在构建时较慢，但查询速度更快且更准确
-- CREATE INDEX IF NOT EXISTS idx_chunks_embedding_hnsw ON knowledge_chunks USING hnsw (embedding vector_l2_ops);
