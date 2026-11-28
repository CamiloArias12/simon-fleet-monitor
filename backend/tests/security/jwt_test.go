// Tests for the hand-written HS256 JWT, including tampered payloads and expiry with a fixed clock.

package security

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"simon-fleet-api/pkg/security"
)

var b64 = base64.RawURLEncoding

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func newTestSigner(t *testing.T, now time.Time) *security.Signer {
	t.Helper()
	return mustSigner(t, testSecret, "fleet-test", now)
}

func mustSigner(t *testing.T, secret []byte, issuer string, now time.Time) *security.Signer {
	t.Helper()
	s, err := security.NewSigner(secret, issuer, time.Hour)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	return s.WithClock(func() time.Time { return now })
}

func TestIssueAndVerifyRoundTrip(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	s := newTestSigner(t, now)

	tok, issued, err := s.Issue("u1", "admin@example.com", security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got != issued {
		t.Fatalf("claims mismatch: got %+v want %+v", got, issued)
	}
	if got.ExpiresAt != now.Add(time.Hour).Unix() {
		t.Fatalf("unexpected exp %d", got.ExpiresAt)
	}
}

func TestVerifyRejects(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	s := newTestSigner(t, now)
	valid, _, _ := s.Issue("u1", "a@b.c", security.RoleViewer)
	parts := strings.Split(valid, ".")

	otherSigner := mustSigner(t, []byte("ffffffffffffffffffffffffffffffff"), "fleet-test", now)
	foreign, _, _ := otherSigner.Issue("u1", "a@b.c", security.RoleViewer)

	escalated := func() string {
		var c security.Claims
		raw, _ := b64.DecodeString(parts[1])
		_ = json.Unmarshal(raw, &c)
		c.Role = security.RoleAdmin
		nb, _ := json.Marshal(c)
		return parts[0] + "." + b64.EncodeToString(nb) + "." + parts[2]
	}()

	noneHeader := b64.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	hs512Header := b64.EncodeToString([]byte(`{"alg":"HS512","typ":"JWT"}`))

	cases := []struct {
		name  string
		token string
		want  error
	}{
		{"empty", "", security.ErrMalformed},
		{"two parts", parts[0] + "." + parts[1], security.ErrMalformed},
		{"four parts", valid + ".x", security.ErrMalformed},
		{"bad base64 header", "%%%." + parts[1] + "." + parts[2], security.ErrMalformed},
		{"alg none", noneHeader + "." + parts[1] + ".", security.ErrMalformed},
		{"alg none with sig", noneHeader + "." + parts[1] + "." + parts[2], security.ErrUnsupportedAlg},
		{"alg HS512", hs512Header + "." + parts[1] + "." + parts[2], security.ErrUnsupportedAlg},
		{"tampered payload", escalated, security.ErrBadSignature},
		{"signed with other key", foreign, security.ErrBadSignature},
		{"truncated signature", parts[0] + "." + parts[1] + "." + parts[2][:10], security.ErrBadSignature},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.Verify(tc.token); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestVerifyTimeClaims(t *testing.T) {
	issuedAt := time.Unix(1_700_000_000, 0)
	s := newTestSigner(t, issuedAt)
	tok, _, _ := s.Issue("u1", "a@b.c", security.RoleAdmin)

	s = s.WithClock(func() time.Time { return issuedAt.Add(time.Hour + security.ClockSkew - time.Second) })
	if _, err := s.Verify(tok); err != nil {
		t.Fatalf("within skew should be valid: %v", err)
	}

	s = s.WithClock(func() time.Time { return issuedAt.Add(time.Hour + security.ClockSkew + time.Second) })
	if _, err := s.Verify(tok); !errors.Is(err, security.ErrExpired) {
		t.Fatalf("got %v, want security.ErrExpired", err)
	}

	s = s.WithClock(func() time.Time { return issuedAt.Add(-time.Hour) })
	if _, err := s.Verify(tok); !errors.Is(err, security.ErrNotYetValid) {
		t.Fatalf("got %v, want security.ErrNotYetValid", err)
	}
}

func TestVerifyIssuer(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	a := newTestSigner(t, now)
	b := mustSigner(t, testSecret, "someone-else", now)
	tok, _, _ := b.Issue("u1", "a@b.c", security.RoleAdmin)
	if _, err := a.Verify(tok); !errors.Is(err, security.ErrWrongIssuer) {
		t.Fatalf("got %v, want security.ErrWrongIssuer", err)
	}
}

func TestNewSignerValidation(t *testing.T) {
	if _, err := security.NewSigner([]byte("short"), "x", time.Hour); err == nil {
		t.Fatal("expected error for short secret")
	}
	if _, err := security.NewSigner(testSecret, "x", 0); err == nil {
		t.Fatal("expected error for zero ttl")
	}
}

func TestIssueRejectsInvalidRole(t *testing.T) {
	s := newTestSigner(t, time.Now())
	if _, _, err := s.Issue("u1", "a@b.c", security.Role("root")); !errors.Is(err, security.ErrInvalidClaims) {
		t.Fatalf("got %v", err)
	}
}

func TestPassword(t *testing.T) {
	h, err := security.HashPassword("s3cret")
	if err != nil {
		t.Fatal(err)
	}
	if !security.CheckPassword(h, "s3cret") || security.CheckPassword(h, "wrong") {
		t.Fatal("password check mismatch")
	}
}

func TestWithClockDoesNotMutateOriginal(t *testing.T) {
	issuedAt := time.Unix(1_700_000_000, 0)
	original := newTestSigner(t, issuedAt)
	tok, _, _ := original.Issue("u1", "a@b.c", security.RoleAdmin)

	expired := original.WithClock(func() time.Time { return issuedAt.Add(48 * time.Hour) })
	if _, err := expired.Verify(tok); !errors.Is(err, security.ErrExpired) {
		t.Fatalf("clone: got %v, want ErrExpired", err)
	}
	if _, err := original.Verify(tok); err != nil {
		t.Fatalf("original must keep its clock: %v", err)
	}
}
