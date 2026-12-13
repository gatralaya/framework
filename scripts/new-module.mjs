#!/usr/bin/env node
// Generator modul Gatra: membuat skeleton colocation lengkap (Go + React + i18n)
// dan mendaftarkannya ke internal/framework/builtins.
//
// Pakai: bun scripts/new-module.mjs <name>
//    atau: make module name=<name>
import fs from "node:fs";
import path from "node:path";
import { spawnSync } from "node:child_process";

const root = process.cwd();
const raw = (process.argv[2] || "").trim();

function fail(msg) {
  console.error(`new-module: ${msg}`);
  process.exit(1);
}

if (!raw) fail("nama modul wajib. Contoh: bun scripts/new-module.mjs orders");
if (!/^[a-z][a-z0-9_]*$/.test(raw)) {
  fail(`nama modul harus snake_case (huruf kecil/angka/_), dapat: "${raw}"`);
}
const reserved = new Set(["index", "framework", "app", "api", "static"]);
if (reserved.has(raw)) fail(`nama modul "${raw}" dipakai/terlarang`);

const name = raw; // package + folder + route
const parts = name.split("_").filter(Boolean);
const pascal = parts.map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join("");

function singularize(s) {
  if (s.endsWith("ies") && s.length > 3) return s.slice(0, -3) + "y";
  if (s.endsWith("ses") && s.length > 3) return s.slice(0, -2);
  if (s.endsWith("s") && !s.endsWith("ss") && s.length > 3) return s.slice(0, -1);
  return s;
}
const singular = singularize(name);
const singularParts = singular.split("_").filter(Boolean);
const singularPascal = singularParts.map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join("");
const singularCamel = singularPascal.charAt(0).toLowerCase() + singularPascal.slice(1);
const title = parts.map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join(" ");
const singularTitle = singularParts.map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join(" ");

const modDir = path.join(root, "internal/modules", name);
if (fs.existsSync(modDir)) fail(`modul sudah ada: ${modDir}`);

function write(rel, content) {
  const full = path.join(modDir, rel);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content);
}

const goMod = `// Package ${name} menyediakan fitur ${title}.
package ${name}

import (
	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("${name}", Register)
}

// Register memasang rute ${name} dan menjalankan migrasi.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("${name} migrations: " + err.Error())
	}

	service := NewService(repo)
	handler := NewHandler(service)

	framework.RegisterMenu(framework.MenuItem{
		Key:      "${name}",
		Href:     "/${name}",
		LabelKey: "app.menu.${name}",
		DescKey:  "app.dashboard.${name}_desc",
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})
}
`;

const goModel = `// Package ${name} — model data ${title}.
package ${name}

// ${singularPascal} adalah satu entitas ${singularTitle.toLowerCase()}.
type ${singularPascal} struct {
	ID        string \`json:"id"\`
	OwnerID   string \`json:"-"\`
	Title     string \`json:"title"\`
	CreatedAt string \`json:"created_at"\`
	UpdatedAt string \`json:"updated_at"\`
}

// CreateRequest adalah body pembuatan ${singularTitle.toLowerCase()}.
type CreateRequest struct {
	Title string \`json:"title"\`
}

// UpdateRequest adalah body pembaruan (pointer agar partial update).
type UpdateRequest struct {
	Title *string \`json:"title"\`
}
`;

