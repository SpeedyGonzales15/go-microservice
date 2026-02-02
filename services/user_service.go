package services

import (
	"errors"
	"sync"
	"time"

	"github.com/SpeedyGonzales15/go-microservice/metrics"
	"github.com/SpeedyGonzales15/go-microservice/models"
	"github.com/SpeedyGonzales15/go-microservice/storage"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidEmail = errors.New("invalid email format")
)

type UserService struct {
	storage *storage.InMemoryStorage
	mu      sync.RWMutex
}

func NewUserService() *UserService {
	return &UserService{
		storage: storage.NewInMemoryStorage(),
	}
}

func (s *UserService) GetAllUsers() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.storage.GetAll()
}

func (s *UserService) GetUser(id int) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.storage.Get(id)
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) CreateUser(userReq models.UserRequest) (*models.User, error) {
	if !isValidEmail(userReq.Email) {
		return nil, ErrInvalidEmail
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	users := s.storage.GetAll()
	newID := 1
	if len(users) > 0 {
		newID = users[len(users)-1].ID + 1
	}

	user := &models.User{
		ID:        newID,
		Name:      userReq.Name,
		Email:     userReq.Email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	go s.updateUserMetrics()
	s.storage.Set(newID, user)
	return user, nil
}

func (s *UserService) UpdateUser(id int, userReq models.UserRequest) (*models.User, error) {
	if !isValidEmail(userReq.Email) {
		return nil, ErrInvalidEmail
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.storage.Get(id)
	if !exists {
		return nil, ErrUserNotFound
	}

	user.Name = userReq.Name
	user.Email = userReq.Email
	user.UpdatedAt = time.Now()

	s.storage.Set(id, user)
	return user, nil
}

func (s *UserService) DeleteUser(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.storage.Get(id); !exists {
		return ErrUserNotFound
	}

	go s.updateUserMetrics()
	s.storage.Delete(id)
	return nil
}

func isValidEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}

	at := -1
	dot := -1
	for i, c := range email {
		if c == '@' {
			at = i
		} else if c == '.' && at != -1 {
			dot = i
		}
	}
	return at > 0 && dot > at+1 && dot < len(email)-1
}

func (s *UserService) updateUserMetrics() {
	metrics.UpdateUserCount(s.storage.Count())
}
