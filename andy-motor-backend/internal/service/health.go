package service

import (
	"context"
	"log"
	"time"
)

const healthDBTimeout = 2 * time.Second

// DatabaseChecker dipenuhi oleh repository.HealthRepository.
type DatabaseChecker interface {
	PingDatabase(ctx context.Context) error
}

// HealthReport adalah hasil domain; bentuk JSON-nya ditentukan di handler (dto).
type HealthReport struct {
	DatabaseUp bool
}

type HealthService struct {
	repo    DatabaseChecker
	timeout time.Duration
}

func NewHealthService(repo DatabaseChecker) *HealthService {
	return &HealthService{repo: repo, timeout: healthDBTimeout}
}

func (s *HealthService) Check(ctx context.Context) HealthReport {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if err := s.repo.PingDatabase(ctx); err != nil {
		// Detail error hanya untuk log server.
		log.Printf("health check: database ping failed: %v", err)
		return HealthReport{DatabaseUp: false}
	}
	return HealthReport{DatabaseUp: true}
}
