# Konvensi Fitur Gatra Framework

Pendamping `SKILL.md`. Ikuti pola terdekat di codebase; aturan umum tidak
mengharuskan setiap modul punya lapisan/file yang tidak dibutuhkannya (YAGNI).

## Referensi pola terdekat

- Modul backend lengkap (Go): `internal/modules/tasks/` — model, repository,
  service, handler, routes, module, pages, service_test.
- Modul backend + sesi: `internal/modules/auth/` — integrasi `framework.CurrentUser`,
  cookie sesi, halaman login SSR.
- Frontend CRUD setelah login: `internal/modules/tasks/view/` —
  `App.tsx`, `api.ts`, `private-app.tsx`, dan komponen; source domain tetap di
  Tasks, sedangkan App mengorkestrasi route dan shell SPA bersama.
- Halaman publik SSR: tambahkan template di `view/pages/` hanya jika modul
  menyediakan view/detail publik yang butuh URL tersendiri, crawlability, atau
  metadata SEO.
- Kontribusi frontend ke `/app`:
  `internal/modules/tasks/view/private-app.tsx`,
  `internal/components/private-app/contract.ts`, dan
  `internal/modules/app/view/app/app.tsx`.

### Tasks sebagai referensi UI lintas modul

Gunakan Tasks untuk mempelajari pola yang sudah berjalan dan komponen bersama,
bukan untuk mewajibkan setiap modul meniru jenis tampilan atau fitur Tasks.

- `internal/modules/tasks/view/App.tsx`: orkestrasi data, loading/error/busy,
  route state, navigasi client-side, dan sinkronisasi URL dengan Back/Forward.
- `components/TaskBoard.tsx`, `TaskList.tsx`, dan `TaskArchive.tsx`: tampilan
  aktif dan arsip, grouping, layout responsif, tab aksesibel, serta view
  opsional. Modul lain hanya menambah Board/List/Archive bila cocok dengan
  domainnya.
- `components/TaskCard.tsx`, `TaskCreateModal.tsx`, dan
  `components/TaskStatusMenu.tsx`: aksi kontekstual, composer modal, edit
  Markdown, serta reuse kontrol bersama.
- `internal/components/dropdown/` dan
  `internal/components/markdown-composer/`: gunakan komponen ini saat
  kebutuhannya cocok; jangan menduplikasi perilaku, aksesibilitas, atau styling.
- `internal/modules/app/view/shell.tsx`: `AppShell` membungkus seluruh halaman
  manage setelah login. Kontribusi modul hanya merender konten domain dan tidak
  boleh membawa shell, header, atau sidebar kedua. `SiteShell` untuk halaman
  mandiri yang bukan bagian dari area manage `/app`.

Arsip Tasks, retensi otomatis, dan tampilan kanban bukan persyaratan generik.
Yang dapat digunakan ulang adalah prinsipnya: status/route yang eksplisit,
state UI yang tersinkron dengan URL bila perlu, kontrol yang konsisten, dan
perilaku CRUD yang sama di semua tampilan.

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
- Pakai `t("<prefix>.key")` dari `../../../modules/app/view/i18n` (sesuaikan kedalaman path)
  — tidak ada string hardcode yang tampak ke pengguna.

## Konsistensi visual FE

- Ikuti pola visual yang sudah ada di modul terdekat, terutama Tasks, Messages,
  dan App. Salin kelas Tailwind, spacing, ukuran kontrol, border, surface, dan
  status yang sudah dipakai sebelum membuat gaya baru.
- Gunakan token warna yang ada (slate, sky, indigo, emerald, rose, amber) dan
  varian dark mode yang sudah berpasangan. Jangan menambah warna hex/rgb acak
  atau tema baru untuk fitur biasa.
- Gunakan border lembut yang sudah dipakai (`border-slate-200`,
  `dark:border-slate-800`, `border-slate-300`, `dark:border-slate-700`) dan
  radius yang sama (`rounded`, `rounded-lg`, `rounded-full`). Jangan membuat
  border/shadow custom baru.
