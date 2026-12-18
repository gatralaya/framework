# Velocity Sprint — Spesifikasi

**Status:** Approved
**Owner/approver:** Pemilik permintaan
**Approved:** 2026-12-18
**Updated:** 2026-12-18
**Related:** [Wawasan Workspace](../workspace-insights/spec.md), [Burndown / Burnup Chart](../sprint-burndown-burnup/spec.md), [Sprint Management](../workspaces-sprints/spec.md), [model task](../../../internal/modules/tasks/model.go), [model sprint](../../../internal/modules/sprints/model.go), [proyeksi sprint chart](../../../internal/modules/tasks/sprint_burndown_model.go), [service chart sprint](../../../internal/modules/tasks/service.go), [service/route Insights](../../../internal/modules/insights/sprint_chart_service.go), [routes Insights](../../../internal/modules/insights/routes.go), [menu Insights](../../../internal/modules/insights/module.go)

## 1. Problem and context

Workspace sudah memiliki chart burndown/burnup per sprint dan laporan Insights (throughput/waktu siklus workspace), tetapi belum ada metrik **velocity** yang merangkum jumlah pekerjaan selesai per sprint dari waktu ke waktu. Akibatnya tim sulit melihat kapasitas penyelesaian sprint secara konsisten untuk perencanaan sprint berikutnya.

Fakta terverifikasi:
- Sprint berada dalam workspace dan memiliki `start_date`/`end_date` opsional; tidak ada status/lifecycle sprint ([`sprints/model.go`](../../../internal/modules/sprints/model.go), [workspaces-sprints spec](../workspaces-sprints/spec.md)).
- Task punya `workspace_id`, `sprint_id` opsional, status selesai (`is_done`), `archived_at`, `parent_task_id`; task dapat dipindah antar sprint/backlog dan diarsip/hapus ([`tasks/model.go`](../../../internal/modules/tasks/model.go)).
- Proyeksi sprint chart harian sudah menyimpan `completed`/`total_scope`/`remaining` per workspace+sprint+tanggal UTC, idempoten, dan dipakai burndown/burnup ([`tasks/sprint_burndown_model.go`](../../../internal/modules/tasks/sprint_burndown_model.go), [`tasks/service.go`](../../../internal/modules/tasks/service.go), [sprint-burndown-burnup spec](../sprint-burndown-burnup/spec.md)).
- Insights adalah modul mandiri di bawah Tasks dengan child **Overview** dan **Burnup & Burndown**; chart sprint punya endpoint terotorisasi workspace dan UI selector sprint ([`insights/module.go`](../../../internal/modules/insights/module.go), [`insights/routes.go`](../../../internal/modules/insights/routes.go), [`insights/view/private-app.tsx`](../../../internal/modules/insights/view/private-app.tsx)).
- Model task saat ini tidak memiliki story point/estimasi; metrik Insights dan burndown/burnup berbasis jumlah task (subtask dihitung sebagai item tersendiri) ([workspace-insights spec](../workspace-insights/spec.md), [sprint-burndown-burnup spec](../sprint-burndown-burnup/spec.md)).

## 2. Goals and success measures

- Anggota workspace dapat melihat tren velocity (jumlah task selesai) per sprint di workspace untuk membantu memperkirakan kapasitas sprint berikutnya.
- Nilai velocity, satuan, cakupan sprint, dan keterbatasan data historis jelas.

Teramati: anggota membuka **Tasks > Insights > Velocity**, memilih workspace, lalu melihat grafik tren velocity untuk seluruh sprint workspace dengan label/definisi yang dapat dipahami. Belum ada target angka adopsi/performa.

## 3. Scope and non-goals

