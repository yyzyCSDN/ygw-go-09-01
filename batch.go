package permitpool

import (
	"context"
	"fmt"
)

func (s *Service) StartBatch(ctx context.Context, requests []Request) ([]Transfer, error) {
	seen := map[string]struct{}{}
	results := make([]Transfer, 0, len(requests))
	for _, request := range requests {
		if _, exists := seen[request.ID]; exists {
			return nil, fmt.Errorf("duplicate request %s", request.ID)
		}
		seen[request.ID] = struct{}{}
		transfer, err := s.Start(ctx, request)
		if err != nil {
			for _, started := range results {
				s.registry.Remove(started.Permit.RequestID)
				s.pool.Release(started.Permit.RequestID)
			}
			return nil, err
		}
		results = append(results, transfer)
	}
	return results, nil
}
