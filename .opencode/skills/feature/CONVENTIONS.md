# Konvensi Fitur Gatra Framework

Pendamping `SKILL.md`. Ikuti pola terdekat di codebase; aturan umum tidak
mengharuskan setiap modul punya lapisan/file yang tidak dibutuhkannya (YAGNI).

Pembagian sumber kebenaran agar aturan tidak diduplikasi:

- **Prosedur langkah demi langkah:** `.opencode/skills/feature/SKILL.md`.
- **Standar dan referensi UI/UX:** bagian "Referensi UI/UX: modul Tasks" dan
  "Standar UI/UX dan konsistensi visual" di dokumen ini.
- **Manual modul bilingual:** `.opencode/skills/module-manual/SKILL.md`.
- **Triase dan kontrak spec mayor:** `.opencode/skills/specification/SKILL.md`.

## Referensi pola terdekat

- Backend lengkap (Go): `internal/modules/tasks/` — model, repository, service,
  handler, routes, module, pages, tes.
- Sesi dan cookie: `internal/modules/auth/` — `framework.CurrentUser`, cookie
  sesi, halaman login SSR.
- Frontend CRUD/manage setelah login: `internal/modules/tasks/view/` — source
  domain tetap di modul pemiliknya; shell, router, dan registry dimiliki App.
- Kontribusi ke `/app`: `internal/modules/tasks/view/private-app.tsx`,
  `internal/components/private-app/contract.ts`, dan
  `internal/modules/app/view/app/app.tsx`.
- Halaman publik SSR: template di `view/pages/` hanya bila modul punya
  view/detail publik yang butuh URL tersendiri, crawlability, atau metadata SEO.

Tasks adalah **acuan UI/UX**, bukan cetakan wajib: pelajari pola, state, dan
komponen bersama dari bagian berikut, lalu sesuaikan bentuk tampilan dengan
kebutuhan domain. Arsip, retensi otomatis, dan kanban bukan persyaratan generik.

## Referensi UI/UX: modul Tasks

Bagian ini adalah referensi konkret untuk membangun UI manage yang konsisten.
Baca file yang disebut sebelum merancang atau mengubah UI modul lain.

### Peta file

| Area | File |
|---|---|
| Kontribusi route, fallback, panel manual | `view/private-app.tsx` |
| Route/URL, header actions, orkestrasi data & aksi CRUD | `view/App.tsx` (`TasksApp`, `TasksPage`) |
| Tampilan | `view/components/TaskBoard.tsx`, `TaskList.tsx`, `TaskArchive.tsx` |
| Item & interaksi | `view/components/TaskCard.tsx`, `TaskStatusMenu.tsx`, `AssigneeAvatar.tsx` |
| Composer & detail | `view/components/TaskCreateModal.tsx`, `taskComposerLabels.ts`, `components/markdown-composer/` |
| Subtask & komentar | `view/components/TaskSubtasks.tsx`, `TaskComments.tsx` |
| Pengaturan & manual | `view/components/ArchiveRetentionForm.tsx`, `TaskManual.tsx` |
| Loading & skeleton | `view/components/TaskLoadingPage.tsx`, `TaskLoadingSkeleton.tsx`, `TaskLoadingTransition.tsx` |
| Utilitas | `view/types.ts`, `view/api.ts`, `view/taskDate.ts`, `view/useTaskReorderAnimation.ts` |
| Tes UI | `view/App.test.tsx` dan `view/components/*.test.tsx`; kontrak fallback ada di `internal/modules/app/view/app/private-router.test.tsx` |

### Kontribusi App dan critical path

- `private-app.tsx` mendaftarkan route `"/tasks"`, `mount: "user"`, `menuKey`,
  `loadingFallback` (`TasksRouteLoading` membaca `?view=` untuk memilih skeleton
  yang sesuai), `load` lazy ke `TasksApp`, dan `loadPanel` lazy ke `TaskManual`.
  Panel manual dimuat setelah halaman utama siap (`pageReadyPath === route.path`
  di `app.tsx`) agar dependency Markdown tidak menahan konten utama.