### In scope
- Laporan/chart velocity per sprint untuk workspace terpilih, sebagai child baru **Velocity** di bawah **Tasks > Insights** (sejajar Overview dan Burnup & Burndown).
- Satuan velocity = **jumlah task record selesai** (termasuk subtask sebagai item tersendiri), konsisten dengan Insights/burndown-burnup.
- Nilai velocity per sprint = nilai `completed` pada hari acuan akhir sprint dari proyeksi sprint chart (D1, D3).
- Menampilkan tren untuk **semua sprint** di workspace terpilih, diurutkan kronologis (D2).
- Otorisasi keanggotaan workspace, state loading/empty/error, lokalisasi id/en, dan aksesibilitas chart/tabel.
- Reuse proyeksi/data sprint chart yang sudah ada; tidak menambah model estimasi/story point.

### Non-goals
- Story point, estimasi jam, commitment, forecast kapasitas, atau velocity berbasis poin.
- Perbandingan/penilaian velocity per individu.
- Mengubah perilaku workflow Tasks/Sprints/Gantt atau lifecycle sprint.
- Backfill historis sebelum proyeksi chart tersedia.
- Export, notifikasi, target velocity, atau pengaturan permanen per pengguna.

## 4. Actors and workflows

### Actor
- **Anggota workspace:** anggota aktif workspace terpilih (termasuk pemilik).

### Main flow
1. Anggota membuka **Tasks > Insights > Velocity**.
2. Sistem menampilkan selector workspace (konteks workspace yang sama dengan modul Insights lain).
3. Sistem memuat daftar semua sprint workspace dan nilai velocity per sprint.
4. Anggota melihat tren velocity per sprint (grafik) beserta nilai per sprint dalam representasi tekstual/tabel.
5. Jika workspace belum punya sprint, atau data historis belum tersedia untuk sprint tertentu, UI menampilkan state/indikator yang jelas (bukan nol palsu).

## 5. Requirements

### Functional requirements

#### FR-01 [Must] Batasi akses ke anggota workspace
Data velocity hanya boleh dikembalikan untuk workspace terpilih setelah sistem memastikan peminta adalah anggota aktif workspace tersebut. Pola otorisasi mengikuti boundary tenant/workspace kanonis yang sudah ada (NFR-01).

#### FR-02 [Must] Cakupan sprint workspace
Laporan mencakup semua sprint milik workspace terpilih. Sprint diurutkan kronologis stabil: `start_date` naik bila ada; sprint tanpa `start_date` memakai `created_at` (tanggal UTC) sebagai kunci urut; tie-breaker `created_at` lalu nama/id untuk stabilitas. Sprint dari workspace lain tidak boleh ikut.

#### FR-03 [Must] Definisi velocity
Satuan velocity adalah **jumlah task record** (termasuk subtask) yang selesai dalam scope sprint (D1). Untuk setiap sprint, `velocity` = nilai `completed` pada **hari acuan sprint**:
- hari acuan = `end_date` sprint bila ada;
- bila `end_date` kosong, hari acuan = tanggal UTC saat ini saat laporan diminta.

Jika `end_date` berada setelah tanggal UTC saat laporan dibuat, velocity belum tersedia sampai hari acuan tiba; sistem tidak boleh mengisi nilai tanggal mendatang dengan snapshot terakhir. UI harus membedakan kondisi ini dari riwayat yang belum tersedia.

Nilai yang tersedia diambil dari proyeksi sprint chart harian (`SprintBurndownDailyProjection`/report chart), sehingga semantik scope/completed mengikuti D5/D5a sprint-burndown-burnup (task selesai yang diarsip tetap completed; task keluar scope saat unassign/delete; restore task selesai tidak menambah scope). Sistem tidak menghitung story point.

#### FR-04 [Must] Ketersediaan data historis per sprint
Jika tanggal acuan belum tiba, atau proyeksi chart sprint belum memiliki riwayat untuk hari acuan (`history_available` false atau titik hari acuan tidak tersedia), nilai velocity harus `null` dan `history_available: false`. UI menampilkan "tanggal acuan belum tiba" untuk tanggal acuan di masa depan dan "riwayat belum tersedia" untuk tanggal yang sudah tiba tetapi belum tercakup riwayat. Nilai `0` hanya digunakan bila riwayat tersedia dan nilai completed pada hari acuan memang nol.

