package main

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"radiofreq/backend/internal/config"
	"radiofreq/backend/internal/db"
	"radiofreq/backend/internal/handlers"
	"radiofreq/backend/internal/middleware"
	"radiofreq/backend/internal/router"
	"radiofreq/backend/internal/seed"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	client, database, err := db.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := client.Disconnect(shutdownCtx); err != nil {
			log.Printf("mongo disconnect failed: %v", err)
		}
	}()

	collections := db.NewCollections(database)
	if cfg.SeedOnStart {
		seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
		if err := seed.ImportSeedData(seedCtx, collections, cfg.CSVDir, cfg.MongoDB); err != nil {
			seedCancel()
			log.Fatalf("seed import failed: %v", err)
		}
		seedCancel()
		log.Printf("seed data imported from %s", seed.DescribeSeedSource(cfg.CSVDir, cfg.MongoDB))
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	allowedOrigins := parseAllowedOrigins(cfg.CORSAllowOrigin)
	engine.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if len(allowedOrigins) == 0 {
				return false
			}

			for _, allowed := range allowedOrigins {
				if allowed == "*" || origin == allowed {
					return true
				}
			}

			parsed, err := url.Parse(origin)
			if err != nil {
				return false
			}
			host := strings.ToLower(parsed.Hostname())
			return host == "localhost" || host == "127.0.0.1"
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	handler := handlers.New(collections, cfg)
	authMiddleware := middleware.Auth(cfg)
	router.RegisterRoutes(engine, handler, authMiddleware)

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	address := ":" + cfg.Port
	log.Printf("backend listening on %s", address)
	if err := engine.Run(address); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func parseAllowedOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		origins = append(origins, trimmed)
	}
	return origins
}
