package types

import (
	"time"
)

// URL represents a shortened URL record
type URL struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	OriginalURL string    `json:"url" bson:"original_url"`
	ShortCode   string    `json:"shortCode" bson:"short_code"`
	AccessCount int64     `json:"accessCount" bson:"access_count"`
	CreatedAt   time.Time `json:"createdAt" bson:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" bson:"updated_at"`
}

// CreateURLRequest represents the request to create a short URL
type CreateURLRequest struct {
	URL string `json:"url" validate:"required,url"`
}

// UpdateURLRequest represents the request to update a short URL
type UpdateURLRequest struct {
	URL string `json:"url" validate:"required,url"`
}

// URLResponse represents the response for URL operations
type URLResponse struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	ShortCode   string    `json:"shortCode"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	AccessCount *int64    `json:"accessCount,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	ErrorMsg string `json:"error"`
	Message  string `json:"message,omitempty"`
}

// Error implements the error interface
func (e *ErrorResponse) Error() string {
	if e.Message != "" {
		return e.ErrorMsg + ": " + e.Message
	}
	return e.ErrorMsg
}
