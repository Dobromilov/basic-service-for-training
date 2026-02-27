package main

import (
	"basic-service-for-training/internal/handler"
	"basic-service-for-training/internal/repository"
	"log"
	"net/http"
)

func main() {
	repo := repository.NewMemoryRepo()

	h := handler.NewHandler(repo)
	router := h.InitRoutes()

	println("Server running on :8169")

	log.Fatal(http.ListenAndServe(":8169", router))
}
