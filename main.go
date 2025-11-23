package main

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"log"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	teamStore = NewMemoryStore()

	r.Post("/team/add", addTeamHandler)
	r.Get("/team/get", getTeamHandler)
	r.Post("/users/setIsActive", UserSetIsActiveHandler)
	r.Post("/pullRequest/create", CreatePullRequest)
	r.Post("/pullRequest/merge", MergePullRequestHandler)
	r.Post("/pullRequest/reassign", ReassignPullRequestHandler)
	r.Get("/users/getReview", GetReviewHandler)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}

