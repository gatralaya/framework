# Burndown / Burnup Chart — Spesifikasi

**Status:** Approved
**Pemilik/approver:** Pemilik permintaan (revisi disetujui eksplisit 2026-12-17)
**Diperbarui:** 2026-12-17 (D1-D11 diputuskan)
**Terkait:** [Wawasan Workspace](../workspace-insights/spec.md), [Sprint Management](../workspaces-sprints/spec.md), [model task](../../../internal/modules/tasks/model.go), [model sprint](../../../internal/modules/sprints/model.go), [service/proyeksi status task](../../../internal/modules/tasks/service.go), [proyeksi status harian](../../../internal/modules/tasks/status_projection.go), [halaman Insights](../../../internal/modules/insights/view/App.tsx)

## 1. Masalah dan konteks

Anggota workspace dapat melihat snapshot status dan tren throughput/waktu siklus
di Wawasan Workspace, serta mengelola sprint dan task di modul Sprints/Tasks.
Namun belum ada visualisasi harian yang menunjukkan **sisa pekerjaan** dan
**perubahan scope** dalam satu sprint. Akibatnya, saat daily standup tim sulit
melihat cepat apakah pekerjaan tersisa mengecil sesuai harapan, apakah scope
bertambah/berkurang, dan apakah penyelesaian mengikuti total pekerjaan.

Fakta terverifikasi (referensi repo):

- Sprint berada dalam workspace, punya nama serta tanggal mulai/selesai opsional,
  dan tidak punya lifecycle/status ([`sprints/model.go`](../../../internal/modules/sprints/model.go),
  [workspaces-sprints spec](../workspaces-sprints/spec.md)).
- Task punya `workspace_id`, `sprint_id` opsional, status workflow, `is_done`
  dari grup, `archived_at`, `parent_task_id`, serta cap waktu saat ini; task
  bisa dipindah antar sprint/backlog ([`tasks/model.go`](../../../internal/modules/tasks/model.go),
  [`sprints/service.go`](../../../internal/modules/sprints/service.go)).
- Insights saat ini agregat workspace (snapshot + throughput/cycle) berbasis
  proyeksi status async; throughput harian memakai bucket tanggal UTC dan
  ditampilkan sebagai grafik garis ([`tasks/service.go`](../../../internal/modules/tasks/service.go),
  [`tasks/status_projection.go`](../../../internal/modules/tasks/status_projection.go),
  [`insights/view/App.tsx`](../../../internal/modules/insights/view/App.tsx)).
- Insights terdaftar sebagai menu dengan `ParentKey: "tasks"`
  ([`insights/module.go`](../../../internal/modules/insights/module.go)).
  Atas revisi pemilik permintaan (2026-12-17), **Metrics dihapus**; Insights
  menjadi grup dengan dua child: **Overview** (halaman Insights yang sudah ada)
  dan **Burnup & Burndown** (satu halaman bertab).
- Perubahan status task mencatat event outbox; data historis sebelum pencatatan
  event tidak dapat direkonstruksi andal ([workspace-insights spec](../workspace-insights/spec.md)).

## 2. Tujuan dan ukuran keberhasilan

- Anggota workspace dapat melihat chart burndown dan/atau burnup per sprint untuk
  memahami sisa pekerjaan dan perubahan scope harian pada daily standup.
- Chart membedakan pekerjaan selesai dari total scope, serta menunjukkan kapan
  scope bertambah/berkurang.
- Definisi metrik, satuan, batas tanggal, dan ketersediaan data historis jelas.

Keberhasilan dapat diamati: anggota membuka **Tasks > Insights > Burnup &
Burndown**, memilih tab chart, workspace, dan sprint, lalu melihat chart harian
yang benar untuk sisa pekerjaan/scope/penyelesaian dengan label dan kondisi
kosong/error yang dapat dipahami. Halaman Insights yang sudah ada tetap tersedia
melalui child **Overview**. Belum ada target angka adopsi/performa.

## 3. Scope dan non-goals

### Dalam scope