- `TasksApp` menerima `user`, `userLoading`, `onNavigate`, dan `setHeaderActions`
  dari `PrivatePageProps`. Kontrol khusus route (filter Sprint) dipasang ke
  header App lewat `setHeaderActions`; bila tidak tersedia, dirender inline
  bersama pemilih workspace. Jangan membuat shell, header, atau sidebar sendiri.

### Layout, token visual, dan komponen

- **Toolbar satu baris responsif:**
  `mb-4 flex flex-col items-stretch gap-2.5 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between sm:gap-3`.
  Tab tampilan memakai segmented control
  `grid grid-cols-3 ... rounded border border-slate-200 bg-slate-100 p-1 sm:inline-flex dark:border-slate-800 dark:bg-slate-900`,
  tab aktif `bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white`,
  fokus `focus-visible:ring-2 focus-visible:ring-indigo-500`.
- **Surface:** kartu `rounded border border-slate-200 bg-white p-3 shadow-sm hover:shadow-md dark:border-slate-800 dark:bg-slate-950`;
  header grup/kolom `rounded border border-slate-200 bg-slate-100 px-3 py-2 dark:border-slate-800 dark:bg-slate-900`;
  baris arsip dibungkus satu container berborder dengan pemisah
  `border-b border-slate-100 dark:border-slate-800/70`.
- **Kontrol:** pakai `Button` (`primary`/`secondary`/`bare`), `Dropdown`,
  `TextField`, `CloseButton`, `Modal`, `MarkdownComposerModal`, dan
  `MarkdownPreview` dari `internal/components/`. Tinggi kontrol `h-7` untuk
  aksi padat di kartu, `h-8` di header grup, `h-9` di toolbar dan field.
  `AssigneeAvatar` (inisial + gradasi sky→indigo, atau ikon kosong slate) dipakai
  ulang untuk trigger dropdown penanggung jawab.
- **Warna status:** `TASK_STATUS_DOT` di `view/types.ts`
  (`todo` slate-400, `in_progress` amber-500, `done` emerald-500); titik
  `aria-hidden="true"`, label status tetap teks i18n.
- **Tipografi dan teks panjang:** judul kartu `text-sm font-medium leading-5`,
  metadata `text-[11px] leading-4`, deskripsi arsip `line-clamp-2`,
  `min-w-0` + `truncate`/`break-words` pada konten fleksibel. Tanggal
  memakai `<time dateTime>` dengan `Intl.DateTimeFormat(getLang(), ...)` atau
  waktu relatif (`taskDate.ts`, `Intl.RelativeTimeFormat`) yang diperbarui tiap
  60 detik.
- **Responsif:** label sekunder disembunyikan di layar kecil (`hidden sm:inline`,
  `hidden sm:block`) tetapi aksi tetap punya `aria-label`; toolbar dan aksi
  arsip memiliki varian mobile (`MobileArchiveRetentionMenu` berbentuk `•••`),
  dan Board tetap dapat di-scroll horizontal tanpa merusak layout halaman.
- Setiap permukaan, border, teks, dan kontrol punya pasangan `dark:` yang
  tetap terbaca; tidak ada warna, radius, atau shadow custom di luar token ini.

### Navigasi, URL, dan state

- URL kanonis: `/<username>/tasks?view=<board|list|backlog|archive>&workspace=...&q=...&sprint=...`.
  `readTaskRoute` memberi default `view=board`, membuang `sprint` pada
  `archive`/`backlog`, dan menormalkan URL non-kanonis dengan
  `history.replaceState`.
- Perpindahan tampilan/workspace memakai `history.pushState` + `setRoute`;
  pencarian (`q`) dan filter `sprint` memakai `replaceState` agar tidak
  membanjiri riwayat. `popstate` menyinkronkan ulang route dan input pencarian.
  URL lama `/tasks` diarahkan ke `/<username>/tasks` setelah sesi diketahui.