- Gunakan font aplikasi yang sudah ada (Inter melalui kelas global). Jangan
  menambah `font-family` custom atau ukuran font yang tidak konsisten.
- Reuse komponen bersama (`Card`, `Button`, `Dropdown`, `Modal`, `TextField`,
  `Avatar`, composer) sebelum membuat komponen baru. Jika butuh variasi,
  tambahkan variant ke komponen bersama, bukan duplikasi markup.
- Hindari CSS baru, file CSS tambahan, atau kelas arbitrary Tailwind untuk UI
  rutin. Jika perlu style kompleks, gunakan utility classes yang sudah dipakai
  di modul terdekat.
- Responsif mengikuti pola yang ada: `sm:`, `md:`, `lg:` dengan breakpoint yang
  sama. Jangan membuat layout desktop-only tanpa varian mobile.
- Sebelum mengubah UI, baca 2-3 komponen terdekat dan tiru struktur, kelas,
  dan state-nya. Jangan memakai standar visual provider/agent lain.

## Layout dan UX modul

- **Gunakan shell yang sudah ada.** Semua UI manage terautentikasi memakai
  `AppShell` yang disediakan App melalui kontribusi `view/private-app.tsx`.
  Modul tidak membuat `SiteShell`, entry `createRoot`, router, header, sidebar,
  navigasi mobile, pemilih tema/bahasa, atau kontrol akun sendiri. `SiteShell`
  hanya untuk halaman mandiri yang bukan bagian dari manage `/app`.
- **Buat hierarki halaman yang konsisten.** Tampilkan konteks/judul, tab atau
  filter jika ada, aksi utama di dekat area yang dipengaruhinya, lalu konten.
  Atur batas lebar konten dan padding melalui props shell; jangan menetapkan
  layout global baru untuk satu modul.
- **Gunakan surface dan kontrol bersama.** Reuse `Card`, `Button`, dropdown,
  modal, composer, serta token warna/spacing yang ada. Bedakan container dan
  item di dalamnya secara konsisten; jaga border, background, alignment,
  ukuran kontrol, dan jarak antar elemen. Dukung light/dark theme.
- **Responsif berdasarkan tugas pengguna.** Gunakan grid/kolom saat ruang
  tersedia; pada layar kecil, stack atau sediakan scrolling yang disengaja.
  Periksa konten panjang, toolbar yang membungkus, dan lebar tombol/input agar
  tidak overflow atau sulit disentuh.
- **Pilih interaksi sesuai kompleksitas.** Modal seperti composer Tasks cocok
  untuk create/edit yang ringkas atau memiliki Markdown; form penuh lebih tepat
  untuk alur panjang/kompleks. Hindari inline form untuk form multi-field/rich
  text. Aksi yang sama harus tetap tersedia dan konsisten di setiap tampilan
  data.
- **State harus lengkap dan mempertahankan layout.** Sediakan loading, error,
  empty, dan loaded states yang spesifik; gunakan `role="status"` dan
  `aria-busy="true"` untuk loading serta `role="alert"` untuk error. Skeleton
  harus mewakili struktur dan geometri konten loaded, bukan placeholder generik:
  samakan wrapper, toolbar/kontrol, grouping, ukuran kolom/baris/kartu, spacing,
  serta perilaku responsif dan overflow. Pertahankan bagian yang tampak pada
  state loaded awal; jangan membuka semua grup atau meniadakan baris/kontrol
  sehingga halaman meloncat setelah data masuk. Jika jumlah data belum
  diketahui, gunakan jumlah representatif yang wajar. Hindari layout shift
  tanpa menyembunyikan error atau empty state.
- **Aksesibilitas adalah bagian dari layout.** Gunakan elemen semantik, nama
  aksesibel, focus-visible, dan keyboard interaction sesuai role. Tab harus
  punya selected state dan navigasi keyboard yang sesuai; menu, dialog, dan
  dropdown memakai komponen bersama bila tersedia.

## i18n

- `locales/id.json` dan `locales/en.json` adalah sumber tunggal wording.
- Bahasa default `id`; `Supported = ["id", "en"]`.
- Key error backend umum memakai awalan `err.` (mis. `err.unauthorized`,
  `err.invalid_body`). Key error modul memakai `err.<nama>_*`.
