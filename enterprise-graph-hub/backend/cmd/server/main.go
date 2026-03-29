package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/yogeshgaikwad/enterprise-graph-hub/internal/api"
	"github.com/yogeshgaikwad/enterprise-graph-hub/internal/auth"
	"github.com/yogeshgaikwad/enterprise-graph-hub/internal/graph"
	"github.com/yogeshgaikwad/enterprise-graph-hub/internal/pipeline"
	"github.com/yogeshgaikwad/enterprise-graph-hub/pkg/cache"
	"github.com/yogeshgaikwad/enterprise-graph-hub/pkg/neo4j"
)

func main() {
	neo4jURI := getEnv("NEO4J_URI", "bolt://localhost:7687")
	neo4jUser := getEnv("NEO4J_USER", "neo4j")
	neo4jPass := getEnv("NEO4J_PASS", "pass1234")
	port := getEnv("PORT", "8080")

	// Neo4j
	driver, err := neo4j.NewDriver(neo4jURI, neo4jUser, neo4jPass)
	if err != nil {
		log.Fatalf("neo4j connect failed: %v", err)
	}
	defer driver.Close()

	cacheClient := cache.NewMemOnly()

	// Pipeline
	pl := pipeline.New(driver, pipeline.Config{
		Workers:    10,
		BufferSize: 1000,
		RateLimit:  500,
	})
	pl.Start()
	defer pl.Stop()

	// Auth
	authMiddleware := auth.NewMiddleware(getEnv("JWT_SECRET", "dev-secret-change-in-prod"))

	// GraphQL
	gqlHandler := graph.NewHandler(driver, cacheClient)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	}))

	// Public routes
	r.Get("/health", api.HealthHandler)
	r.Handle("/graphql", gqlHandler)
	r.Post("/auth/token", auth.TokenHandler(getEnv("JWT_SECRET", "dev-secret-change-in-prod")))

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Post("/pipeline/ingest", api.IngestHandler(pl))
		r.Get("/pipeline/status", api.PipelineStatusHandler(pl))
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Printf("🚀 EnterpriseGraph Hub running on :%s", port)
		log.Printf("   GraphQL: http://localhost:%s/graphql", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}