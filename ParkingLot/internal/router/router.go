package router

import (
	"log"
	"net/http"
	"plot/internal/repository"
	v1 "plot/internal/router/v1"
	"plot/internal/service"
	"time"
)

func loggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%5s | %s | %d ns", r.Method, r.URL, time.Since(startTime).Nanoseconds())
	})
}
func NewRouter(services service.Services, repository repository.Repository) http.Handler {
	root := http.NewServeMux()
	handler := v1.NewHandler(services, repository)
	handler.Register(root)

	return loggerMiddleware(root)
}
