// internal/http/router.go
package http

import "net/http"

type Router struct{
	mux *http.ServeMux
	handler *Handler
}

func NewRouter(handler *Handler) *Router{
	return &Router{
		mux: http.NewServeMux(),
		handler: handler,
	}
}


func (r *Router) RegisterRoutes() http.Handler{
	r.mux.HandleFunc("GET /{code}",r.handler.Redirect)
	r.mux.HandleFunc("POST /api/urls",r.handler.CreateURL)
	r.mux.HandleFunc("GET /api/urls",r.handler.ListURLs)
	r.mux.HandleFunc("DELETE /api/urls/{code}",r.handler.DeleteURL)
	r.mux.HandleFunc("GET /api/urls/{code}/stats",r.handler.GetStats) 

	handler := Chain(
		RequestLogger,
		PanicRecovery,
		RequestID,
	)(r.mux)
	return handler
}