- Key teks UI memakai awalan nama modul (mis. `tasks.header`, `tasks.empty`).

## Manual modul bilingual

- Untuk manual bilingual modul, ikuti
  `.opencode/skills/module-manual/SKILL.md`; kontennya berada di
  `internal/modules/<nama>/manual/{id,en}/manual.md`.

## SPA manage vs SSR publik

- **Semua manage CRUD setelah login adalah satu SPA privat.** App di
  `internal/modules/app` memiliki entry, shell, router, dan registry. Setiap
  modul menyimpan halaman React, client API TypeScript, tes, dan route/backend
  API-nya sendiri, lalu memasang UI melalui `view/private-app.tsx`. URL halaman
  lama tetap berlaku, tetapi modul tidak menghasilkan entry atau shell SPA
  privat mandiri.
- Entry HTML manage hanya menjadi shell/bootstrap;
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
- Skeleton harus mencerminkan struktur **dan footprint** halaman yang sedang
  dimuat, bukan placeholder generik. Selaraskan toolbar dan aksi, wrapper,
  jumlah/keadaan grup yang tampak, ukuran kontrol, kolom, kartu/baris, margin,
  padding, serta breakpoint/scroll dengan state loaded. Isi data dapat
  digantikan blok skeleton, tetapi layout luar dan ketinggian elemen utama harus
  tetap sepadan.
- Bila ada route-level fallback dan loading state di dalam halaman, keduanya
  harus memakai struktur/komponen bersama bila memungkinkan. Cek masing-masing
  view/route karena skeleton yang cocok untuk satu varian belum tentu cocok
  untuk varian lain.
- Untuk bug jitter, bandingkan loading dan loaded pada route, data, dan viewport
  yang sama dengan jaringan diperlambat; periksa screenshot atau bounding box
  region utama dan breakpoint sempit/lebar. Tes harus memeriksa varian dan
  struktur skeleton yang relevan, bukan hanya keberadaan `role="status"`.
  Kesesuaian geometri SSR diwajibkan hanya untuk konten SSR yang benar-benar
  dihidrasi, bukan untuk shell SPA.
- Route SPA harus mendukung direct load dan refresh; state yang patut dibagikan
  (mis. pencarian, filter, halaman, atau tab) disimpan di URL bila sesuai.
  Gunakan navigasi client-side untuk perpindahan internal dan pertahankan
  perilaku back/forward browser.
- Ikuti pola `TasksApp` di `internal/modules/tasks/view/App.tsx`: parse route
  awal dari URL, normalisasi URL non-canonical, update URL dengan History API,
  dengarkan `popstate`, dan sinkronkan tab/submenu aktif. Tentukan fallback
  route yang stabil. Hindari full-page reload dalam modul; gunakan navigasi
  browser normal untuk keluar ke modul/halaman lain.
- Pisahkan orkestrasi SPA (API, state, navigasi) dari komponen tampilan.
  Komponen turunan menerima data dan aksi melalui props; `view/api.ts` menjadi
  client API modul, bukan tempat aturan bisnis/otorisasi.
- Shell manage tidak menampilkan data pengguna sebelum sesi diverifikasi.
  Route manage yang gagal autentikasi mengarahkan ke login; seluruh API tetap
  mengembalikan respons unauthorized yang sesuai.
- Bila menggunakan optimistic update, pulihkan state atau rekonsiliasi dari
  respons server saat gagal; tampilkan error nyata. Server tetap sumber data
  otoritatif.
- Untuk halaman publik yang dihidrasi, pastikan markup SSR dan hasil React
  konsisten agar konten tidak bergeser atau berubah setelah JavaScript berjalan.
- Untuk SEO, markup SSR memuat konten utama dan metadata, bukan hanya
  placeholder `#app` yang menunggu bundle client.

## Persistence: `collectionstore` sebagai default

- Untuk fitur baru, gunakan `internal/framework/collectionstore` sebagai API
  penyimpanan default. Jangan menulis DDL/DML SQL langsung di repository modul
  untuk fitur baru.