- Chart burndown dan burnup berbasis sprint untuk workspace yang dipilih,
  ditempatkan sebagai child **Burnup & Burndown** pada grup **Insights** di
  bawah **Tasks**. Grup Insights juga mempertahankan halaman saat ini melalui
  child **Overview**. Tidak ada menu Metrics (revisi pemilik permintaan,
  2026-12-17).
- Seri harian untuk sisa pekerjaan (burndown) dan/atau selesai vs total scope
  (burnup), dengan satuan **jumlah task** (termasuk subtask sebagai item
  tersendiri, konsisten dengan Insights).
- Periode chart mengikuti rentang sprint yang dipilih (default) dengan aturan
  tanggal yang eksplisit (D4/D8, FR-06).
- Agregasi/proyeksi data harian yang diperlukan agar pembacaan laporan tidak
  memindai seluruh riwayat event secara sinkron.
- Penjelasan definisi, cakupan data, empty/loading/error, serta lokalisasi id/en.
- Otorisasi keanggotaan workspace pada endpoint/data.

### Non-goals

- Story point, estimasi jam, kapasitas, velocity, atau forecast/commitment.
- Penilaian performa individu.
- Mengubah perilaku workflow Tasks/Sprints/Gantt selain kebutuhan baca/tampil chart.
- Backfill historis sebelum pencatatan data chart tersedia (kecuali diputuskan lain).
- Notifikasi, export, atau pengaturan chart permanen per pengguna.

## 4. Aktor dan alur

### Aktor

- **Anggota workspace:** anggota aktif workspace terpilih (termasuk pemilik).

### Alur utama

1. Anggota membuka menu **Tasks > Insights > Burnup & Burndown**. Halaman
   Insights yang sudah ada dibuka melalui **Tasks > Insights > Overview**.
2. Halaman chart membuka tab **Burndown** secara default; anggota dapat memilih tab
   **Burnup**.
3. Anggota memilih workspace (konteks workspace yang sama dengan modul terkait)
   dan sprint yang memiliki data relevan.
4. Sistem menampilkan chart aktif untuk rentang tanggal sprint.
5. Anggota membaca sisa pekerjaan, jumlah selesai, dan total scope per hari; saat
   scope berubah, garis total scope/burnup mencerminkan perubahan itu.
6. Jika data historis belum cukup, tampilan menjelaskan keterbatasan data.

## 5. Persyaratan

### Persyaratan fungsional

#### FR-01 [Must] Batasi akses ke anggota workspace

Data chart hanya boleh dikembalikan untuk workspace yang dipilih dan setelah
sistem memastikan peminta adalah anggota aktif workspace tersebut. Pola otorisasi
mengikuti boundary tenant/workspace yang sudah ada (NFR-01).

#### FR-02 [Must] Pilih sprint dalam workspace

UI harus menyediakan pemilih sprint dari sprint workspace terpilih. Hanya sprint
milik workspace tersebut yang boleh dipilih/dikueri. Jika workspace belum punya
sprint, UI menampilkan state kosong yang jelas.

#### FR-03 [Must] Definisi item pekerjaan chart

Satuan chart adalah **jumlah task record** (termasuk subtask) yang terkait dengan
sprint terpilih (D6). Task non-sprint tidak masuk hitungan. Task yang dihapus
keluar dari scope pada hari penghapusan (D5). Task hanya dapat diarsipkan pada
sistem saat ini ketika statusnya sudah selesai (D5a). Arsip task selesai tetap
dipertahankan dalam `completed` dan `total_scope`. Karena task belum selesai
tidak dapat diarsipkan oleh alur existing, tidak ada state semacam itu yang
perlu diproyeksikan.

Restore task selesai mengembalikan task ke status selesai dan tetap menjaga
scope sprint yang sebelumnya dimilikinya; restore tidak mengubah
`total_scope` dan tidak mengubah `completed` pada tanggal pemulihan.

#### FR-04 [Must] Seri harian burndown