const goRepo = `// Package ${name} — lapisan penyimpanan SQLite.
package ${name}

import (
	"database/sql"
	"errors"
)

// Migrations membuat tabel ${name}.
const Migrations = \`
CREATE TABLE IF NOT EXISTS ${name} (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    title TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_${name}_owner_id ON ${name}(owner_id);
\`

// Repository beroperasi pada database tunggal.
type Repository struct{ db *sql.DB }

// NewRepository membuat repository ${name}.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// RunMigrations menerapkan skema ${name}.
func (r *Repository) RunMigrations() error {
	_, err := r.db.Exec(Migrations)
	return err
}

// Create${singularPascal} menyimpan ${singularTitle.toLowerCase()} baru.
func (r *Repository) Create${singularPascal}(id, ownerID, title, now string) error {
	_, err := r.db.Exec(
		\`INSERT INTO ${name} (id, owner_id, title, created_at, updated_at) VALUES (?, ?, ?, ?, ?)\`,
		id, ownerID, title, now, now,
	)
	return err
}

// List${pascal} mengembalikan semua ${singularTitle.toLowerCase()} milik pengguna.
func (r *Repository) List${pascal}(ownerID string) ([]${singularPascal}, error) {
	rows, err := r.db.Query(
		\`SELECT id, owner_id, title, created_at, updated_at FROM ${name} WHERE owner_id = ? ORDER BY created_at DESC\`,
		ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var items []${singularPascal}
	for rows.Next() {
		var it ${singularPascal}
		if err := rows.Scan(&it.ID, &it.OwnerID, &it.Title, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// Get${singularPascal} mencari ${singularTitle.toLowerCase()} berdasarkan id dan owner.
func (r *Repository) Get${singularPascal}(id, ownerID string) (*${singularPascal}, error) {
	var item ${singularPascal}
	err := r.db.QueryRow(
		\`SELECT id, owner_id, title, created_at, updated_at FROM ${name} WHERE id = ? AND owner_id = ?\`,
		id, ownerID,
	).Scan(&item.ID, &item.OwnerID, &item.Title, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Update${singularPascal} memperbarui ${singularTitle.toLowerCase()} milik pengguna.
func (r *Repository) Update${singularPascal}(id, ownerID, title, now string) error {
	_, err := r.db.Exec(
		\`UPDATE ${name} SET title = ?, updated_at = ? WHERE id = ? AND owner_id = ?\`,
		title, now, id, ownerID,
	)
	return err
}

// Delete${singularPascal} menghapus ${singularTitle.toLowerCase()} milik pengguna.
func (r *Repository) Delete${singularPascal}(id, ownerID string) error {
	_, err := r.db.Exec(\`DELETE FROM ${name} WHERE id = ? AND owner_id = ?\`, id, ownerID)
	return err
}
`;

const goService = `// Package ${name} — logika bisnis ${title}.
package ${name}

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"time"
)

// Service mengkoordinasikan repository ${name}.
type Service struct{ repo *Repository }

// NewService membuat service ${name}.
func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// Now mengembalikan waktu UTC RFC3339 (dapat di-override untuk tes).
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }

var ErrEmptyTitle = errors.New("judul wajib diisi")
var ErrNotFound = errors.New("${singularTitle.toLowerCase()} tidak ditemukan")

// Create${singularPascal} membuat ${singularTitle.toLowerCase()} baru untuk owner.
func (s *Service) Create${singularPascal}(ownerID, title string) (*${singularPascal}, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}
	id := mustID()
	now := Now()
	if err := s.repo.Create${singularPascal}(id, ownerID, title, now); err != nil {
		return nil, err
	}
	return &${singularPascal}{ID: id, OwnerID: ownerID, Title: title, CreatedAt: now, UpdatedAt: now}, nil
}

// List${pascal} mengembalikan ${singularTitle.toLowerCase()} milik owner.
func (s *Service) List${pascal}(ownerID string) ([]${singularPascal}, error) {
	return s.repo.List${pascal}(ownerID)
}

// Update${singularPascal} memperbarui ${singularTitle.toLowerCase()} jika milik owner.
func (s *Service) Update${singularPascal}(id, ownerID string, req UpdateRequest) (*${singularPascal}, error) {
	item, err := s.repo.Get${singularPascal}(id, ownerID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if req.Title == nil {
		return item, nil
	}
	if strings.TrimSpace(*req.Title) == "" {
		return nil, ErrEmptyTitle
	}
	now := Now()
	if err := s.repo.Update${singularPascal}(id, ownerID, *req.Title, now); err != nil {
		return nil, err
	}
	item.Title = *req.Title
	item.UpdatedAt = now
	return item, nil
}

// Delete${singularPascal} menghapus ${singularTitle.toLowerCase()} milik owner.
func (s *Service) Delete${singularPascal}(id, ownerID string) error {
	item, err := s.repo.Get${singularPascal}(id, ownerID)
	if err != nil {
		return err
	}
	if item == nil {
		return ErrNotFound
	}
	return s.repo.Delete${singularPascal}(id, ownerID)
}

func mustID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Printf("peringatan generate ID: %v", err)
	}
	return base64.URLEncoding.EncodeToString(b)
}
`;

const goRoutes = `package ${name}

import "github.com/gatralaya/framework/internal/framework"

// routes mendefinisikan semua rute HTTP modul ${name}.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/${name}", Handler: h.page, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/${name}", Handler: h.list, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/${name}", Handler: h.create, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/${name}/{id}", Handler: h.update, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/${name}/{id}", Handler: h.delete, Access: framework.AccessPrivate},
	}
}
`;