- State yang patut dibagikan/dipulihkan ada di URL; preferensi workspace
  disimpan di `localStorage` (`tasks.workspace`) dengan fallback
  teringat → personal → pertama, dan draft composer dapat dilewatkan lewat
  `sessionStorage` (`tasks:draft`). State collapse grup dan draft lokal tetap
  di React state.
- Workspace yang diminta tidak tersedia menampilkan peringatan
  `role="alert"` (`tasks.workspace.access_denied`) dan jatuh ke fallback;
  kegagalan memuat daftar workspace menampilkan `tasks.workspace.error_load`.

### Tampilan dan konsistensi aksi

- **Board:** wrapper `overflow-x-auto overscroll-x-contain pb-1`, grid
  `grid-flow-col grid-cols-[repeat(var(--group-count),minmax(18rem,20rem))]`
  dengan `role="region"`, `tabIndex={0}`, dan `data-task-group-id`. Kartu dan
  header grup dapat di-seret dengan MIME berbeda (`text/plain` untuk ID task,
  `application/x-gatra-task-group` untuk ID grup); target drop diberi
  `ring-2 ring-indigo-400`. Pindah urutan/status tetap punya tombol keyboard
  (panah ↑/↓ pada kartu, ←/→ pada kolom) dan dropdown status. Tombol
  `+ <tambah task>` hanya pada kolom `todo` dan membuka `TaskCreateModal`.
- **List & Backlog:** grup dapat dicollapse lewat tombol `aria-expanded` /
  `aria-controls` dengan konten `hidden`; default `todo` terbuka, grup lain
  tertutup. Saat pencarian aktif, grup dengan hasil dibuka sementara lewat
  state terpisah (`listSearchCollapsed`) agar tidak menimpa pilihan collapse
  pengguna. Pesan grup kosong disembunyikan saat mencari dan digantikan satu
  pesan `role="status"` bila tidak ada hasil sama sekali (`searchEmpty`).
- **Archive:** daftar only-read dengan `ArchiveActionsMenu` (detail, pulihkan,
  hapus). Menu dirender lewat `createPortal` ke `document.body` agar tidak
  terpotong oleh overflow/stacking, dibuka ke atas bila ruang bawah kurang,
  menutup pada klik luar/Escape, mengarahkan fokus ke `menuitem` pertama,
  navigasi Arrow/Home/End, dan mengembalikan fokus ke trigger. Detail arsip
  dibuka di `Modal` dengan `TaskComments readOnly`. Retensi memakai preset
  (7/14/28 hari) + nilai kustom, dengan kontrol desktop sebaris dan menu
  mobile.
- Aksi domain yang sama (buat, ubah status, tugaskan, edit detail, subtask,
  arsipkan, hapus) tersedia dan berperilaku konsisten di setiap tampilan.

### Composer, subtask, dan komentar

- `TaskCreateModal` dan detail `TaskCard` memakai `MarkdownComposerModal`
  (`layout="task-main"`, `initialPreview`, tab Lihat/Edit) dengan `titleField`,
  dua `TextField` `datetime-local` (`sm:grid-cols-2`), `detailView` berisi
  `MarkdownPreview`, `description` berisi status/penanggung jawab/waktu,
  `afterForm` berisi `TaskSubtasks`, `persistentContent` berisi `TaskComments`,
  serta `attachment`/`uploadAttachment` yang diunggah saat simpan.
  `taskComposerLabels.ts` memusatkan seluruh label i18n composer (toolbar,
  format Markdown, lampiran, preview) agar tidak diduplikasi per modal.
- Simpan dinonaktifkan bila judul kosong atau tidak ada perubahan
  (`detailsUnchanged`) dengan `saveDisabledMessage` yang menjelaskan alasan.
  Setiap tombol aksi memakai `aria-label` yang menyertakan judul task.
