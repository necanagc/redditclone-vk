package repository

import (
	"errors"
	"redditclone/internal/model"
	"strconv"
	"strings"
	"sync"
)

var (
	ErrUsernameToken = errors.New("username already exists")
	ErrUserNotFound  = errors.New("username not found")
)

type account struct {
	user         model.User
	passwordHash []byte
}

type AuthRepo struct {
	mu    sync.RWMutex
	users map[string]account
}

func NewAuthRepository() *AuthRepo {
	return &AuthRepo{
		users: make(map[string]account),
	}
}

func (r *AuthRepo) Create(username string, passwordHash []byte) (model.User, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	key := strings.ToLower(username)
	if _, exists := r.users[key]; exists {
		return model.User{}, ErrUsernameToken
	}

	u := model.User{ID: strconv.Itoa(len(r.users) + 1), Username: username}
	r.users[key] = account{user: u, passwordHash: passwordHash}

	return u, nil
}

func (r *AuthRepo) Find(username string) (model.User, []byte, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := strings.ToLower(username)
	user, exists := r.users[key]
	if !exists {
		return model.User{}, nil, ErrUserNotFound
	}
	hash := make([]byte, len(user.passwordHash))
	copy(hash, user.passwordHash)

	return user.user, hash, nil
}

func (r *AuthRepo) FindUser(username string) (model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := strings.ToLower(username)
	user, exists := r.users[key]
	if !exists {
		return model.User{}, ErrUserNotFound
	}

	return user.user, nil
}