const goHandler = `// Package ${name} — handler HTTP untuk ${title}.
package ${name}

import (
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework"
)

// Handler menangani permintaan ${name}.
type Handler struct {
	service *Service
	tmpl    *template.Template
}

// NewHandler membuat handler ${name}.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service, tmpl: parsePage()}
}

// page menampilkan wrapper halaman ${name}; UI diisi React lewat ${name}.js.
func (h *Handler) page(w http.ResponseWriter, r *http.Request) {
	if _, ok := framework.CurrentUser(r); !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	data, _ := json.Marshal(map[string]any{
		"path":  "/${name}",
		"lang":  lang,
		"menu":  framework.Menu(),
		"brand": framework.Brand(),
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	payload := struct {
		InitialData template.JS
		framework.PageData
	}{
		InitialData: template.JS(data),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.tmpl.ExecuteTemplate(w, "index.gohtml", payload); err != nil {
		log.Printf("render ${name} page: %v", err)
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	items, err := h.service.List${pascal}(userID)
	if err != nil {
		log.Printf("list ${name}: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.${name}_list_failed"))
		return
	}
	if items == nil {
		items = []${singularPascal}{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	item, err := h.service.Create${singularPascal}(userID, req.Title)
	if err != nil {
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.empty_title"))
			return
		}
		log.Printf("create ${name}: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.${name}_create_failed"))
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"item": item})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.${name}_id_required"))
		return
	}
	var req UpdateRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	item, err := h.service.Update${singularPascal}(id, userID, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.${name}_not_found"))
			return
		}
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.empty_title"))
			return
		}
		log.Printf("update ${name}: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.${name}_update_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"item": item})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.${name}_id_required"))
		return
	}
	if err := h.service.Delete${singularPascal}(id, userID); err != nil {
		if errors.Is(err, ErrNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.${name}_not_found"))
			return
		}
		log.Printf("delete ${name}: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.${name}_delete_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeBody(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

func idFromPath(r *http.Request) string {
	if p := r.PathValue("id"); p != "" {
		return p
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for i, part := range parts {
		if part == "${name}" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}
`;

const goPages = `package ${name}

import (
	"embed"
	"html/template"
)

//go:embed view/pages
var pageFS embed.FS

// parsePage mem-parse wrapper HTML (SEO shell) di folder view/pages/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "view/pages/*.gohtml"))
}
`;

const goTest = `package ${name}

import "testing"

func TestCreate${singularPascal}_EmptyTitle(t *testing.T) {
	s := &Service{}
	_, err := s.Create${singularPascal}("u1", "")
	if err == nil {
		t.Fatal("expected error for empty title")
	}
}
`;

