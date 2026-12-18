package authmw

import (
	"sync"
	"time"
)

type RevocationList struct {
	mu sync.RWMutex
	m  map[string]time.Time // jti -> exp токена
}

func NewRevocationList() *RevocationList {
	return &RevocationList{m: make(map[string]time.Time)}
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
	for jti, exp := range r.m {
		if !now.Before(exp) {
			delete(r.m, jti)
		}
	}
	r.mu.Unlock()
}
