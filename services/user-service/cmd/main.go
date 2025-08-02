package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	pb "github.com/amath/backend/api/proto/user"
	"github.com/amath/backend/pkg/config"
	"github.com/amath/backend/pkg/database"
	"github.com/amath/backend/pkg/jwt"
	"github.com/amath/backend/pkg/logger"
	"github.com/amath/backend/services/user-service/internal/repository"
	"github.com/amath/backend/services/user-service/internal/service"
)

const (
	serviceName = "user-service"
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

	log.Info("Starting user service",
		logger.String("version", version),
		logger.String("environment", cfg.Environment),
	)

	// Initialize database
	db, err := database.New(&cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to database", logger.Error(err))
	}
	defer db.Close()

	// Initialize JWT manager
	jwtManager := jwt.New(&cfg.JWT, log)

	// Initialize repository
	userRepo := repository.NewUserRepository(db)

	// Initialize service
	userService := service.NewUserService(userRepo, jwtManager, log)

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register services
	pb.RegisterUserServiceServer(grpcServer, userService)

	// Register health check
	healthServer := health.NewServer()
	healthServer.SetServingStatus(serviceName, grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)

	// Enable reflection for development
	if cfg.Environment == "development" {
		reflection.Register(grpcServer)
	}

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("Failed to listen", logger.String("address", addr), logger.Error(err))
	}

	log.Info("User service started", logger.String("address", addr))

	// Graceful shutdown
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal("Failed to serve", logger.Error(err))
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down user service...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 
		time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	shutdownChan := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(shutdownChan)
	}()

	select {
	case <-shutdownCtx.Done():
		log.Warn("Forced shutdown due to timeout")
		grpcServer.Stop()
	case <-shutdownChan:
		log.Info("User service stopped gracefully")
	}
}