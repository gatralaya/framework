package framework

import (
	"context"
	"fmt"
	"os"
	"time"
)

// Run menjalankan orkestrasi penuh server: membuat aplikasi, memasang modul
// dan rute inti, lalu start dengan graceful shutdown.
func Run(cfg Config) error {
	a, err := New(cfg)
	if err != nil {
		return fmt.Errorf("inisialisasi aplikasi: %w", err)
	}

	// Pasang semua modul yang terdaftar via init() (urutan import = prioritas rute).
	a.MountModules()

	// Konfigurasi menu navigasi (exclude list). Harus setelah MountModules
	// agar daftar modul sudah terdaftar, dan sebelum MountPages agar render
	// SSR memakai menu yang sudah terfilter. Fail-safe: file hilang = semua tampil.
	LoadMenuConfig(os.Getenv("CONFIG_FILE"))

	// Kata-kata UI dua bahasa (locales/id.json + locales/en.json).
	if err := Load("locales"); err != nil {
		_ = a.StopModules(context.Background())
		_ = a.db.Close()
		return fmt.Errorf("load locale: %w", err)
	}

	// Halaman publik dipasang oleh module index bila tersedia; tanpa submodule,
	// MountPages memasang fallback ke auth/app.
	a.MountPages(cfg)
	a.MountModuleHealth()

	// Hanya modul yang mengimplement Starter dan opt-in sendiri dapat membuat resource.
	startDone := make(chan error, 1)
	startCtx, startCancel := context.WithCancel(context.Background())
	defer startCancel()
	go func() {
		startDone <- a.StartEnabledModules(startCtx)
	}()
	select {
	case err := <-startDone:
		if err == nil {
			break
		}
		stopCtx, cancel := context.WithTimeout(context.Background(), a.moduleStopTimeout())
		defer cancel()
		_ = a.StopModules(stopCtx)
		_ = a.db.Close()
		return fmt.Errorf("start module: %w", err)
	case <-time.After(10 * time.Second):
		startCancel()
		if err, finished := waitForStart(startDone, 5*time.Second); finished {
			if err == nil {
				err = fmt.Errorf("start module: timeout setelah 10 detik")
			}
			stopCtx, cancel := context.WithTimeout(context.Background(), a.moduleStopTimeout())
			defer cancel()
			_ = a.StopModules(stopCtx)
			_ = a.db.Close()
			return err
		} else {
			return fmt.Errorf("start module: timeout setelah 10 detik; Start tetap hidup setelah 5 detik tambahan")
		}
	}

	// Start menangani graceful shutdown secara internal.
	return a.Start()
}

func waitForStart(startDone <-chan error, grace time.Duration) (error, bool) {
	select {
	case err := <-startDone:
		return err, true
	case <-time.After(grace):
		return nil, false
	}
}
