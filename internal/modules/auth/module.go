// Package auth menyediakan autentikasi tanpa kata sandi melalui OTP email dan sesi cookie.
package auth

import (
	"net/http"

	"github.com/gatralaya/framework/internal/framework"
)

func init() {
	framework.RegisterModuleNamed("auth", Register)
}

// Register memasang rute auth, menjalankan migrasi, dan menghubungkan middleware sesi.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("auth migrations: " + err.Error())
	}

	service := NewService(repo, a.Config().SessionSecret)
	service.SetTenantDatabaseResolver(a.TenantDatabases())
	handler := NewHandler(service)

	// Hubungkan framework.CurrentUser ke verifikasi JWT plus keberadaan akun.
	// Cookie dengan signature/exp valid tetapi akun sudah dihapus tetap dianggap invalid.
	framework.CurrentUser = func(r *http.Request) (string, bool) {
		user, err := service.CurrentUserByToken(cookieToken(r))
		if err != nil || user == nil || user.ID == "" {
			return "", false
		}
		return user.ID, true
	}

	// Daftarkan fitur ke navigasi /app (otomatis dari nama modul).
	framework.RegisterMenu(framework.MenuItem{
		Key:      "auth",
		Href:     "/auth",
		LabelKey: "app.menu.auth",
		DescKey:  "app.dashboard.auth_desc",
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})
	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})
}

func cookieToken(r *http.Request) string {
	c, err := r.Cookie("gatra_session")
	if err != nil {
		return ""
	}
	return c.Value
}
