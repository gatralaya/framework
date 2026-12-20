package framework

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoadAndTranslate(t *testing.T) {
	if err := Load("../../../locales"); err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := T("id", "landing.title"); got != "Gatralaya — Manajemen Proyek & Tugas dalam Satu Workspace" {
		t.Errorf("id landing.title = %q", got)
	}
	if got := T("en", "landing.title"); got != "Gatralaya — Project & Task Management Workspace" {
		t.Errorf("en landing.title = %q", got)
	}
	if got := T("id", "docs.brand"); got != "Gatra Framework" {
		t.Errorf("id docs.brand = %q", got)
	}
	if got := T("en", "docs.brand"); got != "Gatra Framework" {
		t.Errorf("en docs.brand = %q", got)
	}
	if got := T("id", "docs.page.title"); got != "Gatra Framework — Dokumentasi" {
		t.Errorf("id docs.page.title = %q", got)
	}
	if got := T("en", "docs.page.title"); got != "Gatra Framework — Documentation" {
		t.Errorf("en docs.page.title = %q", got)
	}
	if got := T("id", "insights.page.title"); got != "Wawasan Produktivitas Workspace — Gatra Framework" {
		t.Errorf("id insights.page.title = %q", got)
	}
	if got := T("en", "insights.page.title"); got != "Workspace Productivity Insights — Gatra Framework" {
		t.Errorf("en insights.page.title = %q", got)
	}
	if got := T("id", "insights.page.meta"); got != "Pantau task aktif, throughput tim, task selesai, dan lama pengerjaan dalam laporan Wawasan Workspace Gatra." {
		t.Errorf("id insights.page.meta = %q", got)
	}
	if got := T("en", "insights.page.meta"); got != "Track active tasks, team throughput, completed work, and cycle time in Gatra workspace reports." {
		t.Errorf("en insights.page.meta = %q", got)
	}
	if got := T("id", "app.menu.usage"); got != "Penggunaan" {
		t.Errorf("id app.menu.usage = %q", got)
	}
	if got := T("en", "app.menu.usage"); got != "Usage" {
		t.Errorf("en app.menu.usage = %q", got)
	}
	if got := T("id", "app.menu.sprint-completion"); got != "Penyelesaian Sprint" {
		t.Errorf("id app.menu.sprint-completion = %q", got)
	}
	if got := T("en", "app.menu.sprint-completion"); got != "Sprint Completion" {
		t.Errorf("en app.menu.sprint-completion = %q", got)
	}
	if got := T("id", "app.menu.insights-sprint-completion"); got != "Penyelesaian Sprint" {
		t.Errorf("id app.menu.insights-sprint-completion = %q", got)
	}
	if got := T("en", "app.menu.insights-sprint-completion"); got != "Sprint Completion" {
		t.Errorf("en app.menu.insights-sprint-completion = %q", got)
	}
	if got := T("id", "landing.cta.title"); got != "Kelola Proyek dan Bisnis dalam Satu Platform" {
		t.Errorf("id landing.cta.title = %q", got)
	}
	if got := T("en", "landing.cta.title"); got != "Manage your business in one platform" {
		t.Errorf("en landing.cta.title = %q", got)
	}
	// Key yang belum ada → key itu sendiri (bukan kosong).
	if got := T("id", "missing.key"); got != "missing.key" {
		t.Errorf("missing key = %q", got)
	}
	// Bahasa tak dikenal → jatuh ke default.
	if got := T("xx", "landing.cta.title"); got != "Kelola Proyek dan Bisnis dalam Satu Platform" {
		t.Errorf("unknown lang = %q", got)
	}
}

func TestPageData(t *testing.T) {
	if err := Load("../../../locales"); err != nil {
		t.Fatalf("load: %v", err)
	}
	d := PageData{Lang: "en"}
	if got := d.T("app.tab_tasks"); got != "Tasks" {
		t.Errorf("PageData.T = %q", got)
	}
	if got := d.AppVersion(); got != "dev" {
		t.Errorf("PageData.AppVersion = %q, want dev", got)
	}
}

func TestResolve(t *testing.T) {
	if err := Load("../../../locales"); err != nil {
		t.Fatalf("load: %v", err)
	}
	// Tanpa cookie → default.
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := Resolve(r); got != DefaultLang {
		t.Errorf("tanpa cookie = %q, want %q", got, DefaultLang)
	}
	// Cookie valid → dipakai.
	r = httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: CookieName, Value: "en"})
	if got := Resolve(r); got != "en" {
		t.Errorf("cookie en = %q", got)
	}
	// Cookie tak dikenal → default.
	r = httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: CookieName, Value: "fr"})
	if got := Resolve(r); got != DefaultLang {
		t.Errorf("cookie fr = %q", got)
	}
}

func TestSetCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	SetCookie(rec, "en")
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].Name != CookieName || c[0].Value != "en" {
		t.Errorf("cookie = %+v", c)
	}
	// Bahasa tak didukung → tidak ada cookie.
	rec = httptest.NewRecorder()
	SetCookie(rec, "fr")
	if got := rec.Result().Cookies(); len(got) != 0 {
		t.Errorf("cookie fr = %+v", got)
	}
}
