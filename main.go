package main

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"log"
	"github.com/go-chi/chi/v5/middleware"
	"fmt"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/team/add", createTeamHandler)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}

func createTeamHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "It works!")
}