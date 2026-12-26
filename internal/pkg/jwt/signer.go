package jwt

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/model"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Signer struct {
	accessKey     ed25519.PrivateKey
	accessKeyID   string
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	now           func() time.Time
}

type Option func(*Signer)

func WithClock(now func() time.Time) Option { return func(s *Signer) { s.now = now } }

func NewSigner(cfg Config, opts ...Option) (*Signer, error) {
	raw, err := base64.StdEncoding.DecodeString(cfg.AccessPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("%w: access key is not base64: %w", ErrInvalidConfig, err)
	}
	var priv ed25519.PrivateKey
	switch len(raw) {
	case ed25519.SeedSize:
		priv = ed25519.NewKeyFromSeed(raw)
	case ed25519.PrivateKeySize:
		priv = ed25519.PrivateKey(raw)
	default:
		return nil, fmt.Errorf("%w: access key must be %d or %d bytes", ErrInvalidConfig, ed25519.SeedSize, ed25519.PrivateKeySize)
	}

	s := &Signer{
		accessKey:     priv,
		accessKeyID:   cfg.AccessKeyID,
		refreshSecret: []byte(cfg.RefreshSecret),
		accessTTL:     cfg.AccessTTL,
		refreshTTL:    cfg.RefreshTTL,
		now:           time.Now,
	}
	for _, o := range opts {
		o(s)
	}
	return s, nil
}

func (s *Signer) KeyID() string { return s.accessKeyID }

func (s *Signer) PublicKey() ed25519.PublicKey {
	return s.accessKey.Public().(ed25519.PublicKey)
}

func (s *Signer) GenerateToken(userID string, role model.Role, t TokenType) (string, Claims, error) {
	now := s.now()
	claims := Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:  userID,
			ID:       uuid.NewString(),
			IssuedAt: jwtlib.NewNumericDate(now),
		},
		Role: role,
		Type: t,
	}

	var token *jwtlib.Token
	var key any
	switch t {
	case AccessToken:
		claims.ExpiresAt = jwtlib.NewNumericDate(now.Add(s.accessTTL))
		token = jwtlib.NewWithClaims(jwtlib.SigningMethodEdDSA, claims)
		token.Header["kid"] = s.accessKeyID
		key = s.accessKey
	case RefreshToken:
		claims.ExpiresAt = jwtlib.NewNumericDate(now.Add(s.refreshTTL))
		token = jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
		key = s.refreshSecret
	default:
		return "", Claims{}, fmt.Errorf("jwt - unknown token type %q", t)
	}

	str, err := token.SignedString(key)
	if err != nil {
		return "", Claims{}, fmt.Errorf("jwt - GenerateToken() - failed to sign token: %w", err)
	}
	return str, claims, nil
}

func (s *Signer) GeneratePair(userID string, role model.Role) (Pair, error) {
	access, ac, err := s.GenerateToken(userID, role, AccessToken)
	if err != nil {
		return Pair{}, err
	}
	refresh, rc, err := s.GenerateToken(userID, role, RefreshToken)
	if err != nil {
		return Pair{}, err
	}
	return Pair{AccessToken: access, RefreshToken: refresh, AccessClaims: ac, RefreshClaims: rc}, nil
}

// ParseRefresh проверяет refresh-токен (HS256). Только для auth_service.
func (s *Signer) ParseRefresh(tokenString string) (Claims, error) {
	return parseClaims(
		tokenString,
		RefreshToken,
		func(*jwtlib.Token) (any, error) { return s.refreshSecret, nil },
		jwtlib.SigningMethodHS256.Alg(),
		s.now,
	)
}

func (s *Signer) ParseAccess(tokenString string) (Claims, error) {
	return parseClaims(
		tokenString,
		AccessToken,
		func(*jwtlib.Token) (any, error) { return s.accessKey, nil },
		jwtlib.SigningMethodEdDSA.Alg(),
		s.now,
	)
}

// parseClaims — общая проверка для access и refresh.
func parseClaims(tokenString string, want TokenType, keyfunc jwtlib.Keyfunc, alg string, now func() time.Time) (Claims, error) {
	token, err := jwtlib.ParseWithClaims(tokenString, &Claims{}, keyfunc,
		jwtlib.WithValidMethods([]string{alg}),
		jwtlib.WithExpirationRequired(),
		jwtlib.WithTimeFunc(now),
	)
	if errors.Is(err, jwtlib.ErrTokenExpired) {
		return Claims{}, ErrTokenExpired
	} else if err != nil {
		return Claims{}, fmt.Errorf("jwt - parse - %w: %w", ErrTokenInvalid, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return Claims{}, fmt.Errorf("jwt - parse - %w", ErrTokenInvalid)
	}
	if claims.Type != want {
		return Claims{}, fmt.Errorf("jwt - parse - %w: expected %s token, got %q", ErrTokenInvalid, want, claims.Type)
	}
	if claims.Subject == "" || claims.ID == "" {
		return Claims{}, fmt.Errorf("jwt - parse - %w: missing sub or jti", ErrTokenInvalid)
	}
	return *claims, nil
}