#### FR-05 [Must] Bentuk respons laporan
Endpoint laporan mengembalikan data terotorisasi minimal:
- `workspace_id`
- `unit` = `"tasks"`
- `points`: daftar berurutan per sprint, tiap item berisi `sprint` (`id`, `name`, `start_date`, `end_date`), `reference_date` (`YYYY-MM-DD`), `velocity` (integer|null), `history_available` (boolean), `history_available_from` (RFC3339|null), `projection_updated_at` (RFC3339|null), `projection_delayed` (boolean)
- `generated_at` (RFC3339 UTC)

Respons tidak memuat konten task sensitif di luar kebutuhan agregat.

#### FR-06 [Must] Keadaan UI
UI velocity harus membedakan loading, kosong (workspace belum punya sprint), error, dan sukses. Kegagalan API tidak boleh ditampilkan sebagai chart/nilai nol sukses. Sprint dengan `velocity` null harus terlihat berbeda dari sprint dengan velocity 0.

#### FR-07 [Must] Visualisasi tren dan aksesibilitas
Halaman menampilkan tren velocity sebagai chart (bar/kolom atau garis; implementasi memilih salah satu yang konsisten dengan pola chart existing) dengan sumbu/label yang jelas: sumbu kategori = sprint, sumbu nilai = jumlah task selesai. Chart punya nama/label aksesibel, legenda/keterangan unit, dan representasi tabel tekstual yang memuat semua sprint (nama, periode/tanggal acuan, velocity/status riwayat). Makna tidak bergantung warna saja.

#### FR-08 [Must] Lokalisasi dan penempatan menu
Semua teks user-facing memakai katalog i18n Indonesia dan Inggris. Fitur ditempatkan sebagai **Tasks > Insights > Velocity** (child baru setelah Burnup & Burndown, atau urutan setara yang konsisten di grup Insights; key/label mengikuti konvensi). Tidak ada modul baru; halaman, client API, dan backend tetap dimiliki modul `insights`.

#### FR-09 [Should] Pembaruan data
Velocity dibaca dari proyeksi sprint chart asinkron yang sudah ada. Respons/UI menampilkan `projection_updated_at` per sprint bila tersedia. Backend mengisi `projection_delayed` menjadi `true` bila event terbaru belum diproses (`last_event_changed_at > last_processed_at`) atau metadata freshness tidak tersedia; selain itu nilainya `false`. UI menampilkan indikator "data mungkin tertunda" bila nilainya `true`.

### Quality attributes

#### NFR-01 [Must] Otorisasi dan isolasi tenant
Query dibatasi `workspace_id` tenant kanonis. Non-anggota tidak boleh membaca atau menyimpulkan data sprint/workspace lain.

#### NFR-02 [Must] Kebenaran agregasi
Velocity untuk sprint dengan riwayat tersedia harus sama dengan `completed` pada hari acuan pada report/proyeksi sprint chart untuk sprint yang sama. Perhitungan membaca proyeksi idempoten yang ada; endpoint velocity tidak membuat jalur hitung kedua yang berbeda definisi.

#### NFR-03 [Should] Performa baca
Endpoint membaca seluruh sprint workspace dan proyeksi/snapshot chart yang terindeks per workspace+sprint+tanggal; tidak melakukan full scan event history. Backend harus membaca seluruh halaman daftar sprint secara bertahap bila hasil melebihi batas satu query. UI tidak memerlukan pagination khusus pada MVP.

## 6. Data, interfaces, and constraints

