package jwt

import (
	"context"
	"crypto/ed25519"
)

type KeyFetcher func(ctx context.Context) (map[string]ed25519.PublicKey, error)

func (v *Verifier) Preload(ctx context.Context) error {
	keys, err := v.fetch(ctx)
	if err != nil {
		return err
	}
	for kid, key := range keys {
		v.put(kid, key)
	}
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

	keys, err := v.fetch(ctx)
	if err != nil {
		return err
	}
	for kid, key := range keys {
		v.put(kid, key)
	}
	return nil
}