Untuk setiap hari dalam periode chart, sistem harus menyediakan nilai
`remaining` = jumlah item dalam scope sprint yang belum selesai pada akhir hari
bucket UTC tersebut. Seri harus berurutan per tanggal (`YYYY-MM-DD` UTC),
lengkap untuk seluruh periode chart, dan menyertakan nilai 0 bila memang nol.
Pada hari sebelum batas historis yang tersedia, nilai metrik boleh `null`
sesuai FR-07; null bukan nol dan tidak boleh ditafsirkan sebagai kesuksesan.

#### FR-05 [Must] Seri harian burnup dan perubahan scope

Untuk setiap hari dalam periode chart, sistem harus menyediakan:
- `completed` = jumlah item scope sprint yang selesai dan masih termasuk scope
  pada akhir hari bucket UTC.
- `total_scope` = jumlah total item yang termasuk scope sprint pada akhir hari
  bucket UTC.

Perubahan `total_scope` antar hari merepresentasikan perubahan scope: item masuk
saat assigned/berada di sprint, keluar saat unassigned/deleted dari sprint.
Task selesai yang diarsip tetap dalam scope dan completed (D5/D5a). Restore task
selesai tidak mengubah scope atau jumlah selesai. UI harus menampilkan perubahan
scope ini secara visual (garis total scope burnup) dan label/legenda yang dapat
dipahami.

#### FR-06 [Must] Periode chart

Periode default adalah rentang tanggal sprint:
- start = `start_date` sprint jika ada; jika tidak ada, gunakan `created_at`
  sprint (tanggal UTC) (D4).
- end = `end_date` sprint jika ada; jika tidak ada, gunakan hari UTC saat ini.

Sistem harus menolak rentang tidak valid dan membatasi rentang maksimum
**366 hari** inklusif (D8) dengan error yang jelas. Override periode bersifat
opsional pada API; untuk MVP UI memakai rentang default sprint tanpa kontrol
periode kustom agar tidak membuka kontrak tampilan di luar backlog D2/D4.

#### FR-07 [Must] Ketersediaan data historis

Chart hanya menampilkan data sejak pencatatan/proyeksi chart tersedia. Jika
riwayat belum tersedia untuk sprint/periode, UI menampilkan pesan “riwayat belum
tersedia” (bukan nol palsu). Jika riwayat tersedia tetapi nilainya nol, tampilkan
nilai nol yang sah.

Response wajib membedakan `history_available=false` pada rentang tidak tercakup
dari titik yang tersedia bernilai nol. Untuk cakupan historis parsial, setiap
titik sebelum `history_available_from` memakai nilai metrik `null` dan tidak boleh
ditafsirkan sebagai nol. Setelah batas tersebut, titik harus memiliki angka
lengkap atau nol sah.

#### FR-08 [Must] Keadaan UI

UI harus membedakan loading, kosong (tidak ada sprint/tidak ada data), error,
dan sukses. Kegagalan API tidak boleh ditampilkan sebagai chart nol sukses.
Satu halaman menyediakan tab aksesibel **Burndown** dan **Burnup**, dengan
Burndown sebagai tab awal. Chart aktif harus punya judul/label aksesibel,
legenda teks, dan representasi data tekstual/tabel yang setara untuk teknologi
bantu; makna tidak bergantung warna saja.

#### FR-09 [Must] Lokalisasi dan penempatan menu

Semua teks user-facing memakai katalog i18n Indonesia dan Inggris. Fitur ini
harus ditampilkan dengan hirarki **Tasks > Insights > Overview, Burnup &
Burndown**. Insights menjadi grup di bawah Tasks, dengan dua child berurutan:
**Overview** untuk halaman Insights yang sudah ada, lalu **Burnup & Burndown**
untuk chart sprint. Menu Metrics tidak dibuat. Halaman chart menyediakan tab Burndown dan
Burnup, dengan Burndown aktif secara default; hanya ada satu route halaman dan
tab tidak membuat route terpisah. Implementasi tidak membuat modul baru;
halaman, client API, dan backend chart tetap dimiliki modul `insights`.
Key/route teknis mengikuti konvensi modul. Perubahan hirarki dan label menu
adalah keputusan pemilik permintaan (2026-12-17).

#### FR-10 [Should] Pembaruan data

