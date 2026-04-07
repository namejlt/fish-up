package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"stock-analyzer/internal/analyzer"
	"stock-analyzer/internal/api"
	"stock-analyzer/internal/config"
	"stock-analyzer/internal/database"
	"stock-analyzer/internal/llm"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("Failed to load config, using defaults: %v", err)
		cfg = config.DefaultConfig()
	}

	log.Printf("LLM Config - Provider: %s, OpenAIURL: %s, OpenAIKey: %s, Model: %s",
		cfg.LLM.Provider, cfg.LLM.OpenAIURL, cfg.LLM.OpenAIKey, cfg.LLM.Model)

	db, err := database.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	llmManager := llm.NewLLMManager(&cfg.LLM)
	stockAnalyzer := analyzer.NewAnalyzer(db, llmManager)

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	handler := api.NewHandler(db, stockAnalyzer, llmManager)
	handler.RegisterRoutes(router)

	go func() {
		addr := ":" + cfg.Server.Port
		log.Printf("Server starting on %s", addr)
		if err := router.Run(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	time.Sleep(2 * time.Second)
	log.Println("Server exited")
}
