package interfaces

import (
	"context"

	"github.com/xiayang-xiao/weknora-image-qa/internal/types"
)

// ==========================================
// 向量数据库接口定义
// ==========================================

// VectorSearchRequest represents a vector search request
type VectorSearchRequest struct {
	// Query text
	Query string `json:"query"`
	// Maximum results to return
	TopK int `json:"top_k"`
	// Vector similarity threshold (0-1)
	Threshold float64 `json:"threshold"`
	// Knowledge base IDs to filter (optional)
	KnowledgeBaseIDs []string `json:"knowledge_base_ids,omitempty"`
}

// VectorSearchResponse represents a vector search response
type VectorSearchResponse struct {
	// Search results
	Results []*types.SearchResult `json:"results"`
	// Raw response from vector database
	RawResponse interface{} `json:"raw_response,omitempty"`
}

// VectorDatabase defines the interface for vector databases
type VectorDatabase interface {
	// Name returns the database name
	Name() string
	// Search performs a semantic search
	Search(ctx context.Context, req *VectorSearchRequest) (*VectorSearchResponse, error)
	// InsertChunks inserts document chunks into the vector database
	InsertChunks(ctx context.Context, chunks []*types.Chunk) error
	// DeleteKnowledge deletes all chunks for a knowledge
	DeleteKnowledge(ctx context.Context, knowledgeID string) error
}

// ==========================================
// 关系数据库接口定义
// ==========================================

// KnowledgeFilter represents filters for querying knowledge
type KnowledgeFilter struct {
	// Knowledge base ID
	KnowledgeBaseID string `json:"knowledge_base_id,omitempty"`
	// File type filter
	FileType string `json:"file_type,omitempty"`
	// Keyword filter (for filename/title)
	Keyword string `json:"keyword,omitempty"`
	// Offset for pagination
	Offset int `json:"offset"`
	// Limit for pagination
	Limit int `json:"limit"`
}

// ChunkFilter represents filters for querying chunks
type ChunkFilter struct {
	// Knowledge ID
	KnowledgeID string `json:"knowledge_id,omitempty"`
	// Chunk type filter
	ChunkType string `json:"chunk_type,omitempty"`
}

// RelationalDatabase defines the interface for relational databases
type RelationalDatabase interface {
	// Name returns the database name
	Name() string

	// ==========================================
	// Knowledge operations
	// ==========================================

	// GetKnowledgeByID retrieves a knowledge by ID
	GetKnowledgeByID(ctx context.Context, id string) (*types.Knowledge, error)
	// ListKnowledge lists knowledge with filters
	ListKnowledge(ctx context.Context, filter *KnowledgeFilter) ([]*types.Knowledge, int64, error)
	// CreateKnowledge creates a new knowledge
	CreateKnowledge(ctx context.Context, knowledge *types.Knowledge) error
	// UpdateKnowledge updates a knowledge
	UpdateKnowledge(ctx context.Context, knowledge *types.Knowledge) error
	// DeleteKnowledge deletes a knowledge
	DeleteKnowledge(ctx context.Context, id string) error

	// ==========================================
	// Chunk operations
	// ==========================================

	// GetChunkByID retrieves a chunk by ID
	GetChunkByID(ctx context.Context, id string) (*types.Chunk, error)
	// ListChunksByKnowledgeID lists chunks for a knowledge
	ListChunksByKnowledgeID(ctx context.Context, knowledgeID string) ([]*types.Chunk, error)
	// CreateChunk creates a new chunk
	CreateChunk(ctx context.Context, chunk *types.Chunk) error
	// UpdateChunk updates a chunk
	UpdateChunk(ctx context.Context, chunk *types.Chunk) error
	// DeleteChunk deletes a chunk
	DeleteChunk(ctx context.Context, id string) error
	// DeleteChunksByKnowledgeID deletes all chunks for a knowledge
	DeleteChunksByKnowledgeID(ctx context.Context, knowledgeID string) error

	// ==========================================
	// Image info operations
	// ==========================================

	// GetImageInfoByChunkID retrieves image info for a chunk
	GetImageInfoByChunkID(ctx context.Context, chunkID string) ([]*types.ImageInfo, error)
	// UpdateImageInfo updates image info for a chunk
	UpdateImageInfo(ctx context.Context, chunkID string, imageInfo string) error
}

// ==========================================
// 数据库工厂接口
// ==========================================

// DatabaseFactory creates database instances
type DatabaseFactory interface {
	// CreateVectorDatabase creates a vector database instance
	CreateVectorDatabase(ctx context.Context) (VectorDatabase, error)
	// CreateRelationalDatabase creates a relational database instance
	CreateRelationalDatabase(ctx context.Context) (RelationalDatabase, error)
}
