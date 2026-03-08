package runtime

import (
	"context"
	"time"
)

type PeriodicLoop struct {
	interval time.Duration
}

func NewPeriodicLoop(interval time.Duration) *PeriodicLoop {
	if interval <= 0 {
		interval = time.Second
	}

	return &PeriodicLoop{
		interval: interval,
	}
}

func (l *PeriodicLoop) Run(ctx context.Context, onTick func() error) error {
	ticker := time.NewTicker(l.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := onTick(); err != nil {
				return err
			}
		}
	}
}
