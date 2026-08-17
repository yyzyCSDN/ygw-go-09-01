package permitpool

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu        sync.RWMutex
	transfers map[string]Transfer
}

func NewRegistry() *Registry { return &Registry{transfers: map[string]Transfer{}} }
func (r *Registry) Save(value Transfer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.transfers[value.Permit.RequestID] = cloneTransfer(value)
}
func (r *Registry) Get(id string) (Transfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.transfers[id]
	if !ok {
		return Transfer{}, fmt.Errorf("%w: %s", ErrTransferNotFound, id)
	}
	return cloneTransfer(value), nil
}
func (r *Registry) Remove(id string) { r.mu.Lock(); defer r.mu.Unlock(); delete(r.transfers, id) }
func (r *Registry) List() []Transfer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Transfer, 0, len(r.transfers))
	for _, value := range r.transfers {
		result = append(result, cloneTransfer(value))
	}
	return result
}
