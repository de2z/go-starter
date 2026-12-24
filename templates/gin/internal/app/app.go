package app

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/de2z/go-starter/core/config"
	"github.com/de2z/go-starter/templates/gin/internal/handler"
	"github.com/de2z/go-starter/templates/gin/internal/router"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Worker adalah job latar yang berjalan sampai ctx dibatalkan
type Worker interface {
	Run(ctx context.Context)
}

// App berisi semua yang dirakit dari fitur: health, route, dan worker
type App struct {
	Health  *handler.HealthHandler
	Modules []router.Module
	Workers []Worker
}

// New merakit semua fitur. Tambahkan fitur baru di sini, bukan di main
func New(cfg *config.Config, pool *pgxpool.Pool, log *slog.Logger) (*App, error) {
	appCfg, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("load app config: %w", err)
	}

	_ = appCfg // hapus baris ini begitu ada fitur yang memakai appCfg

	a := &App{
		Health: handler.NewHealthHandler(pool),
	}

	// Daftarkan fitur di sini, contoh:
	// productRepo := product.NewRepository(pool)
	// a.Modules = append(a.Modules, product.NewHandler(product.NewService(productRepo)))
	// a.Workers = append(a.Workers, product.NewExpiryWorker(productRepo, log))

	return a, nil
}

// StartWorkers menjalankan semua worker, lalu mengembalikan fungsi
// untuk menunggu sampai semuanya berhenti
func (a *App) StartWorkers(ctx context.Context) (wait func()) {
	var wg sync.WaitGroup
	for _, w := range a.Workers {
		wg.Go(func() { w.Run(ctx) })
	}

	return wg.Wait
}
