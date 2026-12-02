package memory

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

type Options struct {
	MaxTurns  int
	MaxTokens int
}

type Manager struct {
	store Store
	opts  Options
	locks sync.Map
}

func NewManager(store Store, opts Options) *Manager {
	if opts.MaxTurns < 1 {
		opts.MaxTurns = 6
	}
	if opts.MaxTokens < 1 {
		opts.MaxTokens = 1800
	}
	return &Manager{store: store, opts: opts}
}

func (m *Manager) Record(ctx context.Context, sessionID, userMessage, assistantMessage string) error {
	lock := m.lockFor(sessionID)
	lock.Lock()
	defer lock.Unlock()

	session, err := m.store.Load(ctx, sessionID)
	if err != nil {
		return err
	}
	now := time.Now()
	session.ID = sessionID
	session.Messages = append(session.Messages,
		domain.ChatMessage{Role: "user", Content: userMessage, CreatedAt: now},
		domain.ChatMessage{Role: "assistant", Content: assistantMessage, CreatedAt: now},
	)
	session.UpdatedAt = now
	return m.store.Save(ctx, session)
}

func (m *Manager) Context(ctx context.Context, sessionID string) (string, domain.MemoryInfo, error) {
	lock := m.lockFor(sessionID)
	lock.Lock()
	defer lock.Unlock()

	session, err := m.store.Load(ctx, sessionID)
	if err != nil {
		return "", domain.MemoryInfo{}, err
	}
	info := domain.MemoryInfo{SessionID: sessionID}
	if len(session.Messages) == 0 {
		return "", info, nil
	}
	totalTurns := len(session.Messages) / 2

	keepMessages := m.opts.MaxTurns * 2
	compress := len(session.Messages) > keepMessages || estimateTokens(session.Messages) > m.opts.MaxTokens
	if compress {
		cut := len(session.Messages) - keepMessages
		if cut > 0 {
			session.Summary = appendSummary(session.Summary, session.Messages[:cut])
			session.Messages = append([]domain.ChatMessage(nil), session.Messages[cut:]...)
			session.UpdatedAt = time.Now()
			_ = m.store.Save(ctx, session)
		}
		info.Summarized = session.Summary != ""
	}

	info.Turns = totalTurns
	info.KeptTurns = len(session.Messages) / 2
	info.PromptTokens = estimateTokens(session.Messages) + estimateTextTokens(session.Summary)
	text := buildContext(session)
	return text, info, nil
}

func (m *Manager) lockFor(sessionID string) *sync.Mutex {
	value, _ := m.locks.LoadOrStore(sessionID, &sync.Mutex{})
	return value.(*sync.Mutex)
}

func buildContext(session domain.Session) string {
	var b strings.Builder
	if session.Summary != "" {
		b.WriteString("Summary of earlier conversation:\n")
		b.WriteString(session.Summary)
		b.WriteString("\n\nRecent turns:\n")
	}
	for _, message := range session.Messages {
		b.WriteString(message.Role)
		b.WriteString(": ")
		b.WriteString(message.Content)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func appendSummary(existing string, messages []domain.ChatMessage) string {
	var b strings.Builder
	if existing != "" {
		b.WriteString(existing)
		b.WriteString("\n")
	}
	for _, message := range messages {
		content := message.Content
		if len([]rune(content)) > 120 {
			content = string([]rune(content)[:120]) + "..."
		}
		b.WriteString(fmt.Sprintf("- %s: %s\n", message.Role, content))
	}
	return strings.TrimSpace(b.String())
}

func estimateTokens(messages []domain.ChatMessage) int {
	total := 0
	for _, message := range messages {
		total += estimateTextTokens(message.Content) + 4
	}
	return total
}

func estimateTextTokens(text string) int {
	runes := len([]rune(text))
	return runes/2 + 1
}