- Definisikan skema dengan `collectionstore.CollectionSpec`, `Field`, dan
  `IndexSpec`, lalu buat/validasi secara idempoten memakai
  `Store.EnsureCollection`. Record sudah menyediakan `id`, `created_at`, dan
  `updated_at`; jangan membuat ulang field sistem tersebut.
- Gunakan metadata bertipe untuk field yang perlu difilter, diurutkan,
  divalidasi, atau diindeks. Simpan konten fleksibel di payload. Tambahkan
  indeks untuk pola pencarian yang benar-benar dipakai; search hanya dapat
  memfilter field terindeks.
- Repository membungkus `*collectionstore.Store` dan memakai operasi
  `Insert`, `Get`, `Update`, `Delete`, `Search`, atau `WithTransaction` sesuai
  kebutuhan. Periksa API dan batas collection store sebelum mendesain skema
  atau query.
- Koleksi global/control harus menggunakan definisi yang sesuai pada
  `collectionstore.GlobalCollectionSpecs()` atau menambahkan definisi global
  di sana. Koleksi tenant/domain didefinisikan oleh modul yang memilikinya dan
  dibuat saat inisialisasi tenant.
- Jangan menambahkan migrasi SQL untuk fitur baru. Migrasi data lama yang masih
  berada di tabel SQL boleh membaca sumber lama dan menulis target melalui
  collection store; buat migrasi idempoten, verifikasi hasil, dan laporkan
  konflik tanpa membuang data.
- SQL langsung hanya untuk kode internal `collectionstore`,
  migrasi/kompatibilitas terhadap tabel SQL lama, atau kemampuan yang belum
  didukung collection store. Untuk dua kasus terakhir, jelaskan kebutuhan yang
  tidak dapat dipenuhi, batasi SQL pada bagian terkecil, dan minta persetujuan
  bila menambah jalur persistence SQL baru.
- Jangan mencampur SQL langsung dan collection store sebagai dua jalur tulis
  aktif untuk data domain yang sama. Ikuti keputusan storage yang sudah
  disetujui untuk modul tersebut.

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
  - Build frontend: `bun run build`; pastikan entry bersama
    `static/js/entry.js` dan lazy chunks kontribusi terbangun. Modul manage
    tidak menghasilkan bundle SPA privat sendiri.
- Sebelum lapor selesai: `make lint` dan `make test`.
- Untuk change mayor, E2E juga merupakan bagian quality gate; lihat bagian
  "E2E (server sungguhan, HTTP API)" di bawah.
- Saat mengganti nama route, template, key, atau kelas bersama, pakai `rg` untuk
  menemukan semua konsumen (test, skeleton, snapshot).

## E2E (server sungguhan, HTTP API)

E2E memverifikasi alur lintas lapisan dengan server Go yang benar-benar
berjalan, bukan `httptest`. Dipakai untuk perubahan mayor (lintas modul,
data/auth, alur inti, perubahan rute); unit test dan Vitest tidak menggantikan
E2E. Runner kanoniknya satu saja:

- `scripts/e2e-workspaces-tasks.cjs` — alur workspaces + tasks, sekaligus
  referensi pola untuk skenario lain.
- Entry point: `bun run e2e` (`package.json`) atau `make e2e` (`Makefile`).

Cara menjalankan:

```bash
bun run e2e                       # atau: make e2e
E2E_PORT=3213 bun run e2e         # ganti port bila bentrok
GATRA_BIN=/path/ke/gatra bun run e2e  # pakai biner yang sudah dibangun
```

Yang dilakukan runner:

- build `./cmd/gatra` ke direktori sementara (bisa dilewati lewat `GATRA_BIN`);
- menjalankan server dengan `DATABASE_URL` dan `USER_DATABASE_DIR` sementara,
  `GATRA_DEV=1`, `APP_ENV=development`, mailer/scheduler/jobs dimatikan;
- menunggu `/health`, lalu memakai `fetch` Node untuk request HTTP sungguhan;
- membuat dua user melalui OTP dan menyimpan cookie `gatra_session` dari header
  `set-cookie`;
