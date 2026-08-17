package permitpool

import (
	"sync"
	"time"
)

type ProgressEvent struct {
	RequestID, Stage string
	At               time.Time
}
type ProgressLog struct {
	mu     sync.RWMutex
	events []ProgressEvent
}

func NewProgressLog() *ProgressLog { return &ProgressLog{} }
func (l *ProgressLog) Record(event ProgressEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}
func (l *ProgressLog) Events() []ProgressEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]ProgressEvent(nil), l.events...)
}