const pageGohtml = `<!DOCTYPE html>
<html lang="{{ .Lang }}">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <script>
    (() => {
      const m = document.cookie.match(/(?:^|;\\s*)gatra_theme=(light|dark)/);
      const dark = m
        ? m[1] === "dark"
        : window.matchMedia("(prefers-color-scheme: dark)").matches;
      document.documentElement.classList.toggle("dark", dark);
    })();
  </script>
  <title>{{ .T "${name}.page.title" }}</title>
  <meta name="description" content="{{ .T "${name}.page.meta" }}" />
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
  <link rel="stylesheet" href="/static/css/app.min.css?v={{ .AssetVersion }}" />
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@100..900&display=swap" />
  <script id="initial-data" type="application/json">
    {{ .InitialData }}
  </script>
  <script>
    const rawData = document.getElementById('initial-data').textContent;
    window.__INITIAL_DATA__ = JSON.parse(rawData);
  </script>
</head>
<body>
  <div id="app">
    <div class="h-dvh overflow-hidden bg-slate-50 dark:bg-slate-950">
      <div class="flex h-full flex-col md:grid md:grid-cols-[clamp(240px,22vw,300px)_minmax(0,1fr)_clamp(240px,22vw,300px)] md:grid-rows-[minmax(0,1fr)]">
        <header class="flex h-16 shrink-0 items-center justify-between border-b border-slate-200/70 bg-white/60 px-5 backdrop-blur-md md:hidden dark:border-slate-800/70 dark:bg-slate-950/60">
          <div class="h-8 w-8 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
          <div class="flex items-center gap-2">
            <div class="h-8 w-8 shrink-0 animate-pulse rounded-full bg-slate-200 dark:bg-slate-800"></div>
            <div class="h-8 w-8 shrink-0 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
            <div class="h-8 w-16 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
          </div>
        </header>
        <aside class="flex min-h-0 flex-col border-b border-slate-200/70 md:border-b-0 md:border-r dark:border-slate-800/70">
          <div class="hidden h-16 shrink-0 items-center border-b border-slate-200/70 bg-white/60 px-5 backdrop-blur-md md:flex dark:border-slate-800/70 dark:bg-slate-950/60">
            <div class="h-8 w-8 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
          </div>
          <div class="flex shrink-0 gap-1 overflow-x-auto p-3 md:min-h-0 md:flex-1 md:flex-col md:overflow-y-auto md:p-4">
            <div class="h-9 w-32 shrink-0 animate-pulse rounded-none bg-slate-200 md:w-full dark:bg-slate-800"></div>
            <div class="h-9 w-32 shrink-0 animate-pulse rounded-none bg-slate-200 md:w-full dark:bg-slate-800"></div>
          </div>
        </aside>
        <section class="flex min-h-0 min-w-0 flex-1 flex-col">
          <div class="flex h-16 shrink-0 items-center justify-between gap-2 border-b border-slate-200/70 bg-white/60 px-6 backdrop-blur-md dark:border-slate-800/70 dark:bg-slate-950/60">
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <div class="h-5 w-28 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
            </div>
          </div>
          <main class="min-h-0 flex-1 overflow-y-auto px-6 py-10">
            <div class="mx-auto w-full max-w-xl">
              <div class="mx-auto w-full max-w-md">
                <div role="status" aria-label="{{ .T "auth.form.loading" }}" aria-busy="true" class="animate-pulse">
                  <div class="mb-4 flex items-center justify-between">
                    <div class="h-7 w-28 rounded-none bg-slate-200 dark:bg-slate-800"></div>
                    <div class="h-8 w-16 rounded-none bg-slate-200 dark:bg-slate-800"></div>
                  </div>
                  <div class="mb-4 flex gap-2">
                    <div class="h-10 flex-1 rounded-none bg-slate-200 dark:bg-slate-800"></div>
                    <div class="h-10 w-20 rounded-none bg-slate-200 dark:bg-slate-800"></div>
                  </div>
                  <div class="divide-y divide-slate-200/70 dark:divide-slate-800/70">
                    <div class="py-3"><div class="h-4 w-40 rounded-none bg-slate-200 dark:bg-slate-800"></div></div>
                    <div class="py-3"><div class="h-4 w-32 rounded-none bg-slate-200 dark:bg-slate-800"></div></div>
                  </div>
                </div>
              </div>
            </div>
          </main>
        </section>
        <aside aria-label="Kontrol aplikasi" class="hidden min-h-0 flex-col border-l border-slate-200/70 md:flex dark:border-slate-800/70">
          <div class="flex h-16 shrink-0 items-center justify-end gap-2 border-b border-slate-200/70 bg-white/60 px-4 backdrop-blur-md dark:border-slate-800/70 dark:bg-slate-950/60">
            <div class="h-8 w-8 shrink-0 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
            <div class="h-8 w-16 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
            <div class="h-8 w-8 shrink-0 animate-pulse rounded-full bg-slate-200 dark:bg-slate-800"></div>
          </div>
        </aside>
      </div>
    </div>
  </div>
  <script type="module" src="/static/js/${name}.js?v={{ .AssetVersion }}"></script>
</body>
</html>
`;

const entryTsx = `import { createRoot } from "react-dom/client";
import { ${pascal}Page } from "../App";
import { PageTitle, SiteShell } from "../../../../modules/index/view/shell";
import { t } from "../../../../modules/index/view/i18n";
import { SessionUserMenu } from "../../../../components/user-menu";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

createRoot(rootEl).render(
  <SiteShell
    title={<PageTitle>{t("app.menu.${name}")}</PageTitle>}
    headerTrailing={<SessionUserMenu />}
  >
    <${pascal}Page />
  </SiteShell>,
);
`;

