// internal/http/response.go
package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"url-shortener/internal/url"
)


func respondJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    
    if err := json.NewEncoder(w).Encode(data); err != nil {
        log.Printf("%s", err.Error())
        return
    }
}

func respondError(w http.ResponseWriter, status int, message string) {
    respondJSON(w, status, ErrorResponse{
        Error: message,
    })
}

func respondServiceError(w http.ResponseWriter, err error) {
    // Check for known errors
    switch {
    case errors.Is(err, url.ErrURLNotFound):
        respondError(w, http.StatusNotFound, "URL not found")
        
    case errors.Is(err, url.ErrInvalidURL):
        respondError(w, http.StatusBadRequest, "Invalid URL format")
        
    case errors.Is(err, url.ErrEmptyCode):
        respondError(w, http.StatusBadRequest, "Code cannot be empty")
        
    default:
        // Unknown error - don't expose internals
        respondError(w, http.StatusInternalServerError, "Internal server error")
    }
}