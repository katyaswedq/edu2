package http

import (
	"net/http"

	"EDU2/internal/http/handlers"
	"EDU2/internal/http/middleware"
	"EDU2/internal/service"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(listService service.ListService, taskService service.TaskService) http.Handler {
	listHandler := handlers.NewListHandler(listService)
	taskHandler := handlers.NewTaskHandler(taskService)
	
	r := chi.NewRouter()
	
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	
	r.Get("/health", listHandler.HealthCheck)
	
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/lists", func(r chi.Router) {
			r.Post("/", listHandler.CreateList)
			r.Get("/", listHandler.GetAllLists)
			r.Get("/search", listHandler.SearchLists)
			r.Get("/{id}", listHandler.GetListByID)
			r.Patch("/{id}", listHandler.UpdateList)
			r.Delete("/{id}", listHandler.DeleteList)
			
			r.Route("/{listID}/tasks", func(r chi.Router) {
				r.Post("/", taskHandler.CreateTask)
				r.Get("/", taskHandler.GetTasksByListID)
			})
		})
		
		r.Route("/tasks", func(r chi.Router) {
			r.Get("/{taskID}", taskHandler.GetTaskByID)
			r.Patch("/{taskID}", taskHandler.UpdateTask)
			r.Delete("/{taskID}", taskHandler.DeleteTask)
		})
	})
	
	return r
}