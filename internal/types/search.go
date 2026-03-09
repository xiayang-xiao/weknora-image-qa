package types

// SearchResult represents the search result
type SearchResult struct {
	// ID
	ID string `json:"id" yaml:"id"`
	// Content
	Content string `json:"content" yaml:"content"`
	// Knowledge ID
	KnowledgeID string `json:"knowledge_id" yaml:"knowledge_id"`
	// Chunk index
	ChunkIndex int `json:"chunk_index" yaml:"chunk_index"`
	// Knowledge title
	KnowledgeTitle string `json:"knowledge_title" yaml:"knowledge_title"`
	// Start at
	StartAt int `json:"start_at" yaml:"start_at"`
	// End at
	EndAt int `json:"end_at" yaml:"end_at"`
	// Score
	Score float64 `json:"score" yaml:"score"`
	// 图片信息 (JSON 格式)
	ImageInfo string `json:"image_info" yaml:"image_info"`
	// Knowledge file name
	KnowledgeFilename string `json:"knowledge_filename" yaml:"knowledge_filename"`
	// KnowledgeBaseID is the ID of the knowledge base this result belongs to
	KnowledgeBaseID string `json:"knowledge_base_id,omitempty" yaml:"knowledge_base_id,omitempty"`
}

// SearchParams represents the search parameters
type SearchParams struct {
	QueryText            string   `json:"query_text" yaml:"query_text"`
	VectorThreshold      float64  `json:"vector_threshold" yaml:"vector_threshold"`
	KeywordThreshold     float64  `json:"keyword_threshold" yaml:"keyword_threshold"`
	MatchCount           int      `json:"match_count" yaml:"match_count"`
	DisableKeywordsMatch bool     `json:"disable_keywords_match" yaml:"disable_keywords_match"`
	DisableVectorMatch   bool     `json:"disable_vector_match" yaml:"disable_vector_match"`
	KnowledgeIDs         []string `json:"knowledge_ids" yaml:"knowledge_ids"`
}

// QARequest represents a question answering request
type QARequest struct {
	// User's question
	Query string `json:"query" yaml:"query"`
	// Knowledge base IDs to search (optional, search all if empty)
	KnowledgeBaseIDs []string `json:"knowledge_base_ids,omitempty" yaml:"knowledge_base_ids,omitempty"`
	// Maximum search results
	MaxResults int `json:"max_results,omitempty" yaml:"max_results,omitempty"`
}

// QAResponse represents a question answering response
type QAResponse struct {
	// The generated answer
	Answer string `json:"answer" yaml:"answer"`
	// Related search results used to generate the answer
	SearchResults []*SearchResult `json:"search_results,omitempty" yaml:"search_results,omitempty"`
	// Related images (extracted from search results)
	RelatedImages []*ImageInfo `json:"related_images,omitempty" yaml:"related_images,omitempty"`
}
