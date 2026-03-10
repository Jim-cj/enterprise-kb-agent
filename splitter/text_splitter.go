package splitter

import (
	"strings"
)

// TextSplitter 定义了文本分块的接口
type TextSplitter interface {
	Split(text string) []string
}

// SimpleSplitter 是一个简单的文本分块器
type SimpleSplitter struct {
	ChunkSize    int
	ChunkOverlap int
}

// NewSimpleSplitter 创建一个新的 SimpleSplitter
func NewSimpleSplitter(chunkSize, chunkOverlap int) *SimpleSplitter {
	return &SimpleSplitter{
		ChunkSize:    chunkSize,
		ChunkOverlap: chunkOverlap,
	}
}

// Split 将文本按句子分割，并组合成不超过 ChunkSize 的块
func (s *SimpleSplitter) Split(text string) []string {
	// 简单的按换行符分割，实际项目中可使用更复杂的句子分割库
	sentences := strings.Split(text, "\n")

	var chunks []string
	var currentChunk strings.Builder

	for _, sentence := range sentences {
		if sentence == "" {
			continue
		}
		// 如果当前块加上新句子超过了块大小，则保存当前块并开始新块
		if currentChunk.Len()+len(sentence) > s.ChunkSize && currentChunk.Len() > 0 {
			chunks = append(chunks, currentChunk.String())
			// 重叠逻辑：可以从前一个块的末尾取一部分开始新块
			// 为简化，这里我们不实现重叠
			currentChunk.Reset()
		}
		currentChunk.WriteString(sentence)
		currentChunk.WriteString("\n")
	}

	// 添加最后一个块
	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}
