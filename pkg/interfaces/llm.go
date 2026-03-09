package interfaces

import (
	"context"
)

// ==========================================
// OCR 接口定义
// ==========================================

// OCRRequest represents an OCR request
type OCRRequest struct {
	// Image URL or path
	ImageURL string `json:"image_url"`
	// Image data (base64 encoded, optional)
	ImageData string `json:"image_data,omitempty"`
	// Language hint (optional)
	Language string `json:"language,omitempty"`
}

// OCRResponse represents an OCR response
type OCRResponse struct {
	// Extracted text
	Text string `json:"text"`
	// Confidence score (0-1)
	Confidence float64 `json:"confidence,omitempty"`
	// Raw response from OCR service
	RawResponse interface{} `json:"raw_response,omitempty"`
}

// OCRProvider defines the interface for OCR providers
type OCRProvider interface {
	// Name returns the provider name
	Name() string
	// ExtractText extracts text from an image
	ExtractText(ctx context.Context, req *OCRRequest) (*OCRResponse, error)
}

// ==========================================
// VLM 接口定义
// ==========================================

// VLMRequest represents a VLM (Vision Language Model) request
type VLMRequest struct {
	// Image URL or path
	ImageURL string `json:"image_url"`
	// Image data (base64 encoded, optional)
	ImageData string `json:"image_data,omitempty"`
	// Prompt for the VLM (e.g., "Describe this image in detail")
	Prompt string `json:"prompt"`
	// Max tokens to generate
	MaxTokens int `json:"max_tokens,omitempty"`
	// Temperature (0-1)
	Temperature float64 `json:"temperature,omitempty"`
}

// VLMResponse represents a VLM response
type VLMResponse struct {
	// Generated caption/description
	Text string `json:"text"`
	// Raw response from VLM service
	RawResponse interface{} `json:"raw_response,omitempty"`
}

// VLMProvider defines the interface for VLM providers
type VLMProvider interface {
	// Name returns the provider name
	Name() string
	// GenerateCaption generates a caption for an image
	GenerateCaption(ctx context.Context, req *VLMRequest) (*VLMResponse, error)
	// GenerateOCR extracts text from an image using VLM (fallback for OCR)
	GenerateOCR(ctx context.Context, req *VLMRequest) (*VLMResponse, error)
}

// ==========================================
// LLM 接口定义
// ==========================================

// LLMMessage represents a chat message
type LLMMessage struct {
	// Role: "system", "user", "assistant"
	Role string `json:"role"`
	// Content of the message
	Content string `json:"content"`
}

// LLMRequest represents an LLM chat request
type LLMRequest struct {
	// Messages (conversation history)
	Messages []LLMMessage `json:"messages"`
	// Model name
	Model string `json:"model,omitempty"`
	// Max tokens to generate
	MaxTokens int `json:"max_tokens,omitempty"`
	// Temperature (0-1)
	Temperature float64 `json:"temperature,omitempty"`
	// Top P sampling
	TopP float64 `json:"top_p,omitempty"`
}

// LLMResponse represents an LLM chat response
type LLMResponse struct {
	// Generated content
	Content string `json:"content"`
	// Model used
	Model string `json:"model,omitempty"`
	// Usage statistics
	Usage *LLMUsage `json:"usage,omitempty"`
	// Raw response from LLM service
	RawResponse interface{} `json:"raw_response,omitempty"`
}

// LLMUsage represents token usage
type LLMUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// LLMProvider defines the interface for LLM providers
type LLMProvider interface {
	// Name returns the provider name
	Name() string
	// Chat performs a chat completion
	Chat(ctx context.Context, req *LLMRequest) (*LLMResponse, error)
}
