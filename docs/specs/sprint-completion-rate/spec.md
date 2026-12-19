# Sprint Completion Rate — Spesifikasi

**Status:** Approved
**Owner/approver:** Pemilik permintaan (disetujui eksplisit 2026-12-19)
**Disetujui:** 2026-12-19
**Diperbarui:** 2026-12-19
**Terkait:** [Velocity Sprint](../sprint-velocity/spec.md), [Burndown / Burnup Chart](../sprint-burndown-burnup/spec.md), [Sprint Management](../workspaces-sprints/spec.md), [model proyeksi sprint](../../../internal/modules/tasks/sprint_burndown_model.go)

## 1. Masalah dan konteks

Velocity menunjukkan jumlah task selesai per sprint, tetapi tidak menunjukkan
proporsi pekerjaan dalam scope sprint yang selesai. Anggota workspace perlu
melihat persentase penyelesaian untuk membandingkan hasil sprint dengan ukuran
scope-nya.

Fakta terverifikasi:
- Sprint memiliki tanggal mulai dan selesai opsional, tanpa lifecycle/status
  ([`sprints/model.go`](../../../internal/modules/sprints/model.go)).
- Proyeksi burndown/burnup harian sudah menyimpan `completed` dan `total_scope`
  per workspace, sprint, dan tanggal UTC
  ([`tasks/sprint_burndown_model.go`](../../../internal/modules/tasks/sprint_burndown_model.go)).
- Velocity sudah membaca proyeksi tersebut dan menampilkan tren seluruh sprint
  workspace di Insights ([`insights/velocity_service.go`](../../../internal/modules/insights/velocity_service.go)).
- Satuan scope yang tersedia adalah jumlah task record, termasuk subtask; belum
  ada story point/estimasi ([spec burndown/burnup](../sprint-burndown-burnup/spec.md)).

## 2. Tujuan dan ukuran keberhasilan

Anggota workspace dapat melihat persentase task dalam scope akhir sprint yang
telah selesai, dengan nilai yang konsisten dengan proyeksi burndown/burnup dan
status yang jelas bila metrik belum tersedia atau scope kosong.

## 3. Scope dan non-goals

### Dalam scope
- Laporan dan chart persentase penyelesaian untuk semua sprint dalam workspace.
- Tren per sprint di Insights, menggunakan pola selector workspace, chart, tabel,
  state UI, dan otorisasi yang sudah dipakai halaman Velocity.
- Reuse proyeksi sprint harian yang tersedia; tidak menambah skema metrik.

### Non-goals
- Tingkat pemenuhan komitmen awal sprint atau identifikasi task yang semula
  dijanjikan.
- Story point, estimasi, forecast kapasitas, atau penilaian individu.
- Metrik perubahan scope bersih/kotor, carryover, atau perubahan workflow sprint.
- Backfill data sebelum riwayat proyeksi tersedia.

## 4. Aktor dan alur

**Anggota workspace** membuka **Tasks > Insights > Sprint Completion**, memilih
workspace, lalu melihat persentase dan jumlah task selesai/total scope untuk
setiap sprint. Jika tanggal acuan belum tiba, riwayat belum tersedia, atau
scope akhir kosong, UI menjelaskan kondisi tersebut dan tidak menyajikannya
sebagai persentase nol.

## 5. Persyaratan

### Persyaratan fungsional

#### FR-01 [Must] Otorisasi dan cakupan workspace

Laporan hanya boleh memuat sprint dari workspace terpilih setelah keanggotaan
aktif peminta diverifikasi. Sprint workspace lain tidak boleh ikut.

#### FR-02 [Must] Definisi completion rate

Untuk setiap sprint, tanggal acuan adalah `end_date` bila tersedia; jika tidak,
tanggal UTC saat laporan dibuat. Pada tanggal acuan tersebut:

`completion_rate = completed / total_scope * 100`

Nilai `completed` dan `total_scope` mengikuti semantik scope chart sprint
existing dan satuannya adalah jumlah task record, termasuk subtask. Hasil
berada pada rentang 0–100. Metrik ini mengukur proporsi scope yang masih ada
pada tanggal acuan dan bukan pemenuhan komitmen awal.

Jika `end_date` berada di masa depan, completion rate belum tersedia; sistem
tidak boleh menggunakan snapshot terakhir sebagai nilai tanggal mendatang.
Jika `total_scope` bernilai nol dengan riwayat tersedia, completion rate harus
`null` dan UI harus menyatakan bahwa sprint tidak memiliki task dalam scope,
bukan menampilkan 0%.

#### FR-03 [Must] Ketersediaan riwayat dan freshness

Jika tanggal acuan belum tiba atau proyeksi belum mencakup tanggal acuan, nilai
`completion_rate`, `completed`, dan `total_scope` harus `null`; respons harus
membedakan tanggal mendatang dari riwayat yang belum tersedia. Nilai nol hanya
valid jika riwayat tersedia, `total_scope` lebih dari nol, dan `completed`
memang nol. Respons menyertakan metadata freshness proyeksi yang tersedia dan
menandai data tertunda bila event terbaru belum diproses atau metadata freshness
tidak tersedia.

#### FR-04 [Must] Respons laporan

Laporan terotorisasi memuat `workspace_id`, unit `"tasks"`, `generated_at`,
serta satu point per sprint dalam urutan kronologis stabil. Setiap point memuat
informasi sprint (`id`, `name`, `start_date`, `end_date`), `reference_date`,
`completed`, `total_scope`, `completion_rate` (angka 0–100 atau `null`),
`history_available`, `history_available_from`, `projection_updated_at`, dan
`projection_delayed`. Respons hanya berisi agregat, tanpa konten task.

