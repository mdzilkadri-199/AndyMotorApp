package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	err   error
	block bool // menunggu sampai context habis
}

func (f fakeRepo) PingDatabase(ctx context.Context) error {
	if f.block {
		<-ctx.Done()
		return ctx.Err()
	}
	return f.err
}

func TestCheckDatabaseUp(t *testing.T) {
	report := NewHealthService(fakeRepo{}).Check(context.Background())
	if !report.DatabaseUp {
		t.Fatal("DatabaseUp = false, want true")
	}
}

func TestCheckDatabaseDown(t *testing.T) {
	report := NewHealthService(fakeRepo{err: errors.New("connection refused")}).Check(context.Background())
	if report.DatabaseUp {
		t.Fatal("DatabaseUp = true, want false")
	}
}

func TestCheckHonorsTimeout(t *testing.T) {
	svc := &HealthService{repo: fakeRepo{block: true}, timeout: 20 * time.Millisecond}

	start := time.Now()
	report := svc.Check(context.Background())

	if report.DatabaseUp {
		t.Fatal("DatabaseUp = true, want false after timeout")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Check took %v, timeout was not applied", elapsed)
	}
}
