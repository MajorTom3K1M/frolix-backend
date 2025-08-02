package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	userPb "github.com/amath/backend/api/proto/user"
	gamePb "github.com/amath/backend/api/proto/game"
	matchPb "github.com/amath/backend/api/proto/match"
	"github.com/amath/backend/pkg/config"
	"github.com/amath/backend/pkg/jwt"
	"github.com/amath/backend/pkg/logger"
	"github.com/amath/backend/services/api-gateway/internal/handler"
	"github.com/amath/backend/services/api-gateway/internal/middleware"
	"github.com/amath/backend/services/api-gateway/internal/websocket"
)

const (
	serviceName = "api-gateway"
	version     = "1.0.0"
)

func main() {
	// Load configuration
	cfg, err := config.Load(serviceName)
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.NewForService(&cfg.Logger, serviceName, version)
	defer log.Sync()

	log.Info("Starting API Gateway",
		logger.String("version", version),
		logger.String("environment", cfg.Environment),
	)

	// Initialize JWT manager
	jwtManager := jwt.New(&cfg.JWT, log)

	// Connect to gRPC services
	userConn, err := grpc.Dial(cfg.GRPC.UserServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Failed to connect to user service", logger.Error(err))
	}
	defer userConn.Close()

	gameConn, err := grpc.Dial(cfg.GRPC.GameServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Failed to connect to game service", logger.Error(err))
	}
	defer gameConn.Close()

	matchConn, err := grpc.Dial(cfg.GRPC.MatchServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Failed to connect to match service", logger.Error(err))
	}
	defer matchConn.Close()

	// Create gRPC clients
	userClient := userPb.NewUserServiceClient(userConn)
	gameClient := gamePb.NewGameServiceClient(gameConn)
	matchClient := matchPb.NewMatchServiceClient(matchConn)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(log)
	go wsHub.Run()

	// Initialize handlers
	userHandler := handler.NewUserHandler(userClient, log)
	gameHandler := handler.NewGameHandler(gameClient, log)
	matchHandler := handler.NewMatchHandler(matchClient, log)
	wsHandler := handler.NewWebSocketHandler(wsHub, jwtManager, log)

	// Setup Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(middleware.Logger(log))
	router.Use(middleware.Recovery(log))
	router.Use(middleware.CORS())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": serviceName,
			"version": version,
		})
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// User routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		user := v1.Group("/user")
		user.Use(middleware.AuthRequired(jwtManager))
		{
			user.GET("/profile", userHandler.GetProfile)
			user.PUT("/profile", userHandler.UpdateProfile)
		}

		// Game routes
		game := v1.Group("/game")
		game.Use(middleware.AuthRequired(jwtManager))
		{
			game.POST("/create", gameHandler.CreateGame)
			game.POST("/:id/move", gameHandler.MakeMove)
			game.GET("/:id", gameHandler.GetGameState)
			game.POST("/:id/end", gameHandler.EndGame)
		}

		// Match routes
		match := v1.Group("/match")
		match.Use(middleware.AuthRequired(jwtManager))
		{
			match.POST("/join", matchHandler.JoinQueue)
			match.POST("/leave", matchHandler.LeaveQueue)
			match.GET("/status", matchHandler.GetQueueStatus)
		}
	}

	// WebSocket endpoint
	router.GET("/ws", wsHandler.HandleWebSocket)

	// Create HTTP server
	server := &http.Server{
		Addr:           fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:        router,
		ReadTimeout:    time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.Server.WriteTimeout) * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server
	go func() {
		log.Info("API Gateway started", logger.String("address", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", logger.Error(err))
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down API Gateway...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 
		time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("Server forced to shutdown", logger.Error(err))
	} else {
		log.Info("API Gateway stopped gracefully")
	}
}