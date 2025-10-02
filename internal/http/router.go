package http

import (
	"net/http"
	"sprint1/internal/http/handlers"
	"sprint1/internal/http/middleware"
	"sprint1/internal/service"
    "github.com/go-chi/chi/v5"
)

func NewRouter(listService service.ListService) http.Handler {
	handler := handlers.NewListHandler(listService)
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Get("/health", handler.HealthCheck)
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/lists", func(r chi.Router) {
			r.Post("/", handler.CreateList)
			r.Get("/", handler.GetAllLists)
			r.Get("/{id}", handler.GetListByID)
			r.Patch("/{id}", handler.UpdateList) 
			r.Delete("/{id}", handler.DeleteList)
		})
	})
	
	return r
}