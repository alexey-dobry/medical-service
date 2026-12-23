package keyfetch

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
)

func HTTP(url string, timeout time.Duration) jwt.KeyFetcher {
	client := &http.Client{Timeout: timeout}

	return func(ctx context.Context) (map[string]ed25519.PublicKey, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("fetch jwks: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("fetch jwks: unexpected status %d", resp.StatusCode)
		}
		return jwt.ParseJWKS(io.LimitReader(resp.Body, 64<<10)) // ограничение размера ответа
	}
}
