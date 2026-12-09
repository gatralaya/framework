package framework

// PageMountFunc memasang halaman web inti (landing / dan dashboard /app).
// Modul index mendaftarkannya lewat init() (module khusus, bukan CRUD biasa).
type PageMountFunc func(a *App, cfg Config)

var pageMount PageMountFunc

// RegisterPages mendaftarkan pemasang halaman web inti.
func RegisterPages(fn PageMountFunc) { pageMount = fn }

// MountPages memasang halaman web inti bila sudah terdaftar.
func (a *App) MountPages(cfg Config) {
	if pageMount != nil {
		pageMount(a, cfg)
	}
}