- Batas tenant: `workspaces.WorkspaceID/OwnerIDFromWorkspaceID` + cek keanggotaan aktif.
- Sumber data: daftar sprint workspace (`sprints` repo/service existing) + proyeksi sprint chart (`task_sprint_burndown_*` via `tasks` service/repo existing). Tidak ada collection baru kecuali implementasi membutuhkan cache terbatas yang setara; prefer tanpa storage baru.
- Endpoint baru (nama final saat implementasi, pola konsisten): `GET /{username}/api/insights/velocity?workspace_id=...` (AccessPrivate). Response sesuai FR-05.
- Bucket waktu UTC (`YYYY-MM-DD`) konsisten dengan chart sprint.
- Halaman baru di SPA Insights: route `/insights/velocity` (atau path final konsisten), menu key/label baru di grup Insights.

## 7. Decisions, assumptions, risks, and open questions

### Decisions (confirmed by requester 2026-12-18)
- **D1 (satuan):** Velocity dihitung sebagai **jumlah task/subtask selesai** (count), bukan story point.
- **D2 (tampilan):** Velocity ditampilkan sebagai **tren per sprint** (beberapa/semua sprint dalam workspace).
- **D3 (definisi nilai):** Nilai velocity per sprint = jumlah item selesai pada **akhir sprint** (hari acuan sprint; default `end_date`, atau hari UTC saat ini bila `end_date` kosong), diambil dari proyeksi sprint chart.
- **D4 (cakupan sprint):** Tampilkan **semua sprint** di workspace terpilih.
- **D5 (penempatan):** Child menu baru **Velocity** di bawah **Tasks > Insights**.

### Assumptions
- Sprint tanpa `end_date` dianggap sprint berjalan; velocity-nya adalah completed sampai hari UTC saat ini dan dapat berubah sampai end_date diisi/periode berakhir.
- Urutan kronologis default mengikuti `start_date` lalu `created_at` (sesuai pola daftar sprint existing) agar stabil.
- Tidak ada pagination sprint di UI pada MVP; backend tetap mengembalikan seluruh sprint workspace.

### Risks
- Sprint tanpa end_date menghasilkan velocity "bergerak" yang bisa disalahpahami sebagai nilai final. Mitigasi: tampilkan reference date/periode sprint dan label konteks sprint.
- Sprint dengan `end_date` di masa depan belum mempunyai velocity final. Mitigasi: nilai ditandai belum tersedia sampai tanggal acuan tiba, bukan diisi dengan snapshot terakhir.
- Sprint dengan riwayat proyeksi belum ada (sebelum event chart dicatat) akan tampil "tidak tersedia"; ini benar tapi perlu copy yang jelas.
- Menghitung velocity per sprint dengan memanggil report chart per sprint dapat menjadi N+1 query bila jumlah sprint besar; implementasi perlu membatasi beban baca (batch/indexed read) tanpa mengubah kontrak.

### Open questions
- Tidak ada pertanyaan terbuka material. (Persetujuan spec masih diperlukan sebelum implementasi.)

## 8. Acceptance criteria

### AC-01 (covers FR-01, NFR-01)
Given pengguna bukan anggota workspace, When meminta laporan velocity workspace tersebut, Then sistem menolak dengan error otorisasi/not-found sesuai pola API yang ada dan tidak mengembalikan data velocity.

### AC-02 (covers FR-02, FR-08)
Given workspace memiliki beberapa sprint, When anggota membuka **Tasks > Insights > Velocity** dan memilih workspace, Then UI menampilkan velocity untuk semua sprint workspace tersebut dalam urutan kronologis stabil dan tidak mencampur sprint workspace lain.

### AC-03 (covers FR-03, NFR-02)
Given sprint memiliki riwayat proyeksi chart yang tersedia dan `completed` pada hari acuan sprint bernilai N, When laporan velocity dimuat, Then item sprint tersebut memiliki `velocity = N`, `history_available = true`, `unit = "tasks"`, dan `reference_date` sesuai aturan hari acuan sprint.

