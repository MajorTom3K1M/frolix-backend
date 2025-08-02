package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/amath/backend/pkg/database"
	"github.com/amath/backend/services/user-service/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStats(ctx context.Context, userID uuid.UUID, gamesPlayed, gamesWon int) error
}

type userRepository struct {
	db *database.DB
}

func NewUserRepository(db *database.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (id, username, email, password_hash, rating, games_played, games_won, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	
	_, err := r.db.Exec(ctx, query,
		user.ID, user.Username, user.Email, user.PasswordHash,
		user.Rating, user.GamesPlayed, user.GamesWon, user.CreatedAt, user.UpdatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	user := &model.User{}
	query := `
		SELECT id, username, email, password_hash, rating, games_played, games_won, created_at, updated_at
		FROM users WHERE id = $1
	`
	
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Rating, &user.GamesPlayed, &user.GamesWon, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}
	
	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	user := &model.User{}
	query := `
		SELECT id, username, email, password_hash, rating, games_played, games_won, created_at, updated_at
		FROM users WHERE email = $1
	`
	
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Rating, &user.GamesPlayed, &user.GamesWon, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	
	return user, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	user := &model.User{}
	query := `
		SELECT id, username, email, password_hash, rating, games_played, games_won, created_at, updated_at
		FROM users WHERE username = $1
	`
	
	err := r.db.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Rating, &user.GamesPlayed, &user.GamesWon, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	
	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	query := `
		UPDATE users 
		SET username = $2, email = $3, rating = $4, games_played = $5, games_won = $6, updated_at = $7
		WHERE id = $1
	`
	
	_, err := r.db.Exec(ctx, query,
		user.ID, user.Username, user.Email, user.Rating,
		user.GamesPlayed, user.GamesWon, user.UpdatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	return nil
}

func (r *userRepository) UpdateStats(ctx context.Context, userID uuid.UUID, gamesPlayed, gamesWon int) error {
	query := `
		UPDATE users 
		SET games_played = games_played + $2, games_won = games_won + $3, updated_at = NOW()
		WHERE id = $1
	`
	
	_, err := r.db.Exec(ctx, query, userID, gamesPlayed, gamesWon)
	if err != nil {
		return fmt.Errorf("failed to update user stats: %w", err)
	}
	
	return nil
}