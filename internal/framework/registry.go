// Package framework menyediakan inti aplikasi Gatra: komposisi modul, router, dan server.
package framework

// ModuleFunc adalah fungsi pendaftaran satu modul (migrasi + rute).
type ModuleFunc func(*App)

// modules menyimpan modul sesuai urutan pendaftaran (urutan init package).
// Urutan ini menentukan prioritas rute.
var modules []ModuleFunc

// RegisterModule mendaftarkan modul agar dipasang oleh MountModules.
// Dipanggil dari init() tiap modul sehingga main.go cukup blank import.
func RegisterModule(fn ModuleFunc) {
	modules = append(modules, fn)
}

// MountModules memasang semua modul terdaftar ke aplikasi.
func (a *App) MountModules() {
	for _, fn := range modules {
		fn(a)
	}
}
