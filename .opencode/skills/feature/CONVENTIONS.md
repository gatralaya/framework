# Konvensi Fitur Gatra Framework

Pendamping `SKILL.md`. Ikuti pola terdekat di codebase; aturan umum tidak
mengharuskan setiap modul punya lapisan/file yang tidak dibutuhkannya (YAGNI).

## Referensi pola terdekat

- Modul backend lengkap (Go): `internal/modules/tasks/` — model, repository,
  service, handler, routes, module, pages, service_test.
- Modul backend + sesi: `internal/modules/auth/` — integrasi `framework.CurrentUser`,
  cookie sesi, halaman login SSR.
- Frontend mandiri (bundle sendiri): `internal/modules/tasks/view/` —
  `App.tsx`, `api.ts`, `components/entry.tsx`, `pages/index.gohtml`.
- Frontend di dalam workspace `/app`: `internal/modules/auth/view/App.tsx` dan
  `internal/modules/index/view/app/app.tsx` (cara halaman di-embed ke `AppShell` sebagai tab).

## Go

- Ikuti Effective Go. Format dengan `gofmt`/`goimports`. Tangani error eksplisit.
- Package memakai komentar pembuka `// Package <nama> — <deskripsi>.`.
- Fungsi/fungsi method diberi komentar satu baris dokumentatif.
- Error sentinel dideklarasikan di `service.go` sebagai `var Err... = errors.New(...)`.
- ID memakai `mustID()` (16-byte acak, base64url) seperti modul `tasks`/`auth`.
- Jangan menambah dependensi eksternal tanpa kebutuhan jelas (stdlib-first).

## Frontend / TypeScript

- Pertahankan `strict` (tsconfig). Setiap perubahan `.ts/.tsx` → wajib
  `bun run tsc --noEmit`.
- ESLint aktif untuk `internal/modules/**/*.{ts,tsx}`.
- Semua permintaan API memakai `credentials: "include"` (sesi cookie).
- Reuse komponen bersama: `Card` (`.card`), `Button` (variants primary/secondary/bare),
  `Avatar`. Jangan buat ulang perilaku/komponen yang sudah ada.
- Pakai `t("<prefix>.key")` dari `../../../modules/index/view/i18n` (sesuaikan kedalaman path)
  — tidak ada string hardcode yang tampak ke pengguna.

## i18n

- `locales/id.json` dan `locales/en.json` adalah sumber tunggal wording.
- Bahasa default `id`; `Supported = ["id", "en"]`.
- Key error backend umum memakai awalan `err.` (mis. `err.unauthorized`,
  `err.invalid_body`). Key error modul memakai `err.<nama>_*`.
- Key teks UI memakai awalan nama modul (mis. `tasks.header`, `tasks.empty`).

## SSR skeleton vs UI hydrated

- Setiap UI yang menunggu data wajib menampilkan skeleton berbentuk halaman atau
  komponen aktual yang sedang dimuat. Bentuk skeleton harus mencerminkan
  hierarki, elemen utama, ukuran, jarak, dan layout responsif UI final; jangan
  menggantinya dengan spinner atau placeholder generik yang tidak mewakili UI.
- Terapkan skeleton pada lingkup yang sedang menunggu data: skeleton komponen
  untuk pemuatan data komponen, atau skeleton halaman bila seluruh halaman
  belum dapat ditampilkan. Hentikan skeleton setelah data selesai dimuat dan
  tampilkan UI atau pesan error yang sesuai.
- Setiap perubahan UI/UX wajib memeriksa pasangannya di SSR skeleton
  (`view/pages/*.gohtml`) dan React setelah hydrasi. Jangan anggap skeleton
  di luar scope hanya karena file `.tsx` tidak berubah.
- Konten, hierarki, urutan, visibilitas, dan geometri yang terlihat harus
  konsisten antara SSR, skeleton saat menunggu data, dan UI setelah hidrasi;
  pertahankan geometri agar tidak terjadi layout shift.
- Skeleton SSR memakai `#app` dengan placeholder pulse (lihat
  `tasks/view/pages/index.gohtml`) dan memuat
  `<script type="module" src="/static/js/<nama>.js">`.

## SQLite

- Tabel utama selalu punya `id TEXT PRIMARY KEY`, `owner_id TEXT NOT NULL` (bila
  milik pengguna), `created_at TEXT NOT NULL`, `updated_at TEXT NOT NULL`.
- Indekskan kolom pencarian umum (mis. `idx_<nama>_owner_id`).
- Migrasi idempoten memakai `CREATE TABLE IF NOT EXISTS` / `CREATE INDEX IF NOT EXISTS`.
- Jalankan `repo.RunMigrations()` dari `module.go` (panic bila gagal).

## Tes & quality gate

- Setiap perubahan perilaku → tes regresi pada suite terdekat: Go untuk
  backend/SSR, Vitest untuk UI/api. Jangan memaksa `service_test.go` atau tes TS
  pada modul yang tak punya perilaku di lapisan itu.
- Tes harus ditulis DAN dijalankan (exit 0) sebelum menyatakan selesai.
- Major change (lintas modul, data persisten, auth/otorisasi, alur inti) → wajib
  tes integrasi + E2E; unit test saja tidak cukup. Data terisolasi, bukan produksi.
- Iterasi: jalankan tes terfokus yang mencakup perubahan dulu, lalu quality gate:
  - Go: `go test ./internal/modules/<nama>/... -count=1`
  - Frontend: `bun run vitest run internal/modules/<nama>`
  - TypeScript: `bun run tsc --noEmit`
  - Build frontend modul: `bun run --cwd internal/modules/<nama> build`, pastikan
    `static/js/<nama>.js` dihasilkan.
- Sebelum lapor selesai: `make lint` dan `make test`.
- Saat mengganti nama route, template, key, atau kelas bersama, pakai `rg` untuk
  menemukan semua konsumen (test, skeleton, snapshot).

## Registrasi & rute

- Modul mendaftar via `init()` + `framework.RegisterModule(Register)`.
- Blank import ditambah di `cmd/gatra/main.go`; urutan import = prioritas rute.
- Route path parameter memakai sintaks Go 1.22 `{id}`; baca `r.PathValue("id")`.
- Level akses: `framework.AccessPublic` (tanpa login) / `framework.AccessPrivate` (sesi).
  Baca detail di `internal/framework/router.go`.
