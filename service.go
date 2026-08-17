package permitpool

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	pool     *Pool
	registry *Registry
	policy   Policy
	progress *ProgressLog
	now      func() time.Time
}

func NewService(pool *Pool, registry *Registry, policy Policy, progress *ProgressLog) (*Service, error) {
	if pool == nil || registry == nil || progress == nil {
		return nil, fmt.Errorf("download dependencies are required")
	}
	return &Service{pool: pool, registry: registry, policy: policy, progress: progress, now: time.Now}, nil
}

func (s *Service) Start(ctx context.Context, request Request) (Transfer, error) {
	normalized, err := NormalizeRequest(request)
	if err != nil {
		return Transfer{}, err
	}
	if err := s.policy.Check(normalized); err != nil {
		return Transfer{}, err
	}
	permit, err := s.pool.Acquire(ctx, normalized)
	if err != nil {
		return Transfer{}, err
	}
	transfer := Transfer{Permit: permit, Status: StatusActive}
	s.registry.Save(transfer)
	s.progress.Record(ProgressEvent{RequestID: request.ID, Stage: "started", At: s.now()})
	return cloneTransfer(transfer), nil
}

func (s *Service) Finish(requestID string, bytesRead int64) error {
	transfer, err := s.registry.Get(requestID)
	if err != nil {
		return err
	}
	transfer.Status = StatusDone
	transfer.BytesRead = bytesRead
	s.registry.Save(transfer)
	s.pool.Release(requestID)
	s.progress.Record(ProgressEvent{RequestID: requestID, Stage: "finished", At: s.now()})
	return nil
}