- `TaskSubtasks`: relasi induk-anak diturunkan dari `allTasks` (bukan state
  duplikat), metadata `parent` tetap dipakai bila induk diarsipkan, progress
  `done/total` dihitung dari grup `is_done`. Penambahan memakai form ringkas
  satu baris (judul + dropdown assignee); pengubahan detail memakai
  `MarkdownComposerModal` yang sama dengan izin `readOnly` di tab Lihat.
- `TaskComments`: utas dengan balasan yang dapat dibuka/tutup
  (`aria-expanded`, `hidden`, `border-l-2`), batas 2.000 karakter dengan
  penghitung, paginasi `next_cursor`, izin edit (penulis) dan hapus
  (penulis atau owner workspace), error dengan tombol coba lagi, serta mode
  `readOnly` untuk task arsip.

### State loading, skeleton, dan transisi

- `TaskLoadingPage` = `LoadingToolbar` yang meniru tablist + kolom pencarian +
  aksi kanan sesuai `view`, lalu `TaskLoadingSkeleton`; dipakai baik saat
  `userLoading` maupun sebagai `loadingFallback` route (dengan
  `data-route-skeleton="tasks"`).
- `TaskLoadingSkeleton` punya varian per view: `BoardSkeleton` (3 kolom,
  header, 2 kartu, tombol tambah putus-putus di `todo`), `ListSkeleton`
  (3 header grup, 2 kartu hanya di `todo` yang default terbuka),
  `BacklogSkeleton` (satu grup `todo`), dan `ArchiveSkeleton` (3 baris
  `min-h-20` dengan placeholder menu aksi). Skeleton memakai wrapper, border,
  spacing, breakpoint, dan kelas dark yang **sama** dengan konten loaded;
  hanya isi visual diganti blok `bg-slate-200 dark:bg-slate-800`.
- `TaskLoadingTransition` menumpuk skeleton dan konten pada satu sel grid
  (`col-start-1 row-start-1`) sehingga footprint identik. Saat data dimuat
  atau view berganti, konten lama disembunyikan seketika dan skeleton
  langsung tampil; setelah data siap skeleton memudar keluar
  (`FADE_DURATION_MS = 200`, `0` bila `prefers-reduced-motion: reduce`).
- Root halaman memakai `aria-busy={loadingTasks || loadingArchive || busy}`;
  `role="status"` hanya untuk pesan loading/hasil pencarian kosong,
  `role="alert"` untuk error. Kegagalan muat pengaturan arsip tidak
  memblokir daftar arsip.
- Cache data per workspace (`lastFetchedWorkspaceRef`,
  `lastFetchedArchiveWorkspaceRef`): berpindah view dalam workspace yang sama
  tidak memicu refetch; penanda cache ditulis **setelah** request berhasil
  agar tidak terjadi flash konten kosong.

### Animasi dan optimistic update

- `useTaskReorderAnimation` menganimasikan perubahan urutan task/grup dengan
  FLIP (`getBoundingClientRect` + `element.animate`, 220 ms
  `cubic-bezier(0.2, 0, 0, 1)`) berdasarkan `data-task-id` /
  `data-task-group-id`, dan dilewati bila `prefers-reduced-motion: reduce`.
- `moveTask` memperbarui posisi secara optimistis lewat `replaceMovedTask`
  (menormalkan `position` tiap grup), lalu mengganti dengan respons server;
  pada kegagalan, error ditampilkan dan state dikembalikan ke status/posisi
  sebelumnya. `assign` dan `saveTask` mengganti item dengan respons server
  serta menyinkronkan metadata `parent` pada subtask terkait.

## Standar UI/UX dan konsistensi visual

Terapkan standar ini pada semua fitur; lihat bagian Tasks di atas untuk
contoh konkret kelas, komposisi, dan perilaku yang sudah berjalan.

- **Shell yang sudah ada.** Semua UI manage terautentikasi dirender di dalam
  `AppShell` milik App melalui `view/private-app.tsx`. Modul tidak membuat
  `SiteShell`, entry `createRoot`, router, header, sidebar, navigasi mobile,
  pemilih tema/bahasa, atau kontrol akun sendiri. `SiteShell` hanya untuk
  halaman mandiri di luar area manage `/app`.
