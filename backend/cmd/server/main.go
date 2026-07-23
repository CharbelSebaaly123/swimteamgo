package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/db"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/handlers"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/middleware"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/models"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	port := env("PORT", "8080")
	dbPath := env("DATABASE_PATH", "./data/swimteamgo.db")
	uploadDir := env("UPLOAD_DIR", "./uploads")
	seedDir := env("SEED_DIR", "./seed")
	corsOrigin := env("CORS_ORIGIN", "http://localhost:5173")

	// Resolve paths relative to working directory
	absUpload, _ := filepath.Abs(uploadDir)
	absSeed, _ := filepath.Abs(seedDir)

	store, err := db.Open(dbPath, absUpload, absSeed)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer store.DB.Close()

	if err := store.SeedDemoUsers(); err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Printf("seeded demo users (coach=%s, member=maroun)", models.RoleCoach)

	api := &handlers.API{Store: store}

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{corsOrigin, "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", api.Health)

	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/signup", api.Signup)
		r.Post("/login", api.Login)
		r.With(middleware.RequireAuth).Post("/change-password", api.ChangePassword)
	})

	r.Route("/api/profile", func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Get("/", api.GetProfile)
		r.Put("/", api.UpdateProfile)
		r.Post("/picture", api.UploadPicture)
	})

	r.Route("/api/coach", func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Use(middleware.RequireRole(models.RoleCoach))
		r.Get("/members", api.ListMembers)
		r.Get("/members/{id}", api.GetMember)
		r.Get("/metrics", api.Metrics)
		r.Get("/reports/age-groups", api.AgeGroups)
	})

	// Serve resized uploads
	fileServer := http.StripPrefix("/uploads/", http.FileServer(http.Dir(absUpload)))
	r.Handle("/uploads/*", fileServer)

	addr := ":" + port
	log.Printf("SwimTeamGo API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
