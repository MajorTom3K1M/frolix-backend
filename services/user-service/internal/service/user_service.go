package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/amath/backend/api/proto/user"
	"github.com/amath/backend/pkg/jwt"
	"github.com/amath/backend/pkg/logger"
	"github.com/amath/backend/services/user-service/internal/model"
	"github.com/amath/backend/services/user-service/internal/repository"
)

type UserService struct {
	pb.UnimplementedUserServiceServer
	userRepo   repository.UserRepository
	jwtManager *jwt.Manager
	logger     logger.Logger
}

func NewUserService(userRepo repository.UserRepository, jwtManager *jwt.Manager, logger logger.Logger) *UserService {
	return &UserService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
		logger:     logger,
	}
}

func (s *UserService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	// Validate input
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("username, email, and password are required")
	}

	// Check if user already exists
	existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	existingUser, _ = s.userRepo.GetByUsername(ctx, req.Username)
	if existingUser != nil {
		return nil, fmt.Errorf("user with username %s already exists", req.Username)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("failed to hash password")
		return nil, fmt.Errorf("failed to hash password")
	}

	// Create user
	user := &model.User{
		ID:           uuid.New(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Rating:       1200, // Default rating
		GamesPlayed:  0,
		GamesWon:     0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("failed to create user")
		return nil, fmt.Errorf("failed to create user")
	}

	// Generate JWT token
	token, err := s.jwtManager.GenerateToken(user.ID.String(), user.Username, user.Email)
	if err != nil {
		s.logger.Error("failed to generate token")
		return nil, fmt.Errorf("failed to generate token")
	}

	// Convert to protobuf user
	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		Email:        user.Email,
		Rating:       int32(user.Rating),
		GamesPlayed:  int32(user.GamesPlayed),
		GamesWon:     int32(user.GamesWon),
		CreatedAt:    timestamppb.New(user.CreatedAt),
		UpdatedAt:    timestamppb.New(user.UpdatedAt),
	}

	return &pb.RegisterResponse{
		User:  pbUser,
		Token: token,
	}, nil
}

func (s *UserService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	// Validate input
	if req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("email and password are required")
	}

	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Generate JWT token
	token, err := s.jwtManager.GenerateToken(user.ID.String(), user.Username, user.Email)
	if err != nil {
		s.logger.Error("failed to generate token")
		return nil, fmt.Errorf("failed to generate token")
	}

	// Convert to protobuf user
	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		Email:        user.Email,
		Rating:       int32(user.Rating),
		GamesPlayed:  int32(user.GamesPlayed),
		GamesWon:     int32(user.GamesWon),
		CreatedAt:    timestamppb.New(user.CreatedAt),
		UpdatedAt:    timestamppb.New(user.UpdatedAt),
	}

	return &pb.LoginResponse{
		User:  pbUser,
		Token: token,
	}, nil
}

func (s *UserService) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.GetProfileResponse, error) {
	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Convert to protobuf user
	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		Email:        user.Email,
		Rating:       int32(user.Rating),
		GamesPlayed:  int32(user.GamesPlayed),
		GamesWon:     int32(user.GamesWon),
		CreatedAt:    timestamppb.New(user.CreatedAt),
		UpdatedAt:    timestamppb.New(user.UpdatedAt),
	}

	return &pb.GetProfileResponse{
		User: pbUser,
	}, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UpdateProfileResponse, error) {
	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	// Get existing user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Update fields if provided
	if req.Username != "" {
		// Check if username is already taken by another user
		existingUser, _ := s.userRepo.GetByUsername(ctx, req.Username)
		if existingUser != nil && existingUser.ID != userID {
			return nil, fmt.Errorf("username %s is already taken", req.Username)
		}
		user.Username = req.Username
	}

	if req.Email != "" {
		// Check if email is already taken by another user
		existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
		if existingUser != nil && existingUser.ID != userID {
			return nil, fmt.Errorf("email %s is already taken", req.Email)
		}
		user.Email = req.Email
	}

	user.UpdatedAt = time.Now()

	// Update user
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("failed to update user")
		return nil, fmt.Errorf("failed to update user")
	}

	// Convert to protobuf user
	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		Email:        user.Email,
		Rating:       int32(user.Rating),
		GamesPlayed:  int32(user.GamesPlayed),
		GamesWon:     int32(user.GamesWon),
		CreatedAt:    timestamppb.New(user.CreatedAt),
		UpdatedAt:    timestamppb.New(user.UpdatedAt),
	}

	return &pb.UpdateProfileResponse{
		User: pbUser,
	}, nil
}

func (s *UserService) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	claims, err := s.jwtManager.ValidateToken(req.Token)
	if err != nil {
		return &pb.ValidateTokenResponse{
			Valid:  false,
			UserId: "",
		}, nil
	}

	return &pb.ValidateTokenResponse{
		Valid:  true,
		UserId: claims.UserID,
	}, nil
}