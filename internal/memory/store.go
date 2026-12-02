package memory

import (
	"context"
	"sync"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type Store interface {
	Load(context.Context, string) (domain.Session, error)
	Save(context.Context, domain.Session) error
}

type InMemoryStore struct {
	mu       sync.RWMutex
	sessions map[string]domain.Session
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{sessions: map[string]domain.Session{}}
}

func (s *InMemoryStore) Load(ctx context.Context, id string) (domain.Session, error) {
	if err := ctx.Err(); err != nil {
		return domain.Session{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	if !ok {
		return domain.Session{ID: id}, nil
	}
	session.Messages = append([]domain.ChatMessage(nil), session.Messages...)
	return session, nil
}

func (s *InMemoryStore) Save(ctx context.Context, session domain.Session) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session.Messages = append([]domain.ChatMessage(nil), session.Messages...)
	s.sessions[session.ID] = session
	return nil
}