- **Hierarki halaman.** Tampilkan konteks/judul, tab atau filter, aksi utama
  di dekat area yang dipengaruhinya, lalu konten. Bedakan container dan item
  di dalamnya secara konsisten; jaga alignment, ukuran kontrol, dan jarak
  antar elemen. Atur lebar dan padding responsif tanpa memperkenalkan layout
  global baru.
- **Konsistensi visual.** Salin kelas Tailwind, spacing, ukuran kontrol,
  border, surface, dan status dari modul terdekat (Tasks, Messages, App)
  sebelum membuat gaya baru. Gunakan token warna yang ada (slate, sky,
  indigo, emerald, rose, amber) beserta pasangan `dark:`, border lembut
  (`border-slate-200`/`dark:border-slate-800`,
  `border-slate-300`/`dark:border-slate-700`), radius yang sama, dan font
  aplikasi (Inter). Hindari warna hex/rgb acak, `font-family` custom,
  shadow/border custom, file CSS tambahan, dan kelas arbitrary untuk UI rutin.
  Reuse `Card`, `Button`, `Dropdown`, `Modal`, `TextField`, `Avatar`, dan
  composer bersama; bila butuh variasi, tambahkan variant ke komponen bersama,
  bukan duplikasi markup. Jangan memakai standar visual provider/agent lain.
- **Responsif berdasarkan tugas.** Gunakan grid/kolom saat ruang tersedia;
  pada layar kecil, stack atau sediakan scrolling yang disengaja. Periksa teks
  panjang, toolbar yang membungkus, overflow horizontal, dan target sentuh.
  Breakpoint mengikuti pola `sm:`/`md:`/`lg:` yang sudah ada.
- **Interaksi sesuai kompleksitas.** Modal composer cocok untuk create/edit
  ringkas atau ber-Markdown; form penuh untuk alur panjang; inline form hanya
  untuk input satu baris seperti subtask. Hindari inline-add untuk form
  multi-field/rich text. Aksi yang sama harus tersedia dan konsisten di
  setiap tampilan data. State yang patut dibagikan atau dipulihkan masuk ke
  URL; gunakan History API dan pertahankan Back/Forward.
- **State lengkap dan aksesibel.** Sediakan loading, error, empty, dan loaded
  yang spesifik. Loading memakai `role="status"` dan `aria-busy="true"`,
  error memakai `role="alert"` (dan jangan tertutupi loading state). Kontrol
  interaktif memakai elemen semantik, nama aksesibel, `focus-visible`, urutan
  keyboard yang masuk akal, serta status disabled/busy; tab, menu, dialog, dan
  dropdown mengikuti pola ARIA/keyboard sesuai role. Jangan menjadikan elemen
  non-interaktif satu-satunya cara menjalankan aksi.
- **Skeleton mewakili geometri halaman aktif.** Samakan toolbar dan aksi,
  wrapper, grup/collapse default, ukuran kontrol, kolom, kartu/baris, margin,
  padding, serta breakpoint dan scroll dengan state loaded. Ganti hanya isi
  visual di dalam footprint yang sama; jangan membuka grup yang default-nya
  tertutup atau menghilangkan kontrol yang terlihat pada state awal loaded.
  Bila jumlah data belum diketahui, pakai jumlah representatif yang wajar.
  Route-level fallback dan loading di dalam halaman harus berbagi struktur
  yang sama bila memungkinkan; cek setiap varian view/route, bukan satu
  skeleton generik. Uji transisi loading → loaded pada route, data, dan
  viewport yang sama dengan jaringan diperlambat (bandingkan screenshot atau
  bounding box region utama pada breakpoint sempit dan lebar).
