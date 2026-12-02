package auth

import (
	"testing"
	"time"
)

const testSecret = "test-secret-test-secret-test-secret-123"

func TestTokenRoundTrip(t *testing.T) {
	m := NewTokenManager(testSecret, time.Hour)
	token, _, err := m.Issue(42)
	if err != nil {
		t.Fatal(err)
	}
	id, err := m.Parse(token)
	if err != nil || id != 42 {
		t.Fatalf("Parse() = %d, %v; want 42, nil", id, err)
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	token, _, _ := NewTokenManager(testSecret, time.Hour).Issue(1)
	other := NewTokenManager("another-secret-another-secret-12345", time.Hour)
	if _, err := other.Parse(token); err == nil {
		t.Fatal("expected error for token signed with a different secret")
	}
}

func TestParseRejectsExpired(t *testing.T) {
	past := NewTokenManager(testSecret, time.Hour)
	past.now = func() time.Time { return time.Now().Add(-48 * time.Hour) }
	token, _, _ := past.Issue(1)

	if _, err := NewTokenManager(testSecret, time.Hour).Parse(token); err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	if _, err := NewTokenManager(testSecret, time.Hour).Parse("bukan.token.valid"); err == nil {
		t.Fatal("expected error for malformed token")
	}
}
