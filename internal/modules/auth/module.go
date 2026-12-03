// Package auth menyediakan autentikasi berbasis email dan kata sandi dengan sesi cookie.
package auth

import (
	"net/http"

	"github.com/gatralaya/framework/internal/core/app"
	"github.com/gatralaya/framework/internal/core/middleware"
	"github.com/gatralaya/framework/internal/core/router"
)

func init() {
	app.RegisterModule(Register)
}

// Register memasang rute auth, menjalankan migrasi, dan menghubungkan middleware sesi.
func Register(a *app.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("auth migrations: " + err.Error())
	}

	service := NewService(repo)
	handler := NewHandler(service)

	// Hubungkan middleware.CurrentUser ke resolusi sesi auth.
	middleware.CurrentUser = func(r *http.Request) (string, bool) {
		token := cookieToken(r)
		if token == "" {
			return "", false
		}
		user, err := service.CurrentUserByToken(token)
		if err != nil || user == nil {
			return "", false
		}
		return user.ID, true
	}

	a.RegisterMount(router.Group{
		Prefix: "",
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