- **Optimistic UI.** Boleh dipakai untuk aksi yang mudah direkonsiliasi
  (mis. reorder), tetapi bila request gagal tampilkan error nyata dan
  pulihkan/rekonsiliasi state dari server. Server tetap sumber data
  otoritatif.
- **Hormati `prefers-reduced-motion`** pada transisi dan animasi reorder.

## Go

- Ikuti Effective Go. Format dengan `gofmt`/`goimports`. Tangani error eksplisit.
- Package memakai komentar pembuka `// Package <nama> — <deskripsi>.`.
- Fungsi/method diberi komentar satu baris dokumentatif.
- Error sentinel dideklarasikan di `service.go` sebagai `var Err... = errors.New(...)`.
- ID memakai `mustID()` (16-byte acak, base64url) seperti modul `tasks`/`auth`.
- Jangan menambah dependensi eksternal tanpa kebutuhan jelas (stdlib-first).

## Frontend / TypeScript

- Pertahankan `strict` (tsconfig). Setiap perubahan `.ts/.tsx` → wajib
  `bun run tsc --noEmit`.
- ESLint aktif untuk `internal/modules/**/*.{ts,tsx}`.
- Semua permintaan API memakai `credentials: "include"` (sesi cookie) dan
  `encodeURIComponent(id)` untuk id di path.
- Pisahkan orkestrasi SPA (API, state, navigasi) dari komponen tampilan:
  turunkan data dan callback lewat props; `view/api.ts` adalah client API
  modul, bukan tempat aturan bisnis/otorisasi.

## i18n

- `locales/id.json` dan `locales/en.json` adalah sumber tunggal wording
  (default `id`; `Supported = ["id", "en"]`). Pakai `t("<prefix>.key")` dari
  `../../../modules/app/view/i18n` (sesuaikan kedalaman path); tidak ada
  string hardcode yang tampak ke pengguna.
- Key error backend umum memakai awalan `err.` (mis. `err.unauthorized`,
  `err.invalid_body`); key error modul memakai `err.<nama>_*`.
- Key teks UI memakai awalan nama modul (mis. `tasks.header`, `tasks.empty`).

## Manual modul bilingual

- Ikuti `.opencode/skills/module-manual/SKILL.md`; konten berada di
  `internal/modules/<nama>/manual/{id,en}/manual.md`.

## SPA manage vs SSR publik

- **Satu SPA privat untuk semua manage CRUD setelah login.** App di
  `internal/modules/app` memiliki entry, shell, router, dan registry. Modul
  menyimpan halaman React, client API TypeScript, tes, dan route/backend
  API-nya sendiri, lalu memasang UI melalui `view/private-app.tsx`. URL
  halaman lama tetap berlaku; modul tidak menghasilkan entry atau shell SPA
  privat mandiri. Entry HTML manage hanya shell/bootstrap; jangan merender
  data CRUD privat di HTML/SSR.
- **SSR selektif** hanya untuk view/detail publik yang butuh crawlability,
  preview saat dibagikan, atau metadata SEO. Render konten utama dan metadata
  penting di server; data sensitif tidak boleh ikut ke HTML, dan markup SSR
  harus konsisten dengan hasil React saat dihidrasi. Jangan menambah SSR hanya
  demi membuat React bisa mount.
- Route manage harus mendukung direct load/refresh. Shell manage tidak
  menampilkan data pengguna sebelum sesi diverifikasi; pengguna tanpa sesi
  diarahkan ke login. API adalah sumber otoritatif: validasi input,
  kepemilikan resource, dan otorisasi dilakukan server-side pada setiap
  operasi; proteksi UI/client-side bukan kontrol akses.
