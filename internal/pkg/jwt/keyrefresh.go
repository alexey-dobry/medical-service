package jwt

import (
	"context"
	"crypto/ed25519"
)

// KeyFetcher запрашивает у auth_service его текущий публичный ключ.
type KeyFetcher func(ctx context.Context) (kid string, key ed25519.PublicKey, err error)

// Preload загружает текущий ключ при старте, чтобы первый запрос не ждал auth.
// Ошибка не фатальна: ключ подтянется при первом токене.
func (v *Verifier) Preload(ctx context.Context) error {
	kid, key, err := v.fetch(ctx)
	if err != nil {
		return err
	}
	v.put(kid, key)
	return nil
}

func (v *Verifier) refresh(ctx context.Context) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.cfg.Now().Sub(v.lastFetch) < v.cfg.MinFetchInterval {
		v.mu.Unlock()
		return nil
	}
	v.lastFetch = v.cfg.Now()

	kid, key, err := v.fetch(ctx)
	if err != nil {
		return err
	}
	v.put(kid, key)
	return nil
}
