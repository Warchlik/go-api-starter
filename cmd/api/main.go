package main

import (
	"context"
	"log"
	"net/http"
	"os"

	example "go-api-starter/internal/modules/example"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	ctx := context.Background()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Get("/test", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Working"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Mount("/examples", example.NewModule(db))
	})

	log.Println("Server running on port 5050")

	if err := http.ListenAndServe(":5050", r); err != nil {
		log.Fatal(err)
	}
}