Data chart diperbarui secara asinkron setelah perubahan task/sprint yang
relevan (status, assignment sprint, arsip, hapus). Respons menyertakan waktu
pembaruan proyeksi terakhir (`projection_updated_at` atau ekuivalen) bila
tersedia. UI menampilkan indikator “data mungkin tertunda” jika `projection_updated_at`
tidak tersedia, atau jika freshness proyeksi menunjukkan event perubahan terakhir
belum diproses (`last_event_changed_at > last_processed_at`). Tidak ada
penambahan ambang durasi ad hoc pada MVP.

### Atribut kualitas

#### NFR-01 [Must] Otorisasi dan isolasi tenant

Query/proyeksi chart dibatasi `workspace_id` tenant kanonis. Non-anggota tidak
boleh membaca atau menyimpulkan data sprint/workspace lain.

#### NFR-02 [Must] Kebenaran agregasi

Perhitungan harian harus idempoten terhadap retry/delivery ulang event.
Untuk definisi scope D5/D5a, pada setiap hari bucket `completed <= total_scope`
dan `remaining == total_scope - completed` (divalidasi oleh tes).

#### NFR-03 [Should] Performa baca

Endpoint chart membaca proyeksi harian terindeks per workspace+sprint+tanggal,
bukan full scan event history per request. Batas rentang mencegah query tak
terbatas.

## 6. Data, antarmuka, dan batasan

- Batas tenant tetap workspace (`workspaces.WorkspaceID/OwnerIDFromWorkspaceID`).
- Sumber kebenaran item: task workspace dengan `sprint_id` dan status/arsip saat
  ini; histori perubahan memerlukan event/proyeksi baru (bentuk collection/tabel
  ditentukan implementasi, wajib terindeks per workspace+sprint+bucket_date).
- Bucket waktu menggunakan UTC date (`YYYY-MM-DD`), konsisten dengan Insights.
- Endpoint baru (nama/path final saat implementasi, contoh pola): membaca report
  chart untuk `workspace_id` + `sprint_id` (+ periode opsional). Respons minimal:

```json
{
  "sprint": { "id": "...", "name": "...", "start_date": null, "end_date": null },
  "period": { "start": "RFC3339", "end": "RFC3339" },
  "unit": "tasks",
  "points": [
    { "bucket_date": "2026-12-01", "remaining": 5, "completed": 2, "total_scope": 7 }
  ],
  "history_available": true,
  "history_available_from": "2026-12-01T00:00:00Z",
  "projection_updated_at": "RFC3339|null"
}
```

- Event yang memengaruhi chart minimal: perubahan status done/todo-progress,
  assignment/unassignment task ke sprint, create/delete task dalam sprint,
  archive/restore task sprint. Semantik penerapan event mengikuti D5/D5a.
  Mekanisme harus reuse pola outbox/consumer idempoten yang ada bila memungkinkan.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

### Keputusan (terkonfirmasi)

- **D1 (2026-12-17, pemilik permintaan; superseded D11):** Keputusan awal
  menempatkan Metrics setelah Insights di bawah Tasks. D11 mengganti keputusan
  penempatan tersebut.
- **D2 (2026-12-17, pemilik permintaan, OQ-04):** MVP menampilkan **keduanya**
  burndown dan burnup.
- **D3 (2026-12-17, pemilik permintaan, OQ-05):** Sisa pekerjaan dihitung dari
  status **selesai vs belum selesai** (count task, termasuk subtask). `started_at`
  tidak dipakai sebagai sinyal histori pengerjaan.
- **D4 (2026-12-17, pemilik permintaan, OQ-03):** Jika sprint tidak punya
  `start_date`/`end_date`, periode default = dari `created_at` sprint (UTC)
  sampai hari UTC saat ini.
- **D5 (2026-12-17, pemilik permintaan, OQ-02, Opsi A):** Semantik scope memakai
  model histori: `total_scope` mencerminkan item yang ter-assign ke sprint pada
  hari tersebut; item masuk scope saat assigned ke sprint dan keluar scope saat
  unassigned/deleted dari sprint.
