// internal/http/handler.go
package http

import (
	"context"
	"encoding/json"
	"net/http"
	"url-shortener/internal/url"
)

type Handler struct{
	service *url.Service
}

func NewHandler(service *url.Service) *Handler{
	return &Handler{
		service: service,
	}
}

type CreateURLRequest struct {
    URL string `json:"url"`
}

type CreateURLResponse struct {
    Code        string `json:"code"`
    ShortURL    string `json:"short_url"`
    OriginalURL string `json:"original_url"`
    CreatedAt   string `json:"created_at"`
}

type URLResponse struct {
    Code        string `json:"code"`
    OriginalURL string `json:"original_url"`
    CreatedAt   string `json:"created_at"`
    VisitCount  int    `json:"visit_count"`
}

type ListURLsResponse struct {
    URLs []URLResponse `json:"urls"`
}

type StatsResponse struct {
    Code       string `json:"code"`
    VisitCount int    `json:"visit_count"`
}

type ErrorResponse struct {
    Error string `json:"error"`
}

func (h *Handler) CreateURL (w http.ResponseWriter, r *http.Request){
	var req CreateURLRequest
	if err:= json.NewDecoder(r.Body).Decode(&req); err != nil{
		respondError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.URL == ""{
		respondError(w, http.StatusBadRequest, "url is required")
		return
	}
	ctx:= r.Context()
	createdURL, err := h.service.Create(ctx, req.URL)
	if err!= nil{
		respondServiceError(w, err)
		return 
	}

	response:= CreateURLResponse{
		Code: createdURL.PublicShortCode,
		ShortURL: "http://localhost:8080/" + createdURL.PublicShortCode,
		OriginalURL: createdURL.OriginalURL,
		CreatedAt: createdURL.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	respondJSON(w, http.StatusCreated, response)

}

func (h *Handler) Redirect (w http.ResponseWriter, r *http.Request){
	code:= r.PathValue("code")
	if code == ""{
		http.NotFound(w, r)
		return
	}

	ctx:= r.Context()
	storedURL, err := h.service.Resolve(ctx, code)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	go func ()  {
		bgCtx := context.Background()
		_ = h.service.TrackVisit(bgCtx, code)
	}()

	http.Redirect(w, r, storedURL.OriginalURL, http.StatusFound)
}

func (h *Handler) ListURLs (w http.ResponseWriter, r *http.Request){
	ctx:= r.Context()
	urls, err:= h.service.List(ctx)

	if err != nil{
		respondServiceError(w, err)
		return
	}

	urlResponses := make([]URLResponse, len(urls))

	for i , u := range urls {
		urlResponses[i] = URLResponse{
			Code: u.PublicShortCode,
			OriginalURL: u.OriginalURL,
			CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z"),
			VisitCount: u.VisitCount,
		}
	}

	response := ListURLsResponse{
		URLs: urlResponses,
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *Handler) DeleteURL (w http.ResponseWriter, r *http.Request){
	code := r.PathValue("code")
	if code == ""{
		respondError(w, http.StatusBadRequest, "code is required")
		return
	}
	ctx:= r.Context()
	err:=h.service.Delete(ctx, code)
	if err != nil {
		respondServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetStats (w http.ResponseWriter, r *http.Request){
	code := r.PathValue("code")
	if code == ""{
		respondError(w, http.StatusBadRequest, "code is required")
		return
	}
	ctx:= r.Context()

	storedURL, err := h.service.Resolve(ctx, code)
	if err != nil{
		respondServiceError(w, err)
		return 
	}
	response := StatsResponse{
		Code: storedURL.PublicShortCode,
		VisitCount: storedURL.VisitCount,
	}

	respondJSON(w, http.StatusOK, response)
}

