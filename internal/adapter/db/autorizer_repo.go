package db

import (
	"stone/cards/authorizer/internal/domain/entities"
	"sync"
	"time"

	"github.com/google/uuid"
)

type AuthorizerRepository struct {
	mu   sync.Mutex
	list []entities.Authorizer
	pos  uint64
}

func (r *AuthorizerRepository) InsertAuthorizer(authorizer entities.Authorizer) (uuid.UUID, error) {
	r.mu.Lock()

	defer r.mu.Unlock()

	id := uuid.New()

	r.list[(r.pos+1)%10000] = authorizer

	r.mu.Unlock()
	return id, nil
}

func (r *AuthorizerRepository) GetLastOneMinuteTransactionsFromCard(card string) (int64, error) {
	r.mu.Lock()

	defer r.mu.Unlock()

	var count int64

	now := time.Now().Add(-1 * time.Minute)

	for _, v := range r.list {
		if v.Timestamp.After(now) {
			count++
		}
	}

	r.mu.Unlock()
	return count, nil
}

func NewAuthorizerRepository() *AuthorizerRepository {
	return &AuthorizerRepository{
		list: make([]entities.Authorizer, 10000),
		pos:  0,
	}
}
