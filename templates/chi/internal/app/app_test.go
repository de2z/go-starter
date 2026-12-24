package app

import (
	"context"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/de2z/go-starter/core/config"
)

type fakeworker struct {
	stopped atomic.Bool
}

func (w *fakeworker) Run(ctx context.Context) {
	<-ctx.Done()
	time.Sleep(20 * time.Millisecond)
	w.stopped.Store(true)
}

func TestNew_NoFeatures(t *testing.T) {
	a, err := New(&config.Config{}, nil, slog.New(slog.DiscardHandler))

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if a.Health == nil {
		t.Error("Health = nil, want health handler")
	}

	if len(a.Modules) != 0 {
		t.Errorf("len(Modules) = %d, want = 0", len(a.Modules))
	}

}

func TestStartWorkers_WaitForAll(t *testing.T) {
	w1, w2 := &fakeworker{}, &fakeworker{}

	a := &App{Workers: []Worker{w1, w2}}

	ctx, cancel := context.WithCancel(t.Context())
	wait := a.StartWorkers(ctx)

	cancel()
	wait()

	if !w1.stopped.Load() || !w2.stopped.Load() {
		t.Errorf("wait() returned before workers stopped: w1=%v, w2=%v", w1.stopped.Load(), w2.stopped.Load())
	}
}
