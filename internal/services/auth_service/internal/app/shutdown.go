package app

import (
	"context"
	"errors"
	"fmt"
)

func (a *app) shutdown(ctx context.Context) error {
	a.health.SetReady(false)

	a.logger.Info("stopping all services")

	var errs []error

	if err := a.rest.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("REST shutdown: %w", err))
	}

	if err := a.relay.Stop(ctx); err != nil {
		errs = append(errs, fmt.Errorf("Outbox relay shutdown: %w", err))
	}

	for i := len(a.closers) - 1; i >= 0; i-- {
		c := a.closers[i]
		if err := c.fn(); err != nil {
			errs = append(errs, fmt.Errorf("%s close: %w", c.name, err))
		}
	}

	if err := errors.Join(errs...); err != nil {
		a.logger.Warnf("app stopped with errors: %s", err)
		return err
	}

	a.logger.Info("app was gracefully shutdown")
	return nil
}
