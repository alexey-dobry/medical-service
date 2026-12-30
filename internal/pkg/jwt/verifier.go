package jwt

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type VerifierConfig struct {
	KeyTTL           time.Duration `yaml:"key_ttl"`
	MinFetchInterval time.Duration `yaml:"min_fetch_interval"`

	Now func() time.Time
}

type keyEntry struct {
	key      ed25519.PublicKey
	lastUsed atomic.Int64 // unix nano
}

type Verifier struct {
	fetch KeyFetcher
	cfg   VerifierConfig

	mu        sync.RWMutex
	keys      map[string]*keyEntry
	lastFetch time.Time
}

func NewVerifier(fetch KeyFetcher, cfg VerifierConfig) *Verifier {
	if cfg.KeyTTL <= 0 {
		cfg.KeyTTL = 30 * time.Minute
	}
	if cfg.MinFetchInterval <= 0 {
		cfg.MinFetchInterval = 10 * time.Second
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Verifier{fetch: fetch, cfg: cfg, keys: map[string]*keyEntry{}}
}

func (v *Verifier) ParseAccess(ctx context.Context, tokenString string) (Claims, error) {
	keyfunc := func(t *jwtlib.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("missing kid")
		}
		if key, ok := v.get(kid); ok {
			return key, nil
		}
		if err := v.refresh(ctx); err != nil {
			return nil, fmt.Errorf("fetch public key: %w", err)
		}
		if key, ok := v.get(kid); ok {
			return key, nil
		}
		return nil, fmt.Errorf("unknown kid %q", kid)
	}

	return parseClaims(tokenString, AccessToken, keyfunc, jwtlib.SigningMethodEdDSA.Alg(), v.cfg.Now)
}

func (v *Verifier) get(kid string) (ed25519.PublicKey, bool) {
	now := v.cfg.Now()

	v.mu.RLock()
	e, ok := v.keys[kid]
	v.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if now.Sub(time.Unix(0, e.lastUsed.Load())) > v.cfg.KeyTTL {
		v.mu.Lock()
		if cur, ok := v.keys[kid]; ok && cur == e {
			delete(v.keys, kid)
		}
		v.mu.Unlock()
		return nil, false
	}

	e.lastUsed.Store(now.UnixNano())
	return e.key, true
}

func (v *Verifier) put(kid string, key ed25519.PublicKey) {
	now := v.cfg.Now()
	e := &keyEntry{key: key}
	e.lastUsed.Store(now.UnixNano())

	v.mu.Lock()
	v.keys[kid] = e
	for id, old := range v.keys { // заодно чистим просроченные
		if now.Sub(time.Unix(0, old.lastUsed.Load())) > v.cfg.KeyTTL {
			delete(v.keys, id)
		}
	}
	v.mu.Unlock()
}