### AC-04 (covers FR-03, FR-04)
Given sprint tidak memiliki `end_date`, When laporan velocity dimuat pada tanggal UTC X, Then `reference_date` adalah X dan velocity memakai `completed` pada X (atau null bila riwayat belum tersedia). Given sprint memiliki `end_date` yang sudah tiba, Then `reference_date` adalah `end_date` tersebut. Given `end_date` berada setelah tanggal UTC laporan dibuat, Then velocity null, `history_available = false`, dan UI menampilkan "tanggal acuan belum tiba", bukan nilai snapshot terakhir.

### AC-05 (covers FR-04, FR-06)
Given sprint belum memiliki riwayat proyeksi chart untuk hari acuan, When laporan dimuat, Then item sprint menampilkan status riwayat belum tersedia dan bukan nilai nol palsu. Given request gagal, Then UI menampilkan error dan tidak menampilkan chart/nilai sukses nol.

### AC-06 (covers FR-06, FR-07, NFR-03)
Given laporan velocity berhasil dimuat, When pengguna melihat halaman, Then chart tren menampilkan semua sprint, memiliki label aksesibel/legenda/keterangan unit, dan tabel tekstual menampilkan setiap sprint beserta reference date dan nilai velocity/status riwayat; makna tidak bergantung warna saja.

### AC-07 (covers FR-08)
Given aplikasi dalam bahasa Indonesia atau Inggris, When halaman velocity ditampilkan, Then menu/label/judul/pesan state memakai katalog i18n locale aktif.

### AC-08 (covers FR-09)
Given ada event proyeksi yang belum diproses atau metadata freshness tidak tersedia, When laporan velocity dimuat, Then item sprint terkait memiliki `projection_delayed = true` dan UI menampilkan indikator data mungkin tertunda. Given metadata tersedia dan seluruh event sudah diproses, Then `projection_delayed = false`.

## 9. Task backlog

| ID | Deliverable | Depends on | Covers / Validation |
|---|---|---|---|
| T1 | Persetujuan eksplisit pemilik atas spec Ready for approval | - | Status -> Approved |
| T2 | Kontrak API/service velocity: query seluruh sprint workspace secara bertahap + baca nilai completed hari acuan dari proyeksi chart, auth workspace, ordering, freshness, bentuk respons FR-05 | T1 | FR-01..FR-05, FR-09, NFR-01..NFR-03; service/handler tests |
| T3 | Route/menu SPA Insights untuk child Velocity + client API | T1,T2 | FR-08; route/menu tests |
| T4 | UI chart tren + tabel aksesibel + states/loading/error/i18n id/en + status tanggal acuan mendatang/freshness | T1,T2,T3 | FR-06..FR-09; component tests |
| T5 | Manual modul Insights/bilingual docs update bila surface user-facing berubah | T1,T4 | FR-08; docs check |
| T6 | Quality gate terfokus (`go test` paket terkait, frontend tests/typecheck/lint sesuai area) | T2-T5 | Semua AC terdampak |

## 10. Validation, rollout, and operations

- Validasi minimum: tes Go untuk auth non-anggota, ordering dan kelengkapan sprint (termasuk lebih dari satu halaman hasil), nilai velocity = completed hari acuan, sprint tanpa end_date memakai hari UTC saat ini, end_date mendatang -> null tanpa carry-forward, riwayat tidak tersedia -> null, freshness tertunda/tidak tersedia, dan isolasi workspace. Tes frontend untuk render chart/tabel/states, nilai null vs 0, tanggal acuan mendatang vs riwayat belum tersedia, indikator freshness, i18n key presence/render, dan aksesibilitas dasar.
- Rollout: fitur baca baru; tanpa migrasi storage baru (reuse proyeksi sprint chart). Aman dirilis bersamaan dengan endpoint/UI.
- Operasi: reuse observabilitas/proyeksi sprint chart existing. Tidak ada backfill otomatis; data sebelum proyeksi chart tetap ditandai tidak tersedia.