- mematikan server dan menghapus direktori sementara di `finally`, serta keluar
  dengan kode 1 bila ada assertion yang gagal.

Kontrak rute yang sering tertukar:

- API tasks/workspaces hanya ter-mount di `/{username}/api/...`, **bukan**
  `/api/...`. `{username}` adalah email user, biasanya diawali `@`, misalnya
  `/@owner@example.test/api/tasks`. Path `/api/tasks` dan `/api/workspaces`
  sengaja mengembalikan 404.
- Endpoint auth (`/api/auth/otp/request`, `/api/auth/otp/verify`,
  `/api/auth/me`) tetap di root tanpa username.
- `dev_code` pada respons OTP hanya tersedia bila `GATRA_DEV=1`; inilah yang
  dipakai untuk login tanpa SMTP.
- Endpoint task membutuhkan `workspace_id` lewat query atau body. Kecuali:
  `PATCH`/`DELETE /api/tasks/groups/{id}` memakai `?workspace_id=...`, sedangkan
  `POST /api/tasks/groups` memakai field `workspace_id` di body.
- Undangan workspace: `POST /{username}/api/workspaces/{id}/invitations`
  mengembalikan `token` hanya sekali; terima lewat
  `POST /{username}/api/workspace-invitations/{id}/accept` dengan body
  `{ "token": "..." }`.

Menambah skenario:

- Tambahkan langkah di `scripts/e2e-workspaces-tasks.cjs` memakai helper yang
  sudah ada: `call()`, `assert()`, `signIn()`, `step()`. Jangan membuat runner
  baru untuk setiap modul.
- Pakai email unik (mis. `Date.now()`) agar menjalankan ulang tidak bentrok
  dengan data lama.
- Validasi status HTTP **dan** isi JSON, bukan hanya status 200.
- Sertakan kasus negatif: 401 tanpa cookie, 403/404 untuk akses lintas user, dan
  404 setelah resource dihapus.
- Tutup setiap skenario dengan state bersih (hapus resource yang dibuat) agar
  skenario berikutnya tidak terpengaruh.

Verifikasi wajib:

```bash
bun run e2e    # harus exit 0 dan mencetak "E2E ... OK"
```

## Registrasi & rute

### Menu navigasi modul

- Modul yang tampil di navigasi mendaftarkan itemnya sendiri melalui
  `framework.RegisterMenu(framework.MenuItem{...})` di fungsi `Register`.
- `ParentKey` menyatakan hierarki: kosong berarti menu utama; isi dengan `Key`
  menu induk berarti submenu. Jangan membuat daftar menu milik modul lain di
  modul induk.
- Gunakan `AfterKey` untuk mengatur urutan relatif terhadap item lain pada
  tingkat yang sama, termasuk urutan submenu, tanpa bergantung pada urutan
  registrasi modul.
- Gunakan `Children` untuk submenu yang dimiliki langsung oleh modul yang sama
  (mis. variasi tampilan Tasks). Untuk submenu yang berasal dari modul terpisah,
  daftarkan item di modul pemiliknya dan set `ParentKey`.
- `ParentKey` dan `AfterKey` hanya metadata perakitan server; keduanya tidak
  dikirim sebagai field menu ke frontend. Pengecualian menu harus tetap
  menyembunyikan item anak secara rekursif ketika key anak dikecualikan.
- Tambahkan atau perbarui tes struktur dan urutan menu di
  `internal/framework/core/menu_test.go` atau
  `internal/framework/builtins/modules_test.go`.

- Modul mendaftar via `init()` + `framework.RegisterModule(Register)`.
- Kode modul mengimpor `internal/framework/core` untuk menghindari siklus
  import. Built-in blank imports berada di
  `internal/framework/builtins/modules.go`; `internal/framework` adalah facade
  yang memuat registry tersebut.
- Baca detail rute di `internal/framework/core/router.go`.
- Route path parameter memakai sintaks Go 1.22 `{id}`; baca `r.PathValue("id")`.
- Level akses: `framework.AccessPublic` (tanpa login) / `framework.AccessPrivate` (sesi).
