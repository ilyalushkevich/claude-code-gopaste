package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"gopaste/internal/config"
	"gopaste/internal/database"
	"gopaste/internal/handler"
	"gopaste/internal/repository"
	"gopaste/internal/service"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	db := database.Connect(cfg)
	rdb := database.NewRedisClient(cfg)

	repo := repository.NewPasteRepository(db)
	svc := service.NewPasteService(repo, rdb)

	tmpl := handler.LoadTemplates()
	pasteH := handler.NewPasteHandler(svc, tmpl)
	apiH := handler.NewAPIHandler(svc)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.Static("/static", "./static")

	r.GET("/", pasteH.Index)
	r.POST("/", pasteH.Create)
	r.GET("/p/:slug", pasteH.View)
	r.GET("/p/:slug/raw", pasteH.Raw)

	api := r.Group("/api")
	{
		api.POST("/pastes", apiH.CreatePaste)
		api.GET("/pastes/:slug", apiH.GetPaste)
		api.DELETE("/pastes/:slug", apiH.DeletePaste)
	}

	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			n, err := svc.CleanupExpired()
			if err != nil {
				log.Printf("cleanup error: %v", err)
			} else if n > 0 {
				log.Printf("cleaned up %d expired pastes", n)
			}
		}
	}()

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		log.Printf("gopaste listening on :%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}
