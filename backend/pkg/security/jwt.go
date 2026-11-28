// HS256 JWT implemented by hand with the standard library, as the test requires.
// The algorithm is pinned and the signature is compared in constant time before trusting the payload.

package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleViewer }

type Claims struct {
	Subject   string `json:"sub"`
	Email     string `json:"email"`
	Role      Role   `json:"role"`
	Issuer    string `json:"iss"`
	IssuedAt  int64  `json:"iat"`
	NotBefore int64  `json:"nbf"`
	ExpiresAt int64  `json:"exp"`
}

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

var (
	ErrMalformed      = errors.New("token is malformed")
	ErrUnsupportedAlg = errors.New("token algorithm is not supported")
	ErrBadSignature   = errors.New("token signature is invalid")
	ErrExpired        = errors.New("token has expired")
	ErrNotYetValid    = errors.New("token is not valid yet")
	ErrWrongIssuer    = errors.New("token issuer is invalid")
	ErrInvalidClaims  = errors.New("token claims are invalid")
)

const MinSecretLen = 32

const ClockSkew = 30 * time.Second

var b64 = base64.RawURLEncoding

type Signer struct {
	secret []byte
	issuer string
	ttl    time.Duration
	now    func() time.Time
}

func NewSigner(secret []byte, issuer string, ttl time.Duration) (*Signer, error) {
	if len(secret) < MinSecretLen {
		return nil, fmt.Errorf("jwt secret must be at least %d bytes", MinSecretLen)
	}
	if ttl <= 0 {
		return nil, errors.New("jwt ttl must be positive")
	}
	return &Signer{secret: append([]byte(nil), secret...), issuer: issuer, ttl: ttl, now: time.Now}, nil
}

func (s *Signer) WithClock(now func() time.Time) *Signer {
	clone := *s
	clone.secret = append([]byte(nil), s.secret...)
	clone.now = now
	return &clone
}

func (s *Signer) TTL() time.Duration { return s.ttl }

func (s *Signer) Issue(subject, email string, role Role) (string, Claims, error) {
	if subject == "" || !role.Valid() {
		return "", Claims{}, ErrInvalidClaims
	}
	now := s.now()
	c := Claims{
		Subject:   subject,
		Email:     email,
		Role:      role,
		Issuer:    s.issuer,
		IssuedAt:  now.Unix(),
		NotBefore: now.Unix(),
		ExpiresAt: now.Add(s.ttl).Unix(),
	}
	tok, err := s.sign(header{Alg: "HS256", Typ: "JWT"}, c)
	return tok, c, err
}

func (s *Signer) sign(h header, c Claims) (string, error) {
	hb, err := json.Marshal(h)
	if err != nil {
		return "", err
	}
	cb, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	signingInput := b64.EncodeToString(hb) + "." + b64.EncodeToString(cb)
	return signingInput + "." + b64.EncodeToString(s.mac(signingInput)), nil
}

func (s *Signer) mac(signingInput string) []byte {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(signingInput))
	return m.Sum(nil)
}

func (s *Signer) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return Claims{}, ErrMalformed
	}

	hb, err := b64.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var h header
	if err := json.Unmarshal(hb, &h); err != nil {
		return Claims{}, ErrMalformed
	}
	if h.Alg != "HS256" {
		return Claims{}, ErrUnsupportedAlg
	}

	sig, err := b64.DecodeString(parts[2])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	if !hmac.Equal(sig, s.mac(parts[0]+"."+parts[1])) {
		return Claims{}, ErrBadSignature
	}

	cb, err := b64.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var c Claims
	if err := json.Unmarshal(cb, &c); err != nil {
		return Claims{}, ErrMalformed
	}

	now := s.now()
	if c.ExpiresAt == 0 || now.After(time.Unix(c.ExpiresAt, 0).Add(ClockSkew)) {
		return Claims{}, ErrExpired
	}
	if c.NotBefore != 0 && now.Add(ClockSkew).Before(time.Unix(c.NotBefore, 0)) {
		return Claims{}, ErrNotYetValid
	}
	if c.Issuer != s.issuer {
		return Claims{}, ErrWrongIssuer
	}
	if c.Subject == "" || !c.Role.Valid() {
		return Claims{}, ErrInvalidClaims
	}
	return c, nil
}
