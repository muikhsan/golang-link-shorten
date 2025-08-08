package main

import (
	"context"
	"testing"
	"time"

	"golang-link-shorten/internal/repository"
	"golang-link-shorten/internal/service"
	"golang-link-shorten/internal/types"
)

// Mock repository for testing
type MockRepository struct {
	urls      map[string]*types.URL
	shortCode string
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		urls:      make(map[string]*types.URL),
		shortCode: "test123",
	}
}

func (m *MockRepository) CreateURL(ctx context.Context, url *types.URL) error {
	m.urls[url.ShortCode] = url
	return nil
}

func (m *MockRepository) GetURLByShortCode(ctx context.Context, shortCode string) (*types.URL, error) {
	if url, exists := m.urls[shortCode]; exists {
		return url, nil
	}
	return nil, nil
}

func (m *MockRepository) GetURLByID(ctx context.Context, id string) (*types.URL, error) {
	for _, url := range m.urls {
		if url.ID == id {
			return url, nil
		}
	}
	return nil, nil
}

func (m *MockRepository) UpdateURL(ctx context.Context, shortCode string, originalURL string) (*types.URL, error) {
	if url, exists := m.urls[shortCode]; exists {
		url.OriginalURL = originalURL
		url.UpdatedAt = time.Now()
		return url, nil
	}
	return nil, nil
}

func (m *MockRepository) DeleteURL(ctx context.Context, shortCode string) error {
	delete(m.urls, shortCode)
	return nil
}

func (m *MockRepository) IncrementAccessCount(ctx context.Context, shortCode string) error {
	if url, exists := m.urls[shortCode]; exists {
		url.AccessCount++
	}
	return nil
}

func (m *MockRepository) ShortCodeExists(ctx context.Context, shortCode string) (bool, error) {
	_, exists := m.urls[shortCode]
	return exists, nil
}

func (m *MockRepository) Close() error {
	return nil
}

func TestUrlService(t *testing.T) {
	// Create mock repository and service
	repo := NewMockRepository()
	svc := service.NewUrlService(repo)

	ctx := context.Background()

	// Test creating a short URL
	t.Run("CreateShortURL", func(t *testing.T) {
		result, err := svc.CreateShortURL(ctx, "https://www.example.com/test")
		if err != nil {
			t.Fatalf("Failed to create short URL: %v", err)
		}

		if result.URL != "https://www.example.com/test" {
			t.Errorf("Expected URL to be 'https://www.example.com/test', got '%s'", result.URL)
		}

		if result.ShortCode == "" {
			t.Error("Expected short code to be generated")
		}
	})

	// Test invalid URL
	t.Run("CreateShortURL_InvalidURL", func(t *testing.T) {
		_, err := svc.CreateShortURL(ctx, "invalid-url")
		if err == nil {
			t.Error("Expected error for invalid URL")
		}
	})
}

// Interface compliance check
var _ repository.Repository = (*MockRepository)(nil)
