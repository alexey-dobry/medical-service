package authmw

import (
	"context"
	"sync"
	"time"
)

type RevocationList struct {
	mu     sync.RWMutex
	m      map[string]time.Time // jti -> exp токена
	cancel context.CancelFunc
	done   chan struct{}
}

func NewRevocationList() *RevocationList {
	return &RevocationList{m: make(map[string]time.Time)}
}

func (r *RevocationList) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	r.cancel, r.done = cancel, done

	go func() {
		defer close(done)
		cleanup := time.NewTicker(time.Minute * 15)
		defer cleanup.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-cleanup.C:
				r.gc()
			}
		}
	}()
	return nil
}

func (r *RevocationList) Stop(ctx context.Context) error {
	cancel, done := r.cancel, r.done

	if cancel == nil {
		return nil
	}
	cancel()

	select {
	case <-done:
		r.cancel, r.done = nil, nil // после остановки можно запустить снова
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *RevocationList) Add(jti string, exp time.Time) {
	r.mu.Lock()
	r.m[jti] = exp
	r.mu.Unlock()
}

func (r *RevocationList) Has(jti string) bool {
	r.mu.RLock()
	exp, ok := r.m[jti]
	r.mu.RUnlock()
	return ok && time.Now().Before(exp)
}

func (r *RevocationList) gc() {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.m) < 1 {
		return
	}
	for jti, exp := range r.m {
		if !now.Before(exp) {
			delete(r.m, jti)
		}
	}
}
