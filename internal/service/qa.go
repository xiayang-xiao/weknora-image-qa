package service

import (
	"context"
	"fmt"

	"github.com/xiayang-xiao/weknora-image-qa/internal/config"
	"github.com/xiayang-xiao/weknora-image-qa/internal/types"
	"github.com/xiayang-xiao/weknora-image-qa/pkg/interfaces"
)

// QAService handles question answering with image output
type QAService struct {
	cfg           *config.Config
	fusionService *FusionService
	vectorDB      interfaces.VectorDatabase
	relationalDB  interfaces.RelationalDatabase
	llmProvider   interfaces.LLMProvider
}

// NewQAService creates a new QAService
func NewQAService(
	cfg *config.Config,
	fusionService *FusionService,
	vectorDB interfaces.VectorDatabase,
	relationalDB interfaces.RelationalDatabase,
	llmProvider interfaces.LLMProvider,
) *QAService {
	return &QAService{
		cfg:           cfg,
		fusionService: fusionService,
		vectorDB:      vectorDB,
		relationalDB:  relationalDB,
		llmProvider:   llmProvider,
	}
}

// AnswerQuestion answers a question with potential image output
func (s *QAService) AnswerQuestion(
	ctx context.Context,
	req *types.QARequest,
) (*types.QAResponse, error) {
	// Step 1: Search the knowledge base
	searchReq := &interfaces.VectorSearchRequest{
		Query:            req.Query,
		TopK:             req.MaxResults,
		Threshold:        0.6,
		KnowledgeBaseIDs: req.KnowledgeBaseIDs,
	}

	if searchReq.TopK == 0 {
		searchReq.TopK = 5
	}

	searchResp, err := s.vectorDB.Search(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	if len(searchResp.Results) == 0 {
		return &types.QAResponse{
			Answer: "I couldn't find relevant information in the knowledge base.",
		}, nil
	}

	// Step 2: Enrich search results with image information
	enrichedContents, err := s.fusionService.EnrichAllSearchResults(ctx, searchResp.Results)
	if err != nil {
		return nil, fmt.Errorf("failed to enrich results: %w", err)
	}

	// Step 3: Build context for LLM
	contextStr := s.fusionService.BuildContext(ctx, enrichedContents)

	// Step 4: Extract related images
	relatedImages, err := s.fusionService.ExtractImagesFromResults(ctx, searchResp.Results)
	if err != nil {
		// Log error but continue - images are optional
		relatedImages = nil
	}

	// Step 5: Generate answer using LLM (if provider is available)
	var answer string
	if s.llmProvider != nil {
		answer, err = s.generateAnswerWithLLM(ctx, req.Query, contextStr)
		if err != nil {
			// Fallback to simple answer
			answer = s.generateFallbackAnswer(req.Query, searchResp.Results)
		}
	} else {
		answer = s.generateFallbackAnswer(req.Query, searchResp.Results)
	}

	return &types.QAResponse{
		Answer:         answer,
		SearchResults:  searchResp.Results,
		RelatedImages:  relatedImages,
	}, nil
}

// generateAnswerWithLLM generates an answer using the LLM provider
func (s *QAService) generateAnswerWithLLM(
	ctx context.Context,
	query string,
	contextStr string,
) (string, error) {
	if s.llmProvider == nil {
		return "", fmt.Errorf("LLM provider not configured")
	}

	systemPrompt := s.cfg.LLM.LLM.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = "You are a helpful AI assistant that answers questions based on the provided context."
	}

	messages := []interfaces.LLMMessage{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("Context:\n%s\n\nQuestion: %s\n\nPlease answer the question based on the context provided.", contextStr, query),
		},
	}

	llmReq := &interfaces.LLMRequest{
		Messages:    messages,
		Model:       s.cfg.LLM.LLM.Model,
		MaxTokens:   s.cfg.LLM.LLM.MaxTokens,
		Temperature: s.cfg.LLM.LLM.Temperature,
		TopP:        s.cfg.LLM.LLM.TopP,
	}

	if llmReq.MaxTokens == 0 {
		llmReq.MaxTokens = 2048
	}
	if llmReq.Temperature == 0 {
		llmReq.Temperature = 0.7
	}

	resp, err := s.llmProvider.Chat(ctx, llmReq)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// generateFallbackAnswer generates a simple answer when LLM is not available
func (s *QAService) generateFallbackAnswer(
	query string,
	results []*types.SearchResult,
) string {
	if len(results) == 0 {
		return "No relevant information found."
	}

	var answer string
	answer += fmt.Sprintf("Found %d relevant results for your query.\n\n", len(results))
	
	for i, result := range results {
		if i >= 3 {
			break
		}
		answer += fmt.Sprintf("[%d] %s\n", i+1, result.KnowledgeTitle)
		if result.Content != "" {
			contentPreview := result.Content
			if len(contentPreview) > 200 {
				contentPreview = contentPreview[:200] + "..."
			}
			answer += fmt.Sprintf("    %s\n", contentPreview)
		}
		answer += "\n"
	}

	return answer
}
