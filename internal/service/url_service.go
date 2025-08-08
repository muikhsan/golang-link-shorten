package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang-link-shorten/internal/repository"
	"golang-link-shorten/internal/types"

	"github.com/google/uuid"
)

type UrlService struct {
	repo repository.Repository
}

func NewUrlService(repo repository.Repository) *UrlService {
	return &UrlService{
		repo: repo,
	}
}

func (s *UrlService) CreateShortURL(ctx context.Context, originalURL string) (*types.URLResponse, error) {
	// Validate URL
	if !isValidURL(originalURL) {
		return nil, fmt.Errorf("invalid URL format")
	}

	// Generate unique short code
	shortCode, err := s.generateUniqueShortCode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to generate short code: %w", err)
	}

	// Create URL record
	now := time.Now()
	urlRecord := &types.URL{
		ID:          uuid.New().String(),
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		AccessCount: 0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Save to repository
	err = s.repo.CreateURL(ctx, urlRecord)
	if err != nil {
		return nil, fmt.Errorf("failed to save URL: %w", err)
	}

	return &types.URLResponse{
		ID:        urlRecord.ID,
		URL:       urlRecord.OriginalURL,
		ShortCode: urlRecord.ShortCode,
		CreatedAt: urlRecord.CreatedAt,
		UpdatedAt: urlRecord.UpdatedAt,
	}, nil
}

func (s *UrlService) GetOriginalURL(ctx context.Context, shortCode string) (*types.URLResponse, error) {
	urlRecord, err := s.repo.GetURLByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	if urlRecord == nil {
		return nil, fmt.Errorf("URL not found")
	}

	return &types.URLResponse{
		ID:        urlRecord.ID,
		URL:       urlRecord.OriginalURL,
		ShortCode: urlRecord.ShortCode,
		CreatedAt: urlRecord.CreatedAt,
		UpdatedAt: urlRecord.UpdatedAt,
	}, nil
}

func (s *UrlService) UpdateURL(ctx context.Context, shortCode, newURL string) (*types.URLResponse, error) {
	// Validate URL
	if !isValidURL(newURL) {
		return nil, fmt.Errorf("invalid URL format")
	}

	// Update URL
	updatedURL, err := s.repo.UpdateURL(ctx, shortCode, newURL)
	if err != nil {
		return nil, fmt.Errorf("failed to update URL: %w", err)
	}

	if updatedURL == nil {
		return nil, fmt.Errorf("URL not found")
	}

	return &types.URLResponse{
		ID:        updatedURL.ID,
		URL:       updatedURL.OriginalURL,
		ShortCode: updatedURL.ShortCode,
		CreatedAt: updatedURL.CreatedAt,
		UpdatedAt: updatedURL.UpdatedAt,
	}, nil
}

func (s *UrlService) DeleteURL(ctx context.Context, shortCode string) error {
	err := s.repo.DeleteURL(ctx, shortCode)
	if err != nil {
		return fmt.Errorf("failed to delete URL: %w", err)
	}
	return nil
}

func (s *UrlService) GetURLStats(ctx context.Context, shortCode string) (*types.URLResponse, error) {
	urlRecord, err := s.repo.GetURLByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	if urlRecord == nil {
		return nil, fmt.Errorf("URL not found")
	}

	return &types.URLResponse{
		ID:          urlRecord.ID,
		URL:         urlRecord.OriginalURL,
		ShortCode:   urlRecord.ShortCode,
		CreatedAt:   urlRecord.CreatedAt,
		UpdatedAt:   urlRecord.UpdatedAt,
		AccessCount: &urlRecord.AccessCount,
	}, nil
}

func (s *UrlService) AccessURL(ctx context.Context, shortCode string) (*types.URLResponse, error) {
	// Get URL
	urlRecord, err := s.repo.GetURLByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	if urlRecord == nil {
		return nil, fmt.Errorf("URL not found")
	}

	// Increment access count
	err = s.repo.IncrementAccessCount(ctx, shortCode)
	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to increment access count: %v\n", err)
	}

	return &types.URLResponse{
		ID:        urlRecord.ID,
		URL:       urlRecord.OriginalURL,
		ShortCode: urlRecord.ShortCode,
		CreatedAt: urlRecord.CreatedAt,
		UpdatedAt: urlRecord.UpdatedAt,
	}, nil
}

func (s *UrlService) generateUniqueShortCode(ctx context.Context) (string, error) {
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		shortCode := generateRandomString(6)
		exists, err := s.repo.ShortCodeExists(ctx, shortCode)
		if err != nil {
			return "", err
		}
		if !exists {
			return shortCode, nil
		}
	}
	return "", fmt.Errorf("failed to generate unique short code after %d attempts", maxAttempts)
}

func generateRandomString(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)

	// Use URL-safe base64 encoding and remove padding
	encoded := base64.URLEncoding.EncodeToString(bytes)
	// Remove padding and take only the required length
	encoded = strings.TrimRight(encoded, "=")

	if len(encoded) >= length {
		return encoded[:length]
	}

	// If encoded string is shorter, generate a longer one
	return generateRandomString(length + 2)[:length]
}

func isValidURL(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
