package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/xiayang-xiao/weknora-image-qa/internal/types"
)

// FusionService handles merging text content with image information
type FusionService struct{}

// NewFusionService creates a new FusionService
func NewFusionService() *FusionService {
	return &FusionService{}
}

// 正则表达式用于匹配Markdown图片链接
var markdownImageRegex = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)

// EnrichSearchResult enriches a single search result with image information
func (s *FusionService) EnrichSearchResult(
	ctx context.Context,
	result *types.SearchResult,
) (string, error) {
	// 如果没有图片信息，直接返回内容
	if result.Content == "" && result.ImageInfo == "" {
		return "", nil
	}

	// 如果只有内容，没有图片信息
	if result.ImageInfo == "" {
		return result.Content, nil
	}

	// 处理图片信息并与内容合并
	return s.enrichContentWithImageInfo(ctx, result.Content, result.ImageInfo)
}

// EnrichAllSearchResults enriches all search results with image information
func (s *FusionService) EnrichAllSearchResults(
	ctx context.Context,
	results []*types.SearchResult,
) ([]string, error) {
	enriched := make([]string, 0, len(results))
	for _, result := range results {
		content, err := s.EnrichSearchResult(ctx, result)
		if err != nil {
			continue // Skip failed ones
		}
		if content != "" {
			enriched = append(enriched, content)
		}
	}
	return enriched, nil
}

// ExtractImagesFromResults extracts all ImageInfo from search results
func (s *FusionService) ExtractImagesFromResults(
	ctx context.Context,
	results []*types.SearchResult,
) ([]*types.ImageInfo, error) {
	var allImages []*types.ImageInfo
	seenURLs := make(map[string]bool)

	for _, result := range results {
		if result.ImageInfo == "" {
			continue
		}

		var imageInfos []types.ImageInfo
		err := json.Unmarshal([]byte(result.ImageInfo), &imageInfos)
		if err != nil {
			continue
		}

		for _, img := range imageInfos {
			// Skip duplicates
			if img.URL != "" && seenURLs[img.URL] {
				continue
			}
			if img.URL != "" {
				seenURLs[img.URL] = true
			}

			imgCopy := img
			allImages = append(allImages, &imgCopy)
		}
	}

	return allImages, nil
}

// enrichContentWithImageInfo 将图片信息与文本内容合并
func (s *FusionService) enrichContentWithImageInfo(
	ctx context.Context,
	content string,
	imageInfoJSON string,
) (string, error) {
	// 解析ImageInfo
	var imageInfos []types.ImageInfo
	err := json.Unmarshal([]byte(imageInfoJSON), &imageInfos)
	if err != nil {
		return content, fmt.Errorf("failed to parse image info: %w", err)
	}

	if len(imageInfos) == 0 {
		return content, nil
	}

	// 创建图片URL到信息的映射
	imageInfoMap := make(map[string]*types.ImageInfo)
	for i := range imageInfos {
		if imageInfos[i].URL != "" {
			imageInfoMap[imageInfos[i].URL] = &imageInfos[i]
		}
		// 同时检查原始URL
		if imageInfos[i].OriginalURL != "" {
			imageInfoMap[imageInfos[i].OriginalURL] = &imageInfos[i]
		}
	}

	// 查找内容中的所有Markdown图片链接
	matches := markdownImageRegex.FindAllStringSubmatch(content, -1)

	// 用于存储已处理的图片URL
	processedURLs := make(map[string]bool)

	// 替换每个图片链接，添加描述和OCR文本
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}

		// 提取图片URL，忽略alt文本
		imgURL := match[2]

		// 标记该URL已处理
		processedURLs[imgURL] = true

		// 查找匹配的图片信息
		imgInfo, found := imageInfoMap[imgURL]

		// 如果找到匹配的图片信息，添加描述和OCR文本
		if found && imgInfo != nil {
			replacement := match[0] + "\n"
			if imgInfo.Caption != "" {
				replacement += fmt.Sprintf("Image Caption: %s\n", imgInfo.Caption)
			}
			if imgInfo.OCRText != "" {
				replacement += fmt.Sprintf("Image Text: %s\n", imgInfo.OCRText)
			}
			content = strings.Replace(content, match[0], replacement, 1)
		}
	}

	// 处理未在内容中找到但存在于ImageInfo中的图片
	var additionalImageTexts []string
	for _, imgInfo := range imageInfos {
		// 如果图片URL已经处理过，跳过
		if processedURLs[imgInfo.URL] || processedURLs[imgInfo.OriginalURL] {
			continue
		}

		var imgTexts []string
		if imgInfo.Caption != "" {
			imgTexts = append(imgTexts, fmt.Sprintf("Image %s caption: %s", imgInfo.URL, imgInfo.Caption))
		}
		if imgInfo.OCRText != "" {
			imgTexts = append(imgTexts, fmt.Sprintf("Image %s text: %s", imgInfo.URL, imgInfo.OCRText))
		}

		if len(imgTexts) > 0 {
			additionalImageTexts = append(additionalImageTexts, imgTexts...)
		}
	}

	// 如果有额外的图片信息，添加到内容末尾
	if len(additionalImageTexts) > 0 {
		if content != "" {
			content += "\n\n"
		}
		content += "Additional Image Info:\n" + strings.Join(additionalImageTexts, "\n")
	}

	return content, nil
}

// BuildContext builds a context string from enriched search results for LLM
func (s *FusionService) BuildContext(
	ctx context.Context,
	enrichedContents []string,
) string {
	if len(enrichedContents) == 0 {
		return ""
	}

	var builder strings.Builder
	for i, content := range enrichedContents {
		if i > 0 {
			builder.WriteString("\n\n")
		}
		builder.WriteString(fmt.Sprintf("[%d] %s", i+1, content))
	}
	return builder.String()
}