- **D5a (2026-12-17, disesuaikan dengan kondisi repo):** Sistem existing hanya
  mengizinkan arsip task selesai. Task tersebut tetap dihitung sebagai completed
  dan tetap dalam `total_scope`. Restore task selesai tidak mengubah scope atau
  completed. Task belum selesai tidak memiliki state arsip pada alur existing.
- **D6 (2026-12-17, konsisten FR-11 Insights):** Satuan =
  jumlah task record (bukan story point); subtask dihitung sebagai item tersendiri.
- **D7 (2026-12-17, konsisten Insights):** Bucket UTC harian
  dan proyeksi async idempoten.
- **D8 (2026-12-17, pemilik permintaan, OQ-03b):** Batas maksimum rentang chart
  = **366 hari** inklusif.
- **D9 (2026-12-17, pemilik permintaan):** Burndown dan Burnup disatukan pada
  satu child menu bernama **Burnup & Burndown**, dengan tab untuk memilih chart
  pada satu halaman dan satu route.
- **D10 (2026-12-17, pemilik permintaan):** Tab **Burndown** aktif secara
  default saat halaman chart dibuka.
- **D11 (2026-12-17, pemilik permintaan):** Hapus menu Metrics dan tempatkan
  **Burnup & Burndown** sebagai child **Insights**, setelah child **Overview**
  yang mempertahankan akses ke halaman Insights yang sudah ada. D11 menggantikan
  penempatan menu pada D1.

### Asumsi

- Tidak ada story point/estimate di model task saat ini; chart berbasis count.
- “Selesai” mengikuti `is_done` grup status task pada saat event diproses,
  konsisten dengan event status existing.
- Task tanpa sprint tidak masuk chart sprint.

### Risiko

- Backfill histori lama tidak tersedia; user bisa salah baca awal chart.
- Halaman Insights yang sebelumnya berupa tautan langsung menjadi grup navigasi.
  Child Overview mempertahankan aksesnya, sementara Burnup & Burndown berada
  satu tingkat di bawahnya. Tidak ada menu Metrics atau modul baru.
- Event arsip/restore/delete/assignment sprint harus tercakup oleh sumber data
  proyeksi; bila event existing belum memadai, implementasi harus menambah event
  outbox yang diperlukan (risiko implementasi, bukan keputusan produk terbuka).

### Pertanyaan terbuka

Tidak ada pertanyaan terbuka material saat ini.

## 8. Acceptance criteria

### AC-01 (covers FR-01, NFR-01)
Given pengguna bukan anggota workspace, When meminta data chart sprint workspace
tersebut, Then sistem menolak dengan error otorisasi/not-found sesuai pola API
yang ada dan tidak mengembalikan data chart.

### AC-02 (covers FR-02, FR-09)
Given anggota workspace membuka **Tasks > Insights > Burnup & Burndown**, When
grup Insights terbuka, Then menu Metrics tidak ada dan anak Insights berurutan **Overview**, lalu
**Burnup & Burndown**. When anggota membuka Burnup & Burndown, Then hanya
ada satu route halaman, tab Burndown aktif secara default, dan UI menampilkan tab
Burndown/Burnup serta selector workspace dan sprint dengan teks terlokalisasi.
When anggota memilih tab Burnup atau Burndown, Then hanya chart yang sesuai yang
ditampilkan. When tidak ada sprint, Then state kosong terlokalisasi tampil.

### AC-03 (covers FR-03, FR-04, FR-05, NFR-02)
Given sprint memiliki item dengan perubahan status/scope pada tanggal UTC
tertentu, When anggota memuat chart, Then seri harian mengembalikan satu titik
per hari periode dengan `remaining`, `completed`, `total_scope` yang konsisten,
dan `total_scope` berubah pada hari scope berubah.

### AC-03a (covers FR-03, FR-05, D5a)
Given task selesai dalam sprint diarsipkan, When chart dimuat, Then task tetap
terhitung sebagai `completed` dan `total_scope` pada hari arsip dan sesudahnya.
Given task selesai dalam sprint dipulihkan dari arsip, When chart dimuat, Then
task tetap terhitung sebagai completed dan tidak mengubah total scope.