const appTsx = `import { useEffect, useState } from "react";
import { list${pascal}, create${singularPascal}, update${singularPascal}, delete${singularPascal}, type ${singularPascal}Item } from "./api";
import { t } from "../../../modules/index/view/i18n";
import { Card } from "../../../components/card";
import { Button } from "../../../components/button";

type Props = { showHeader?: boolean };

export function ${pascal}Page({ showHeader = true }: Props = {}) {
  const [items, setItems] = useState<${singularPascal}Item[]>([]);
  const [title, setTitle] = useState("");
  const [editingID, setEditingID] = useState("");
  const [editingTitle, setEditingTitle] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [loadingItems, setLoadingItems] = useState(true);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const data = await list${pascal}();
        if (!cancelled) setItems(data.items || []);
      } catch (err: unknown) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : t("${name}.error_load"));
        }
      } finally {
        if (!cancelled) setLoadingItems(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const add = async (e: { preventDefault(): void }) => {
    e.preventDefault();
    const v = title.trim();
    if (!v) return;
    setError("");
    setLoading(true);
    try {
      const data = await create${singularPascal}(v);
      setItems((current) => [data.item, ...current]);
      setTitle("");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("${name}.error_create"));
    } finally {
      setLoading(false);
    }
  };

  const remove = async (id: string) => {
    setError("");
    try {
      setLoading(true);
      await delete${singularPascal}(id);
      setItems((current) => current.filter((i) => i.id !== id));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("${name}.error_delete"));
    } finally {
      setLoading(false);
    }
  };

  const save = async (id: string) => {
    const value = editingTitle.trim();
    if (!value) {
      setError(t("err.empty_title"));
      return;
    }
    setError("");
    setLoading(true);
    try {
      const data = await update${singularPascal}(id, value);
      setItems((current) =>
        current.map((item) => item.id === id ? data.item : item),
      );
      setEditingID("");
      setEditingTitle("");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("${name}.error_update"));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="mx-auto w-full max-w-md">
      {loadingItems ? (
        <div
          role="status"
          aria-label={t("auth.form.loading")}
          aria-busy="true"
          className="animate-pulse"
        >
          <div className="mb-4 flex items-center justify-between">
            {showHeader && <div className="h-7 w-28 rounded-none bg-slate-200 dark:bg-slate-800" />}
            <div className="h-8 w-16 rounded-none bg-slate-200 dark:bg-slate-800" />
          </div>
          <div className="mb-4 flex gap-2">
            <div className="h-10 flex-1 rounded-none bg-slate-200 dark:bg-slate-800" />
            <div className="h-10 w-20 rounded-none bg-slate-200 dark:bg-slate-800" />
          </div>
          <div className="divide-y divide-slate-200/70 dark:divide-slate-800/70">
            <div className="py-3"><div className="h-4 w-40 rounded-none bg-slate-200 dark:bg-slate-800" /></div>
            <div className="py-3"><div className="h-4 w-32 rounded-none bg-slate-200 dark:bg-slate-800" /></div>
          </div>
        </div>
      ) : (
      <Card>
        {showHeader && <h2 className="mb-4 text-lg font-semibold text-slate-900 dark:text-white">{t("${name}.heading")}</h2>}
        {error && <p className="mb-3 border-l-2 border-red-500 px-3 py-2 text-sm text-red-600 dark:text-red-400">{error}</p>}
        <form onSubmit={add} className="mb-4 flex gap-2">
          <input
            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 outline-none focus:border-indigo-500 focus:ring-2 focus:ring-indigo-500/20 dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            placeholder={t("${name}.add_ph")}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
          />
          <Button type="submit" disabled={loading || !title.trim()}>{t("${name}.add")}</Button>
        </form>
        {items.length === 0 ? (
          <p className="text-sm text-slate-500 dark:text-slate-400">{t("${name}.empty")}</p>
        ) : (
          <ul className="divide-y divide-slate-200 dark:divide-slate-800">
            {items.map((it) => (
              <li key={it.id} className="flex items-center justify-between gap-3 py-2">
                {editingID === it.id ? (
                  <>
                    <input
                      className="min-w-0 flex-1 border-b border-slate-300 bg-transparent px-1 py-1 text-sm text-slate-900 outline-none focus:border-indigo-500 dark:border-slate-700 dark:text-white"
                      value={editingTitle}
                      disabled={loading}
                      onChange={(e) => setEditingTitle(e.target.value)}
                      aria-label={t("${name}.edit")}
                    />
                    <button
                      type="button"
                      disabled={loading || !editingTitle.trim()}
                      className="shrink-0 text-xs text-indigo-600 disabled:opacity-50 dark:text-indigo-400"
                      onClick={() => save(it.id)}
                    >
                      {t("${name}.save")}
                    </button>
                    <button
                      type="button"
                      disabled={loading}
                      className="shrink-0 text-xs text-slate-400 disabled:opacity-50"
                      onClick={() => { setEditingID(""); setEditingTitle(""); }}
                    >
                      {t("${name}.cancel")}
                    </button>
                  </>
                ) : (
                  <>
                    <span className="min-w-0 flex-1 truncate text-sm text-slate-800 dark:text-slate-200">{it.title}</span>
                    <button
                      type="button"
                      disabled={loading}
                      className="shrink-0 text-xs text-slate-500 disabled:opacity-50"
                      onClick={() => { setEditingID(it.id); setEditingTitle(it.title); }}
                    >
                      {t("${name}.edit")}
                    </button>
                    <button
                      type="button"
                      disabled={loading}
                      className="shrink-0 text-xs text-slate-400 hover:text-red-600 disabled:opacity-50 dark:hover:text-red-400"
                      onClick={() => remove(it.id)}
                      aria-label={t("${name}.delete_aria", { title: it.title })}
                    >
                      {t("${name}.delete")}
                    </button>
                  </>
                )}
              </li>
            ))}
          </ul>
        )}
      </Card>
      )}
    </div>
  );
}
`;

