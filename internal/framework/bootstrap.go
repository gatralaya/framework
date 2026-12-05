package framework

import (
	"fmt"
	"os"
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
		return fmt.Errorf("load locale: %w", err)
	}

	// Rute web inti (health, /, /app, static, dev-reload) dipasang oleh module khusus `index`.
	a.MountPages(cfg)

	// Start menangani graceful shutdown secara internal.
	return a.Start()
}
