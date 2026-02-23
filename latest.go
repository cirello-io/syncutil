package syncutil

import (
	"context"
	"errors"
	"sync"
)

type Doer[T any] func(ctx context.Context, v T)

type TakeLatestFlight[T any] struct {
	mu     sync.RWMutex
	done   bool
	ch     chan T
	cancel context.CancelFunc
}

func TakeLatest[T any](dofunc Doer[T]) *TakeLatestFlight[T] {
	lf := &TakeLatestFlight[T]{
		ch:     make(chan T),
		cancel: func() {},
	}
	go func() {
		for {
			payload, ok := <-lf.ch
			lf.cancel()
			if !ok {
				return
			}
			ctx, cancel := context.WithCancel(context.Background())
			lf.cancel = cancel
			go dofunc(ctx, payload)
		}
	}()
	return lf
}

var ErrClosed = errors.New("TakeLatestFlight is already closed")

func (r *TakeLatestFlight[T]) Send(payload T) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.done {
		return ErrClosed
	}
	r.ch <- payload
	return nil
}

func (r *TakeLatestFlight[T]) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.done {
		return ErrClosed
	}
	close(r.ch)
	r.done = true
	return nil
}
