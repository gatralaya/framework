package framework_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/gatralaya/framework/internal/framework/builtins"
	"github.com/gatralaya/framework/internal/framework/core"
	_ "github.com/gatralaya/framework/internal/modules/app"
	"github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
)

// TestModuleLandingPages memastikan login terbuka untuk tamu dan halaman privat
// mengalihkan tamu ke /login.
func TestModuleLandingPages(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATRA_DEV", "1")
	t.Setenv("MAILER_ENABLED", "false")
	t.Setenv("MAILER_PROVIDER", "log")
	a, err := framework.New(framework.Config{DatabaseURL: filepath.Join(t.TempDir(), "app.db"), JobsEnabled: true, JobsMaxWorkers: 1, JobsPollInterval: time.Millisecond})
	if err != nil {
		t.Fatalf("inisialisasi app: %v", err)
	}
	defer func() { _ = a.DB().Close() }()
	a.MountModules()
	if err := a.StartEnabledModules(context.Background()); err != nil {
		t.Fatalf("start modules: %v", err)
	}
	defer func() { _ = a.StopModules(context.Background()) }()
	a.MountPages(framework.Config{})

	cases := []struct {
		name         string
		path         string
		status       int
		redirectTo   string
		containsBody string
	}{
		{name: "halaman app tanpa sesi", path: "/app", status: http.StatusSeeOther, redirectTo: "/login"},
		{name: "halaman auth tanpa sesi", path: "/auth", status: http.StatusSeeOther, redirectTo: "/login"},
		{name: "halaman login", path: "/login", status: http.StatusOK, containsBody: "min-h-dvh items-center justify-center"},
		{name: "halaman tasks tanpa sesi", path: "/@uji@example.com/tasks", status: http.StatusSeeOther, redirectTo: "/login"},
		{name: "api tasks tanpa sesi", path: "/@uji@example.com/api/tasks", status: http.StatusUnauthorized},
		{name: "api me tanpa sesi", path: "/api/auth/me", status: http.StatusUnauthorized},
	}

	if moduleRegistered("index") {
		t.Run("CTA landing mengarahkan pengunjung ke quickstart dan aplikasi", func(t *testing.T) {
			w := httptest.NewRecorder()
			a.Mux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, harap %d", w.Code, http.StatusOK)
			}
			if got := strings.Count(w.Body.String(), `href="/docs/id/quickstart" class="btn `); got != 2 {
				t.Errorf("jumlah tombol CTA sekunder ke quickstart = %d, harap 2", got)
			}
			if got := strings.Count(w.Body.String(), `href="/app" class="btn btn-primary`); got != 2 {
				t.Errorf("jumlah tombol CTA utama ke aplikasi = %d, harap 2", got)
			}
			if got := strings.Count(w.Body.String(), `href="/app"`); got != 2 {
				t.Errorf("jumlah tautan CTA ke aplikasi = %d, harap 2", got)
			}
			if strings.Contains(w.Body.String(), `href="/auth"`) {
				t.Error("landing masih memiliki tautan langsung ke halaman auth")
			}
		})
	} else {
		t.Run("landing opsional mengarahkan tamu ke login", func(t *testing.T) {
			w := httptest.NewRecorder()
			a.Mux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

			if w.Code != http.StatusSeeOther {
				t.Fatalf("status = %d, harap %d", w.Code, http.StatusSeeOther)
			}
			if got := w.Header().Get("Location"); got != "/login" {
				t.Errorf("Location = %q, harap %q", got, "/login")
			}
		})
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			a.Mux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if w.Code != tc.status {
				t.Fatalf("status = %d, harap %d", w.Code, tc.status)
			}

			if tc.redirectTo != "" {
				if got := w.Header().Get("Location"); got != tc.redirectTo {
					t.Errorf("Location = %q, harap %q", got, tc.redirectTo)
				}
			}
			if tc.containsBody != "" && !strings.Contains(w.Body.String(), tc.containsBody) {
				t.Errorf("body tidak mengandung %q", tc.containsBody)
			}
		})
	}

	t.Run("halaman terlindungi dapat dibuka saat sudah login", func(t *testing.T) {
		if err := auth.NewRepository(a.DB().DB).CreateUserFromStore("uji-id", "uji@example.com"); err != nil {
			t.Fatalf("daftar user: %v", err)
		}
		requestOTP := httptest.NewRequest(http.MethodPost, "/api/auth/otp/request", strings.NewReader(`{"email":"uji@example.com"}`))
		requestOTP.Header.Set("Content-Type", "application/json")
		requestRecorder := httptest.NewRecorder()
		a.Mux().ServeHTTP(requestRecorder, requestOTP)
		if requestRecorder.Code != http.StatusOK && requestRecorder.Code != http.StatusAccepted {
			t.Fatalf("request OTP status = %d, body = %s", requestRecorder.Code, requestRecorder.Body.String())
		}
		var requestBody struct {
			DevCode string `json:"dev_code"`
			JobID   string `json:"job_id"`
		}
		if err := json.Unmarshal(requestRecorder.Body.Bytes(), &requestBody); err != nil {
			t.Fatal(err)
		}
		if requestBody.JobID != "" {
			// polling job sampai selesai untuk mendapatkan dev_code
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				pollReq := httptest.NewRequest(http.MethodGet, "/api/jobs/"+requestBody.JobID, nil)
				pollRec := httptest.NewRecorder()
				a.Mux().ServeHTTP(pollRec, pollReq)
				if pollRec.Code == http.StatusOK {
					var job struct {
						Status string         `json:"status"`
						Result map[string]any `json:"result"`
					}
					_ = json.Unmarshal(pollRec.Body.Bytes(), &job)
					if job.Status == "done" {
						if v, ok := job.Result["dev_code"].(string); ok {
							requestBody.DevCode = v
						}
						break
					}
				}
				time.Sleep(50 * time.Millisecond)
			}
		}

		verifyOTP := httptest.NewRequest(http.MethodPost, "/api/auth/otp/verify", strings.NewReader(
			`{"email":"uji@example.com","code":"`+requestBody.DevCode+`"}`,
		))
		verifyOTP.Header.Set("Content-Type", "application/json")
		verifyRecorder := httptest.NewRecorder()
		a.Mux().ServeHTTP(verifyRecorder, verifyOTP)
		if verifyRecorder.Code != http.StatusOK {
			t.Fatalf("verify OTP status = %d, body = %s", verifyRecorder.Code, verifyRecorder.Body.String())
		}
		cookies := verifyRecorder.Result().Cookies()
		if len(cookies) == 0 || cookies[0].Name != "gatra_session" {
			t.Fatalf("cookie sesi tidak dibuat: %v", cookies)
		}
		for _, path := range []string{"/app", "/@uji@example.com/tasks", "/auth"} {
			t.Run(path, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.AddCookie(cookies[0])
				w := httptest.NewRecorder()
				a.Mux().ServeHTTP(w, req)

				if w.Code != http.StatusOK {
					t.Fatalf("status = %d, harap %d", w.Code, http.StatusOK)
				}
				if path == "/auth" && !strings.Contains(w.Body.String(), "/static/js/auth.js") {
					t.Error("body tidak mengandung bundle auth.js")
				}
			})
		}

	})
}

func moduleRegistered(name string) bool {
	for _, status := range framework.ModuleStatuses() {
		if status.Name == name {
			return true
		}
	}
	return false
}
