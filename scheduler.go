package permitpool

import (
	"fmt"
	"sort"
	"sync"
)

type Scheduler struct {
	mu       sync.Mutex
	requests []Request
}

func (s *Scheduler) Add(request Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, request)
	sort.SliceStable(s.requests, func(i, j int) bool { return s.requests[i].Priority < s.requests[j].Priority })
}
func (s *Scheduler) Len() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.requests) }
func (s *Scheduler) Next() (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) == 0 {
		return Request{}, fmt.Errorf("queue empty")
	}
	request := s.requests[0]
	s.requests = append([]Request(nil), s.requests[1:]...)
	return request, nil
}
