package db

import (
	"stone/cards/authorizer/internal/domain/entities"
	"sync"

	"github.com/google/uuid"
)

type RiskRepository struct {
	mu   sync.Mutex
	list map[uuid.UUID]entities.Risk
}

func (r *RiskRepository) InsertRisk(risk entities.Risk) {
	r.mu.Lock()

	defer r.mu.Unlock()

	id := uuid.New()

	r.list[id] = risk

	r.mu.Unlock()
}

func NewRiskRepository() *RiskRepository {
	return &RiskRepository{
		list: make(map[uuid.UUID]entities.Risk),
	}
}
