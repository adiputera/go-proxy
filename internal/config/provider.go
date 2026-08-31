package config

import (
	"context"
	"log"
	"sync/atomic"
	"time"
)

type Provider struct {
	loader   *Loader
	snapshot atomic.Value
}

func NewProvider(loader *Loader) *Provider {
	return &Provider{
		loader: loader,
	}
}

func (p *Provider) Start(ctx context.Context, interval time.Duration) {
	// Initial load
	p.reload(ctx)

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.reload(ctx)
			}
		}
	}()
}

func (p *Provider) reload(ctx context.Context) {
	snap, err := p.loader.Load(ctx)
	if err != nil {
		log.Printf("Failed to reload configuration: %v", err)
		return
	}
	p.snapshot.Store(snap)
}

func (p *Provider) Current() *Snapshot {
	val := p.snapshot.Load()
	if snap, ok := val.(*Snapshot); ok {
		return snap
	}
	// Fallback to empty if not loaded
	return &Snapshot{}
}
