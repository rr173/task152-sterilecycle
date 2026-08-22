package service

import "context"

func (s *Service) Recover(ctx context.Context) error {
	return s.store.AssertHealthy(ctx)
}