#### FR-05 [Must] UI, aksesibilitas, dan lokalisasi

Halaman **Tasks > Insights > Sprint Completion** menampilkan chart per sprint
dan tabel tekstual setara berisi nama sprint, tanggal acuan, jumlah selesai,
total scope, dan persentase/status. UI membedakan nilai 0%, scope kosong,
tanggal acuan mendatang, riwayat belum tersedia, loading, kosong, error, serta
data tertunda. Semua teks memakai katalog Indonesia dan Inggris. Kegagalan API
tidak boleh ditampilkan sebagai nilai nol yang sukses; makna chart tidak boleh
bergantung pada warna saja.

### Atribut kualitas

#### NFR-01 [Must] Kebenaran agregasi dan isolasi tenant

Nilai laporan harus sama dengan agregat `completed` dan `total_scope` pada
tanggal acuan dari proyeksi sprint chart untuk workspace/sprint yang sama.
Pembacaan tidak boleh memindai seluruh riwayat event secara sinkron atau
mengungkap data workspace lain.

## 6. Data, interfaces, dan batas

- Sumber data: sprint workspace dan proyeksi sprint chart existing.
- Batas tenant dan keanggotaan mengikuti pola service Insights/Velocity.
- Tambahkan child Insights **Sprint Completion**; tidak membuat modul baru.
- Tidak ada migrasi atau backfill. Riwayat sebelum proyeksi tersedia tetap
  ditandai belum tersedia.
- Nilai persentase dapat ditampilkan dengan satu angka desimal; agregat jumlah
  task tetap tersedia di tabel.

## 7. Keputusan, asumsi, dan risiko

### Keputusan disetujui pemilik permintaan (2026-12-19)
- Completion rate memakai scope pada tanggal acuan (`completed / total_scope`),
  bukan scope pada awal sprint. Karena itu metrik ini bukan ukuran komitmen awal.
- Sprint tanpa `end_date` memakai tanggal UTC saat laporan diminta dan nilainya
  dapat berubah.
- Scope kosong menghasilkan persentase `null`, bukan nol.

### Risiko
- Anggota dapat mengira metrik ini mengukur komitmen awal sprint. Mitigasi:
  label dan definisi UI menyebutkan bahwa denominator adalah scope pada tanggal
  acuan.
- Data agregat sebelum riwayat proyeksi tersedia tidak dapat direkonstruksi.
  Mitigasi: status riwayat yang belum tersedia ditampilkan eksplisit.

## 8. Kriteria penerimaan

### AC-01 (FR-01, NFR-01)

Given peminta bukan anggota workspace, when meminta laporan, then akses ditolak
dan tidak ada data sprint yang dikembalikan.

### AC-02 (FR-02, FR-04, NFR-01)

Given sprint dengan riwayat pada tanggal acuan memiliki `completed = 3` dan
`total_scope = 4`, when anggota meminta laporan, then point sprint menunjukkan
`completion_rate = 75`, kedua agregat tersebut, tanggal acuan yang benar, dan
point tersusun kronologis untuk seluruh sprint workspace.

### AC-03 (FR-02, FR-03)

Given `end_date` sprint berada di masa depan atau riwayat belum mencakup tanggal
acuan, when laporan diminta, then rate dan agregat bernilai `null` serta status
tanggal mendatang dapat dibedakan dari riwayat belum tersedia.

### AC-04 (FR-02, FR-03)

Given riwayat tersedia dengan `total_scope = 0`, when laporan diminta, then
`completion_rate` bernilai `null` dan UI menyatakan scope kosong. Given scope
lebih dari nol dan tidak ada task selesai, then rate yang ditampilkan adalah
0%, bukan state kosong.

### AC-05 (FR-03, FR-05)

Given proyeksi tertunda atau metadata freshness tidak tersedia, when laporan
ditampilkan, then response menandai keterlambatan dan UI menampilkan indikator
data mungkin tertunda.

### AC-06 (FR-05)

Given API gagal atau workspace belum memiliki sprint, when halaman dibuka, then
UI menampilkan error atau state kosong yang sesuai dan tidak menampilkan chart
bernilai nol sebagai keberhasilan.

### AC-07 (FR-05)

Given halaman berhasil dimuat dalam bahasa Indonesia atau Inggris, when anggota
melihat chart dan tabel, then label, definisi, nilai/status, dan state memakai
locale aktif serta data dapat dipahami tanpa mengandalkan warna.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Laporan/service terotorisasi yang mengambil agregat tanggal acuan untuk seluruh sprint workspace | Approval spec | AC-01..AC-05; tes service/API |
| T2 | Halaman Sprint Completion, chart/tabel, state, locale, dan menu Insights | T1 | AC-02..AC-07; tes komponen/menu/i18n |
| T3 | Manual modul Insights diperbarui dalam bahasa Indonesia dan Inggris | T2 | Pemeriksaan manual bilingual |
| T4 | Quality gate terfokus untuk backend dan frontend terdampak | T1-T3 | Semua AC |

## 10. Validasi dan rollout

Validasi minimum mencakup otorisasi, pemilihan seluruh sprint workspace dan
urutannya, formula rate, tanggal acuan mendatang, riwayat tidak tersedia,
scope kosong versus 0%, freshness tertunda, serta state/error UI dan lokalisasi.
Fitur hanya-baca, tanpa migrasi; dirilis bersama endpoint dan UI.