- Ikuti pola `TasksApp` di `internal/modules/tasks/view/App.tsx` untuk
  normalisasi URL kanonis, `popstate`, dan sinkronisasi state navigasi;
  gunakan navigasi browser normal untuk keluar ke modul/halaman lain.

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
- Enkripsi payload opsional: set `CollectionSpec.Encrypted` (atau alias
  `EncryptPayload`/`EncryptedPayload`/`PayloadEncrypted`/`EncryptPayloads`) dan
  gunakan `CollectionSpec.EncryptionKey` atau `collectionstore.New(db, key)` /
  `collectionstore.WithEncryptionKey(key)`. Hanya `payload` yang dienkripsi;
  metadata tetap plaintext dan tetap dapat dicari/diindeks. Pada per-user DB,
  pakai `TenantHandle.Store` agar kunci unik per pengguna berlaku. Jika kunci
  tidak tersedia, write mengembalikan `ErrEncryptionKeyMissing`; kunci salah
  mengembalikan `ErrPayloadDecryption`.
- Rotasi kunci operasional: master key via `scripts/rotate-master-key.sh`
  (`cmd/rotate-master-key`), key per user via `scripts/rotate-user-key.sh`
  (`cmd/rotate-user-key`). Lihat `docs/specs/master-key-rotation/spec.md` dan
  `docs/specs/user-key-rotation/spec.md`.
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

Satu-satunya daftar perintah quality gate; `SKILL.md` merujuk ke bagian ini.

- Setiap perubahan perilaku → tes regresi pada suite terdekat: Go untuk
  backend/API dan SSR publik bila ada, Vitest untuk UI/API client. Jangan
  memaksa `service_test.go` atau tes TS pada modul yang tak punya perilaku di
  lapisan itu. Untuk SPA, cakup route awal/direct load, sinkronisasi URL dan
  Back/Forward, aksi CRUD penting, serta state loading/error/empty yang
  relevan. Untuk skeleton, uji varian view/route dan struktur utama yang
  terlihat (grup/kartu representatif serta toolbar yang sesuai), bukan hanya
  keberadaan `role="status"`.
- Tes harus ditulis DAN dijalankan (exit 0) sebelum menyatakan selesai.
- Iterasi: jalankan tes terfokus yang mencakup perubahan dulu, lalu quality gate:
  - Go: `go test ./internal/modules/<nama>/... -count=1`
  - Frontend: `bun run vitest run internal/modules/<nama>`
  - TypeScript: `bun run tsc --noEmit`
  - Build frontend: `bun run build`; pastikan entry bersama
    `static/js/entry.js` dan lazy chunks kontribusi terbangun. Modul manage
    tidak menghasilkan bundle SPA privat sendiri.
- Sebelum lapor selesai: `make lint` dan `make test`. Untuk change mayor
  (lintas modul, data persisten, auth/otorisasi, alur inti), wajib pula
  `bun run e2e` (`make e2e`); unit test saja tidak cukup. Data terisolasi,
  bukan produksi.
- Saat mengganti nama route, template, key, atau kelas bersama, pakai `rg`
  untuk menemukan semua konsumen (test, skeleton, snapshot).

## E2E (server sungguhan, HTTP API)

E2E memverifikasi alur lintas lapisan dengan server Go yang benar-benar
berjalan, bukan `httptest`; unit test dan Vitest tidak menggantikannya.
Runner kanoniknya satu saja: `scripts/e2e-workspaces-tasks.cjs` (sekaligus
referensi pola untuk skenario lain). Entry point: `bun run e2e` (`package.json`)
atau `make e2e` (`Makefile`).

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

Verifikasi wajib: `bun run e2e` harus exit 0 dan mencetak `"E2E ... OK"`.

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

### Registrasi modul dan rute

- Modul mendaftar via `init()` + `framework.RegisterModule(Register)`.
- Kode modul mengimpor `internal/framework/core` untuk menghindari siklus
  import. Built-in blank imports berada di
  `internal/framework/builtins/modules.go`; `internal/framework` adalah facade
  yang memuat registry tersebut.
- Baca detail rute di `internal/framework/core/router.go`.
- Route path parameter memakai sintaks Go 1.22 `{id}`; baca `r.PathValue("id")`.
- Level akses: `framework.AccessPublic` (tanpa login) / `framework.AccessPrivate` (sesi).
