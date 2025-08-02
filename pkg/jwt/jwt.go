package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/amath/backend/pkg/config"
	"github.com/amath/backend/pkg/logger"
)

type Manager struct {
	secretKey      []byte
	expirationTime time.Duration
	issuer         string
	logger         logger.Logger
}

type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

func New(cfg *config.JWTConfig, log logger.Logger) *Manager {
	return &Manager{
		secretKey:      []byte(cfg.SecretKey),
		expirationTime: time.Duration(cfg.ExpirationTime) * time.Second,
		issuer:         cfg.Issuer,
		logger:         log,
	}
}

func (m *Manager) GenerateToken(userID, username, email string) (string, error) {
	now := time.Now()
	expirationTime := now.Add(m.expirationTime)

	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    m.issuer,
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(m.secretKey)
	if err != nil {
		m.logger.Error("failed to generate token", jwt.NewValidationError("", 0))
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return tokenString, nil
}

func (m *Manager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		m.logger.Error("failed to parse token", jwt.NewValidationError("", 0))
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

func (m *Manager) RefreshToken(tokenString string) (string, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	// Check if token is close to expiration (within 1 hour)
	if time.Until(claims.ExpiresAt.Time) > time.Hour {
		return "", fmt.Errorf("token doesn't need refresh yet")
	}

	return m.GenerateToken(claims.UserID, claims.Username, claims.Email)
}

func (m *Manager) GetUserIDFromToken(tokenString string) (string, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.UserID, nil
}

func (m *Manager) IsTokenExpired(tokenString string) bool {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return true
	}
	return time.Now().After(claims.ExpiresAt.Time)
}