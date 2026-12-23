package auth

import (
	"errors"
	"fmt"
	"redditclone/internal/model"
	"redditclone/internal/repository"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	usernamePattern       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)
	ErrInvalidToken       = errors.New("invalid token")
)

type ValidationError struct {
	Param   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Claims struct {
	Users model.User `json:"user"`
	jwt.RegisteredClaims
}

type Service struct {
	repo      repository.AuthRepository
	jwtSecret []byte
}

func NewService(repo repository.AuthRepository, jwtSecret string) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *Service) Register(username, password string) (string, error) {
	if !usernamePattern.MatchString(username) {
		return "", &ValidationError{
			Param:   "username",
			Message: "must be 1-32 letters, digits, underscores or hyphnes",
		}
	}

	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return "", &ValidationError{
			Param:   "password",
			Message: "must be at least 8 characters and at most 72 bytes",
		}
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	user, err := s.repo.Create(username, passwordHash)
	if errors.Is(err, repository.ErrUsernameToken) {
		return "", &ValidationError{
			Param:   "username",
			Message: "already exists",
		}
	}
	if err != nil {
		return "", fmt.Errorf("create user: %w", err)

	}

	return s.generateJWT(user)
}

func (s *Service) Login(username, password string) (string, error) {
	if !usernamePattern.MatchString(username) {
		return "", &ValidationError{
			Param:   "username",
			Message: "must be 1-32 letters, digits, underscores or hyphnes",
		}
	}

	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return "", &ValidationError{
			Param:   "password",
			Message: "must be at least 8 characters and at most 72 bytes",
		}
	}

	user, passwordHash, err := s.repo.Find(username)
	if errors.Is(err, repository.ErrUserNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("find user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(passwordHash, []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("compare password hash: %w", err)
	}

	return s.generateJWT(user)
}

func (s *Service) generateJWT(user model.User) (string, error) {
	now := time.Now()
	claims := Claims{
		Users: user,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return tokenString, nil
}

func (s *Service) ValidateToken(tokenString string) (model.User, error) {
	if tokenString == "" {
		return model.User{}, ErrInvalidToken
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) || errors.Is(err, jwt.ErrTokenMalformed) ||
			errors.Is(err, jwt.ErrTokenSignatureInvalid) || errors.Is(err, jwt.ErrTokenInvalidClaims) {
			return model.User{}, ErrInvalidToken
		}
		return model.User{}, fmt.Errorf("parse token: %w", err)
	}

	if !token.Valid {
		return model.User{}, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || claims == nil {
		return model.User{}, ErrInvalidToken
	}

	if claims.Users.ID == "" || claims.Users.Username == "" {
		return model.User{}, ErrInvalidToken
	}

	return claims.Users, nil
}
