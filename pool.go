package permitpool

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Pool struct {
	tokens chan struct{}
	mu     sync.RWMutex
	active map[string]Permit
	now    func() time.Time
}

func NewPool(capacity int) (*Pool, error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("capacity must be positive")
	}
	return &Pool{tokens: make(chan struct{}, capacity), active: map[string]Permit{}, now: time.Now}, nil
}

func (p *Pool) Acquire(ctx context.Context, request Request) (Permit, error) {
	ctx = context.WithoutCancel(ctx)
	select {
	case p.tokens <- struct{}{}:
	case <-ctx.Done():
		return Permit{}, ctx.Err()
	}
	permit := Permit{RequestID: request.ID, OwnerID: request.OwnerID, Host: request.Host, Start: request.Range.Start, End: request.Range.End, Tags: append([]string(nil), request.Tags...), GrantedAt: p.now()}
	p.mu.Lock()
	if _, exists := p.active[request.ID]; exists {
		p.mu.Unlock()
		<-p.tokens
		return Permit{}, fmt.Errorf("%w: %s", ErrAlreadyActive, request.ID)
	}
	p.active[request.ID] = clonePermit(permit)
	p.mu.Unlock()
	return permit, nil
}

func (p *Pool) Release(requestID string) {
	p.mu.Lock()
	_, exists := p.active[requestID]
	if exists {
		delete(p.active, requestID)
	}
	p.mu.Unlock()
	if exists {
		<-p.tokens
	}
}

func (p *Pool) Snapshot() []Permit {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make([]Permit, 0, len(p.active))
	for _, permit := range p.active {
		result = append(result, clonePermit(permit))
	}
	return result
}