const apiTs = `// Client API untuk modul ${name}.

export type ${singularPascal}Item = {
  id: string;
  title: string;
  created_at: string;
  updated_at: string;
};

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: { "Content-Type": "application/json" },
    ...init,
    credentials: "include",
  });
  if (res.status === 204) return undefined as T;
  const data: unknown = await res.json().catch(() => ({}));
  if (!res.ok) {
    const message =
      typeof data === "object" &&
      data !== null &&
      "error" in data &&
      typeof data.error === "string"
        ? data.error
        : res.statusText;
    throw new Error(message);
  }
  return data as T;
}

export function list${pascal}() {
  return request<{ items: ${singularPascal}Item[] }>("/api/${name}");
}

export function create${singularPascal}(title: string) {
  return request<{ item: ${singularPascal}Item }>("/api/${name}", {
    method: "POST",
    body: JSON.stringify({ title }),
  });
}

export function update${singularPascal}(id: string, title: string) {
  return request<{ item: ${singularPascal}Item }>(\`/api/${name}/\${encodeURIComponent(id)}\`, {
    method: "PATCH",
    body: JSON.stringify({ title }),
  });
}

export function delete${singularPascal}(id: string) {
  return request<void>(\`/api/${name}/\${encodeURIComponent(id)}\`, { method: "DELETE" });
}
`;

const pkgJson = `{
  "name": "@gatra/${name}",
  "private": true,
  "scripts": {
    "build": "esbuild view/components/entry.tsx --bundle --outfile=../../../static/js/${name}.js --format=esm --jsx=automatic --minify --define:process.env.NODE_ENV=\\\"production\\\""
  }
}
`;

// Tulis file
write("module.go", goMod);
write("model.go", goModel);
write("repository.go", goRepo);
write("service.go", goService);
write("routes.go", goRoutes);
write("handler.go", goHandler);
write("pages.go", goPages);
write("service_test.go", goTest);
write("package.json", pkgJson);
write("view/pages/index.gohtml", pageGohtml);
write("view/components/entry.tsx", entryTsx);
write("view/App.tsx", appTsx);
write("view/api.ts", apiTs);

// i18n
function addI18n(file, entries) {
  const p = path.join(root, file);
  const json = JSON.parse(fs.readFileSync(p, "utf8"));
  for (const [k, v] of Object.entries(entries)) {
    if (!(k in json)) json[k] = v;
  }
  fs.writeFileSync(p, JSON.stringify(json, null, 2) + "\n");
}