### AC-04 (covers FR-06)
Given sprint memiliki start/end date, When chart dimuat tanpa override periode,
Then periode mengikuti tanggal sprint (UTC boundary yang ditentukan). Given
rentang tidak valid/melebihi batas, Then API/UI menampilkan error validasi yang
jelas.

### AC-05 (covers FR-07, FR-08)
Given riwayat chart belum tersedia, When chart dimuat, Then UI menampilkan pesan
riwayat belum tersedia dan bukan angka nol palsu. Given cakupan histori dimulai
di tengah periode, When chart dimuat, Then titik sebelum batas histori
menampilkan unavailable/null dan bukan nol. Given request gagal, Then UI
menampilkan error dan tidak menampilkan chart sukses nol.

### AC-06 (covers FR-08, FR-09)
Given halaman chart ditampilkan, When pengguna memakai keyboard/screen reader,
Then tab Burnup/Burndown dapat dioperasikan secara aksesibel dan chart aktif
memiliki nama/label, legenda/seri, serta tabel data tekstual yang mencakup semua
titik harian; warna bukan satu-satunya pembeda.

### AC-07 (covers FR-10, NFR-03)
Given perubahan task/sprint relevan terjadi, When consumer memproses event,
Then proyeksi chart diperbarui secara idempoten dan endpoint chart membaca
proyeksi terindeks (bukan full scan event per request).

## 9. Task backlog (rencana implementasi, setelah approved)

| ID | Deliverable | Depends on | Covers / Validation |
|---|---|---|---|
| T1 | Persetujuan eksplisit pemilik atas spec Ready for approval | - | Status -> Approved |
| T2 | Model/proyeksi/event chart sprint harian + migrasi/index collection store | T1 | FR-03..FR-07, NFR-02, NFR-03; unit/integration test |
| T3 | Service/handler endpoint chart dengan auth workspace + validasi periode | T1,T2 | FR-01,FR-02,FR-04..FR-07; handler/service tests |
| T4 | UI chart (burndown/burnup) dalam tab, selector sprint, states, i18n id/en, tabel aksesibel | T1,T3 | FR-02,FR-05,FR-08,FR-09; component tests |
| T5 | Wiring hirarki Tasks > Insights > Overview / Burnup & Burndown ke route modul `insights` + docs/manual bila surface modul berubah | T1,T4 | FR-09, D9, D10, D11; integration/smoke |
| T6 | Quality gate terfokus (`go test` paket terkait, frontend tests/build sesuai area) | T2-T5 | Semua AC terdampak |
| T7 | Konsolidasikan Burndown/Burnup ke satu item menu dan satu route chart bertab (scope revisi sebelumnya) | T1,T4,T5 | FR-08,FR-09,D9,D10; AC-02,AC-06 |
| T8 | Validasi regresi terfokus untuk satu item chart, satu route, tab default/peralihan, dan rendering chart | T7 | AC-02,AC-06; component tests, typecheck, lint terfokus |
| T9 | Pindahkan item chart menjadi anak Insights setelah Overview, sambil mempertahankan halaman Overview dan menghapus Metrics | T1,T7 | FR-09,D11; AC-02 |
| T10 | Validasi struktur menu Insights dan akses ke Overview serta halaman chart | T9 | AC-02; menu/router tests, typecheck, lint terfokus |

## 10. Validasi, rollout, dan operasi

- Validasi minimum: tes Go untuk proyeksi/agregasi/idempotensi + handler auth;
  tes frontend untuk rendering chart/states/selector; build/lint sesuai area.
- Rollout: aman sebagai fitur baca baru; butuh deploy yang memuat migrasi/index
  collection/proyeksi. Data sebelum fitur aktif ditandai tidak tersedia.
- Operasi: monitor kegagalan consumer/proyeksi (reuse observabilitas outbox
  existing). Tidak ada backfill otomatis kecuali diputuskan terpisah.

## Catatan approval

Revisi 2026-12-17 menghapus Metrics dan menempatkan halaman chart bertab di bawah
grup Insights, setelah child Overview. Pemilik permintaan menyetujui seluruh
versi terbaru ini secara eksplisit pada 2026-12-17. Status spec adalah
**Approved**.
