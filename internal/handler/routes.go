package handler

import (
	"net/http"

	"golang-link-shorten/internal/service"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func RegisterHandlers(server *rest.Server, urlService *service.UrlService) {
	urlHandler := NewUrlHandler(urlService)

	server.AddRoutes(
		[]rest.Route{
			{
				Method: "GET",
				Path:   "/health",
				Handler: func(w http.ResponseWriter, r *http.Request) {
					httpx.OkJsonCtx(r.Context(), w, map[string]string{
						"status":  "ok",
						"service": "url-shortener",
					})
				},
			},
			{
				Method:  "POST",
				Path:    "/shorten",
				Handler: urlHandler.CreateShortURL,
			},
			{
				Method:  "GET",
				Path:    "/shorten/:shortCode",
				Handler: urlHandler.GetOriginalURL,
			},
			{
				Method:  "PUT",
				Path:    "/shorten/:shortCode",
				Handler: urlHandler.UpdateURL,
			},
			{
				Method:  "DELETE",
				Path:    "/shorten/:shortCode",
				Handler: urlHandler.DeleteURL,
			},
			{
				Method:  "GET",
				Path:    "/shorten/:shortCode/stats",
				Handler: urlHandler.GetURLStats,
			},
		},
	)
}
