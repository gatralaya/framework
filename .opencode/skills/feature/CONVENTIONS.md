# Konvensi Fitur Gatra Framework

Pendamping `SKILL.md`. Ikuti pola terdekat di codebase; aturan umum tidak
mengharuskan setiap modul punya lapisan/file yang tidak dibutuhkannya (YAGNI).

## Referensi pola terdekat

- Modul backend lengkap (Go): `internal/modules/tasks/` — model, repository,
  service, handler, routes, module, pages, service_test.
- Modul backend + sesi: `internal/modules/auth/` — integrasi `framework.CurrentUser`,
  cookie sesi, halaman login SSR.
- Frontend manage mandiri (SPA, bundle sendiri): `internal/modules/tasks/view/` —
  `App.tsx`, `api.ts`, `components/entry.tsx`; shell dokumen menjadi entry point
  dan data CRUD diambil melalui API.
- Halaman publik SSR: tambahkan template di `view/pages/` hanya jika modul
  menyediakan view/detail publik yang butuh URL tersendiri, crawlability, atau
  metadata SEO.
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

## SPA manage vs SSR publik

- **Manage CRUD adalah SPA privat.** Entry HTML hanya menjadi shell/bootstrap;
  UI list, detail privat, form, filter, pagination, create, update, dan delete
  dirender serta dinavigasikan di client tanpa full-page reload. Jangan merender
  data CRUD privat di HTML/SSR.
- **Gunakan SSR secara selektif** untuk view/detail yang memang publik dan
  perlu crawlability, preview saat dibagikan, atau metadata SEO. Render konten
  utama dan metadata penting di server; data sensitif tidak boleh ikut ke HTML.
  Jangan menambah SSR hanya demi membuat React bisa mount.
- API adalah sumber data otoritatif. Validasi input, kepemilikan resource, dan
  otorisasi dilakukan server-side pada setiap operasi; proteksi UI/client-side
  tidak dianggap sebagai kontrol akses.
- Halaman SPA yang menunggu API menampilkan loading state pada lingkup yang
  tepat, lalu state data/error/empty. Loading state harus accessible (mis.
  `role="status"` dan `aria-busy="true"`) dan tidak menutupi error atau empty state.
- Untuk menghindari layout shift dalam SPA, pertahankan ukuran/layout komponen
  saat loading dan saat data tampil. Kesesuaian geometri SSR diwajibkan hanya
  untuk konten SSR yang benar-benar dihidrasi, bukan untuk shell SPA.
- Route SPA harus mendukung direct load dan refresh; state yang patut dibagikan
  (mis. pencarian, filter, halaman, atau tab) disimpan di URL bila sesuai.
  Gunakan navigasi client-side untuk perpindahan internal dan pertahankan
  perilaku back/forward browser.
- Shell manage tidak menampilkan data pengguna sebelum sesi diverifikasi.
  Route manage yang gagal autentikasi mengarahkan ke login; seluruh API tetap
  mengembalikan respons unauthorized yang sesuai.
- Untuk halaman publik yang dihidrasi, pastikan markup SSR dan hasil React
  konsisten agar konten tidak bergeser atau berubah setelah JavaScript berjalan.
- Untuk SEO, markup SSR memuat konten utama dan metadata, bukan hanya
  placeholder `#app` yang menunggu bundle client.

## SQLite

- Tabel utama selalu punya `id TEXT PRIMARY KEY`, `owner_id TEXT NOT NULL` (bila
  milik pengguna), `created_at TEXT NOT NULL`, `updated_at TEXT NOT NULL`.
- Indekskan kolom pencarian umum (mis. `idx_<nama>_owner_id`).
- Migrasi idempoten memakai `CREATE TABLE IF NOT EXISTS` / `CREATE INDEX IF NOT EXISTS`.
- Jalankan `repo.RunMigrations()` dari `module.go` (panic bila gagal).

## Tes & quality gate

- Setiap perubahan perilaku → tes regresi pada suite terdekat: Go untuk
  backend/API dan SSR publik bila ada, Vitest untuk UI/API client. Jangan
  memaksa `service_test.go` atau tes TS pada modul yang tak punya perilaku di
  lapisan itu.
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
