// Package auth menyediakan autentikasi tanpa kata sandi melalui OTP email dan sesi cookie.
package auth

import (
	"net/http"

	"github.com/gatralaya/framework/internal/framework/core"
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

	// Hubungkan resolver sesi ke verifikasi JWT plus keberadaan akun.
	// Cookie valid tetapi akun sudah dihapus tetap dianggap sesi tidak valid.
	framework.ResolveCurrentUser = func(r *http.Request) (string, bool, error) {
		user, err := service.CurrentUserByToken(cookieToken(r))
		if err != nil {
			return "", false, err
		}
		if user == nil || user.ID == "" {
			return "", false, nil
		}
		return user.ID, true, nil
	}
	framework.CurrentUser = func(r *http.Request) (string, bool) {
		userID, ok, err := framework.ResolveCurrentUser(r)
		return userID, ok && err == nil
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
