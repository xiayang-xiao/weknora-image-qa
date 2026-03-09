package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/xiayang-xiao/weknora-image-qa/internal/config"
	"github.com/xiayang-xiao/weknora-image-qa/internal/service"
	"github.com/xiayang-xiao/weknora-image-qa/internal/types"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Parse command line flags
	configPath := flag.String("config", "configs/config.yaml", "Path to configuration file")
	query := flag.String("query", "", "Question to ask (interactive mode if not provided)")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Println("========================================")
	fmt.Println("  WeKnora Image QA Module")
	fmt.Println("========================================")
	fmt.Printf("Config loaded from: %s\n", *configPath)
	fmt.Println()

	// Initialize services
	fusionService := service.NewFusionService()
	
	// Note: In a real implementation, you would initialize the
	// database and LLM providers here using the configuration.
	// This is a placeholder showing how the services would be wired together.
	
	fmt.Println("Services initialized.")
	fmt.Println()
	
	// If query is provided, run in single-query mode
	if *query != "" {
		runSingleQuery(ctx, fusionService, *query)
		return
	}
	
	// Otherwise, run in interactive mode
	runInteractiveMode(ctx, fusionService)
	
	// Wait for shutdown signal
	setupSignalHandler(cancel)
}

func runSingleQuery(ctx context.Context, fusionService *service.FusionService, query string) {
	fmt.Printf("Query: %s\n\n", query)
	
	// Create sample search results for demonstration
	// In a real implementation, these would come from the vector database
	sampleResults := createSampleSearchResults()
	
	// Demonstrate information fusion
	fmt.Println("=== Demonstrating Information Fusion ===")
	enrichedContents, err := fusionService.EnrichAllSearchResults(ctx, sampleResults)
	if err != nil {
		log.Printf("Failed to enrich results: %v", err)
		return
	}
	
	for i, content := range enrichedContents {
		fmt.Printf("\n--- Enriched Result #%d ---\n", i+1)
		fmt.Println(content)
	}
	
	// Extract related images
	fmt.Println("\n=== Extracting Related Images ===")
	relatedImages, err := fusionService.ExtractImagesFromResults(ctx, sampleResults)
	if err != nil {
		log.Printf("Failed to extract images: %v", err)
		return
	}
	
	fmt.Printf("Found %d related images:\n", len(relatedImages))
	for i, img := range relatedImages {
		fmt.Printf("\nImage #%d:\n", i+1)
		fmt.Printf("  URL: %s\n", img.URL)
		if img.Caption != "" {
			fmt.Printf("  Caption: %s\n", img.Caption)
		}
		if img.OCRText != "" {
			fmt.Printf("  OCR Text: %s\n", img.OCRText)
		}
	}
	
	fmt.Println("\n=== Demonstration Complete ===")
	fmt.Println("\nNote: This is a demonstration showing the core logic.")
	fmt.Println("In a real deployment, you would implement the database and LLM interfaces.")
}

func runInteractiveMode(ctx context.Context, fusionService *service.FusionService) {
	fmt.Println("=== Interactive Mode ===")
	fmt.Println("Type 'exit' or 'quit' to exit.")
	fmt.Println()
	
	// Create sample search results for demonstration
	sampleResults := createSampleSearchResults()
	
	for {
		fmt.Print("Ask a question (or 'exit'): ")
		var query string
		_, err := fmt.Scanln(&query)
		if err != nil {
			break
		}
		
		if query == "exit" || query == "quit" {
			break
		}
		
		if query == "" {
			continue
		}
		
		// Process the query
		fmt.Printf("\nProcessing query: %s\n", query)
		
		// Demonstrate information fusion
		enrichedContents, err := fusionService.EnrichAllSearchResults(ctx, sampleResults)
		if err != nil {
			log.Printf("Failed to enrich results: %v", err)
			continue
		}
		
		// Build context
		contextStr := fusionService.BuildContext(ctx, enrichedContents)
		fmt.Println("\n=== Built Context for LLM ===")
		fmt.Println(contextStr)
		
		// Extract images
		relatedImages, _ := fusionService.ExtractImagesFromResults(ctx, sampleResults)
		fmt.Printf("\n=== Found %d Related Images ===\n", len(relatedImages))
		for _, img := range relatedImages {
			fmt.Printf("  - %s\n", img.URL)
		}
		
		fmt.Println()
	}
}

func createSampleSearchResults() []*types.SearchResult {
	// Create sample image info
	imageInfo := []types.ImageInfo{
		{
			URL:     "local://images/architecture-diagram.png",
			Caption: "System architecture diagram showing components and data flow",
			OCRText: "Frontend API Backend Database User Request Response",
		},
		{
			URL:     "local://images/workflow-chart.png",
			Caption: "Workflow chart illustrating the process flow",
			OCRText: "Step 1 Step 2 Step 3 Start End",
		},
	}
	
	imageInfoJSON, _ := json.Marshal(imageInfo)
	
	return []*types.SearchResult{
		{
			ID:              "chunk-001",
			Content:         "This document describes the system architecture. ![Architecture](local://images/architecture-diagram.png) The system consists of three main components: frontend, API backend, and database.",
			KnowledgeTitle:  "System Architecture Guide",
			KnowledgeID:     "doc-001",
			ChunkIndex:      1,
			ImageInfo:       string(imageInfoJSON),
		},
		{
			ID:              "chunk-002",
			Content:         "The workflow process is illustrated below. ![Workflow](local://images/workflow-chart.png) Follow the steps in order to complete the process successfully.",
			KnowledgeTitle:  "Workflow Documentation",
			KnowledgeID:     "doc-001",
			ChunkIndex:      2,
			ImageInfo:       string(imageInfoJSON),
		},
	}
}

func setupSignalHandler(cancel context.CancelFunc) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	<-sigChan
	fmt.Println("\nShutting down...")
	cancel()
}
