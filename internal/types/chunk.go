package types

import (
	"time"
)

// ChunkType 定义了不同类型的 Chunk
type ChunkType = string

const (
	// ChunkTypeText 表示普通的文本 Chunk
	ChunkTypeText ChunkType = "text"
	// ChunkTypeImageOCR 表示图片 OCR 文本的 Chunk
	ChunkTypeImageOCR ChunkType = "image_ocr"
	// ChunkTypeImageCaption 表示图片描述的 Chunk
	ChunkTypeImageCaption ChunkType = "image_caption"
)

// ImageInfo 表示与 Chunk 关联的图片信息
type ImageInfo struct {
	// 图片URL（存储协议：local://, minio://, cos://, tos://）
	URL string `json:"url" yaml:"url"`
	// 原始图片URL
	OriginalURL string `json:"original_url" yaml:"original_url"`
	// 图片在文本中的开始位置
	StartPos int `json:"start_pos" yaml:"start_pos"`
	// 图片在文本中的结束位置
	EndPos int `json:"end_pos" yaml:"end_pos"`
	// 图片描述（通过VLM生成）
	Caption string `json:"caption" yaml:"caption"`
	// 图片OCR文本（通过OCR或VLM生成）
	OCRText string `json:"ocr_text" yaml:"ocr_text"`
}

// Chunk represents a document chunk
// Chunks are meaningful text segments extracted from original documents
// and are the basic units of knowledge base retrieval
type Chunk struct {
	// Unique identifier of the chunk, using UUID format
	ID string `json:"id" yaml:"id"`
	// Tenant ID, used for multi-tenant isolation
	TenantID uint64 `json:"tenant_id" yaml:"tenant_id"`
	// ID of the parent knowledge
	KnowledgeID string `json:"knowledge_id" yaml:"knowledge_id"`
	// ID of the knowledge base
	KnowledgeBaseID string `json:"knowledge_base_id" yaml:"knowledge_base_id"`
	// Actual text content of the chunk
	Content string `json:"content" yaml:"content"`
	// Index position of the chunk in the original document
	ChunkIndex int `json:"chunk_index" yaml:"chunk_index"`
	// Starting character position in the original text
	StartAt int `json:"start_at" yaml:"start_at"`
	// Ending character position in the original text
	EndAt int `json:"end_at" yaml:"end_at"`
	// Chunk 类型，用于区分不同类型的 Chunk
	ChunkType ChunkType `json:"chunk_type" yaml:"chunk_type"`
	// 图片信息，存储为 JSON（与 Content 关联的图片）
	ImageInfo string `json:"image_info" yaml:"image_info"`
	// Chunk creation time
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
	// Chunk last update time
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

// Knowledge represents a knowledge file/document
type Knowledge struct {
	// Unique identifier
	ID string `json:"id" yaml:"id"`
	// Tenant ID
	TenantID uint64 `json:"tenant_id" yaml:"tenant_id"`
	// Knowledge base ID
	KnowledgeBaseID string `json:"knowledge_base_id" yaml:"knowledge_base_id"`
	// File name
	Filename string `json:"filename" yaml:"filename"`
	// File type
	FileType string `json:"file_type" yaml:"file_type"`
	// File size
	FileSize int64 `json:"file_size" yaml:"file_size"`
	// File path (storage URL)
	FilePath string `json:"file_path" yaml:"file_path"`
	// Title
	Title string `json:"title" yaml:"title"`
	// Creation time
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
	// Last update time
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}
