package main

import (
	"log"
	"net/http"

	"shapenote-backend/internal/handler"
	"shapenote-backend/internal/repository"
	"shapenote-backend/internal/router"
	"shapenote-backend/internal/service"
)

func main() {
	// This is the ONE place that decides "we're using in-memory storage."
	// In Phase 3, this single line changes to something like
	// repository.NewTursoRepository(...) — nothing else in the app changes.
	repo := repository.NewMemoryRepository()

	svc := service.NewPageService(repo)
	h := handler.NewPageHandler(svc)
	r := router.New(h)

	log.Println("ShapeNote backend running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
