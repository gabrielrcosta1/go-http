package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type User struct {
	Username string `json:"username"`
	ID       int64
	Role     string
	Password string
}

func main() {
	r := chi.NewMux()

	db := map[int64]User{
		1: {
			Username: "gbr",
			ID:       1,
			Role:     "admin",
			Password: "password",
		},
	}

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Route("/api", func(r chi.Router) {
		r.Get("/horario", func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			fmt.Fprintln(w, now)
		})
		r.Get("/users/{id:[0-9]+}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			fmt.Println(id)
		})
	})

	r.Get("/users/{id:[0-9]+}", handleGetUser(db))
	r.Post("/users", handlePostUser)
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Println(err)
	}
}

func handleGetUser(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		user, ok := db[id]
		if ok {
			data, err := json.Marshal(user)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			w.Write(data)
		}

	}

}

func handlePostUser(w http.ResponseWriter, r *http.Request) {}
