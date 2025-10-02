package main

import (
    "sprint1/pkg/logger"
    "net/http"
    mytHTTP "sprint1/internal/http"
    "sprint1/internal/service"
    "sprint1/internal/storage/mem"
)

func main() {
    repo := mem.NewListRepository()
    listService := service.NewListService(repo) 
    router := mytHTTP.NewRouter(listService) 
    server := &http.Server{
        Addr:    ":8080",          
        Handler: router,   
    }
    logger.Info("Server starting on :8080")
    err := server.ListenAndServe()
    if err != nil {
        logger.Errorf("Server failed to start: %v", err)
    }
}