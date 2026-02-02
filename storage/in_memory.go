package storage

import (
	"github.com/SpeedyGonzales15/go-microservice/models"
	"sync"
)

type InMemoryStorage struct {
	users map[int]*models.User
	mu    sync.RWMutex
}

func NewInMemoryStorage() *InMemoryStorage {
	storage := &InMemoryStorage{
		users: make(map[int]*models.User),
	}

	storage.initTestData()

	return storage
}
func (s *InMemoryStorage) initTestData() {
	s.mu.Lock()
	defer s.mu.Unlock()

	initialUsers := []*models.User{
		{
			ID:    1,
			Name:  "Иван Иванов",
			Email: "ivan@example.com",
		},
		{
			ID:    2,
			Name:  "Мария Петрова",
			Email: "maria@example.com",
		},
		{
			ID:    3,
			Name:  "Алексей Сидоров",
			Email: "alexey@example.com",
		},
	}

	for _, user := range initialUsers {
		s.users[user.ID] = user
	}
}

func (s *InMemoryStorage) Get(id int) (*models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if exists {
		userCopy := *user
		return &userCopy, true
	}
	return nil, false
}

func (s *InMemoryStorage) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, *user)
	}
	return users
}

func (s *InMemoryStorage) Set(id int, user *models.User) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[id] = user
}

func (s *InMemoryStorage) Delete(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.users, id)
}

func (s *InMemoryStorage) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.users)
}

func (s *InMemoryStorage) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users = make(map[int]*models.User)
}