addI18n("locales/id.json", {
  [`app.menu.${name}`]: title,
  [`app.dashboard.${name}_desc`]: `Kelola ${title.toLowerCase()} Anda`,
  [`${name}.page.title`]: `${title} — Gatra`,
  [`${name}.page.meta`]: `Halaman ${title.toLowerCase()} di aplikasi Gatra.`,
  [`${name}.heading`]: title,
  [`${name}.add_ph`]: `Tambah ${singularTitle.toLowerCase()}…`,
  [`${name}.add`]: "Tambah",
  [`${name}.edit`]: "Ubah",
  [`${name}.save`]: "Simpan",
  [`${name}.cancel`]: "Batal",
  [`${name}.empty`]: `Belum ada ${singularTitle.toLowerCase()}.`,
  [`${name}.delete`]: "Hapus",
  [`${name}.delete_aria`]: `Hapus ${singularTitle.toLowerCase()} {title}`,
  [`${name}.error_load`]: `Gagal memuat ${title.toLowerCase()}`,
  [`${name}.error_create`]: `Gagal membuat ${singularTitle.toLowerCase()}`,
  [`${name}.error_update`]: `Gagal memperbarui ${singularTitle.toLowerCase()}`,
  [`${name}.error_delete`]: `Gagal menghapus ${singularTitle.toLowerCase()}`,
  [`err.${name}_list_failed`]: `gagal memuat ${title.toLowerCase()}`,
  [`err.${name}_create_failed`]: `gagal membuat ${singularTitle.toLowerCase()}`,
  [`err.${name}_update_failed`]: `gagal memperbarui ${singularTitle.toLowerCase()}`,
  [`err.${name}_delete_failed`]: `gagal menghapus ${singularTitle.toLowerCase()}`,
  [`err.${name}_id_required`]: `id ${singularTitle.toLowerCase()} wajib`,
  [`err.${name}_not_found`]: `${singularTitle} tidak ditemukan`,
});

addI18n("locales/en.json", {
  [`app.menu.${name}`]: title,
  [`app.dashboard.${name}_desc`]: `Manage your ${title.toLowerCase()}`,
  [`${name}.page.title`]: `${title} — Gatra`,
  [`${name}.page.meta`]: `${title} page in the Gatra app.`,
  [`${name}.heading`]: title,
  [`${name}.add_ph`]: `Add a ${singularTitle.toLowerCase()}…`,
  [`${name}.add`]: "Add",
  [`${name}.edit`]: "Edit",
  [`${name}.save`]: "Save",
  [`${name}.cancel`]: "Cancel",
  [`${name}.empty`]: `No ${title.toLowerCase()} yet.`,
  [`${name}.delete`]: "Delete",
  [`${name}.delete_aria`]: `Delete ${singularTitle.toLowerCase()} {title}`,
  [`${name}.error_load`]: `Failed to load ${title.toLowerCase()}`,
  [`${name}.error_create`]: `Failed to create ${singularTitle.toLowerCase()}`,
  [`${name}.error_update`]: `Failed to update ${singularTitle.toLowerCase()}`,
  [`${name}.error_delete`]: `Failed to delete ${singularTitle.toLowerCase()}`,
  [`err.${name}_list_failed`]: `failed to load ${title.toLowerCase()}`,
  [`err.${name}_create_failed`]: `failed to create ${singularTitle.toLowerCase()}`,
  [`err.${name}_update_failed`]: `failed to update ${singularTitle.toLowerCase()}`,
  [`err.${name}_delete_failed`]: `failed to delete ${singularTitle.toLowerCase()}`,
  [`err.${name}_id_required`]: `${singularTitle.toLowerCase()} id is required`,
  [`err.${name}_not_found`]: `${singularTitle} not found`,
});

// Daftarkan import di registry built-in.
const builtinsPath = path.join(root, "internal/framework/builtins/modules.go");
let builtins = fs.readFileSync(builtinsPath, "utf8");
const importLine = `\t_ "github.com/gatralaya/framework/internal/modules/${name}"`;
if (!builtins.includes(importLine)) {
  const idx = builtins.lastIndexOf("\n)\n");
  if (idx === -1) fail("tidak bisa menemukan blok import di builtins/modules.go");
  builtins = builtins.slice(0, idx) + "\n" + importLine + builtins.slice(idx);
  fs.writeFileSync(builtinsPath, builtins);
}

if (fs.existsSync(path.join(root, "package.json")) && fs.existsSync(path.join(root, "bun.lock"))) {
  const lockSync = spawnSync("bun", ["install", "--lockfile-only"], {
    cwd: root,
    stdio: "inherit",
  });
  if (lockSync.status !== 0) {
    fail("modul dibuat, tetapi bun.lock gagal diperbarui");
  }
}

console.log(`✅ Modul "${name}" dibuat di internal/modules/${name}`);
console.log(`   route:  GET /${name}  +  /api/${name} (GET/POST/PATCH/DELETE)`);
console.log(`   next:   make lint && make test`);
