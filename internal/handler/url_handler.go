package handler

import (
	"net/http"

	"golang-link-shorten/internal/service"
	"golang-link-shorten/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type UrlHandler struct {
	urlService *service.UrlService
}

func NewUrlHandler(urlService *service.UrlService) *UrlHandler {
	return &UrlHandler{
		urlService: urlService,
	}
}

func (h *UrlHandler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req types.CreateURLRequest
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	result, err := h.urlService.CreateShortURL(r.Context(), req.URL)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	httpx.OkJsonCtx(r.Context(), w, result)
}

func (h *UrlHandler) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/shorten/"):]
	if shortCode == "" {
		httpx.ErrorCtx(r.Context(), w, &types.ErrorResponse{
			ErrorMsg: "short code is required",
		})
		return
	}

	result, err := h.urlService.GetOriginalURL(r.Context(), shortCode)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	httpx.OkJsonCtx(r.Context(), w, result)
}

func (h *UrlHandler) UpdateURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/shorten/"):]
	if shortCode == "" {
		httpx.ErrorCtx(r.Context(), w, &types.ErrorResponse{
			ErrorMsg: "short code is required",
		})
		return
	}

	var req types.UpdateURLRequest
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	result, err := h.urlService.UpdateURL(r.Context(), shortCode, req.URL)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	httpx.OkJsonCtx(r.Context(), w, result)
}

func (h *UrlHandler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/shorten/"):]
	if shortCode == "" {
		httpx.ErrorCtx(r.Context(), w, &types.ErrorResponse{
			ErrorMsg: "short code is required",
		})
		return
	}

	err := h.urlService.DeleteURL(r.Context(), shortCode)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UrlHandler) GetURLStats(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/shorten/"):]
	// Remove "/stats" suffix
	if len(shortCode) > 6 && shortCode[len(shortCode)-6:] == "/stats" {
		shortCode = shortCode[:len(shortCode)-6]
	}

	if shortCode == "" {
		httpx.ErrorCtx(r.Context(), w, &types.ErrorResponse{
			ErrorMsg: "short code is required",
		})
		return
	}

	result, err := h.urlService.GetURLStats(r.Context(), shortCode)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}

	httpx.OkJsonCtx(r.Context(), w, result)
}
