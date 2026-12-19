# Rata-rata Velocity Sprint — Spesifikasi

**Status:** Ready for approval
**Owner/approver:** Pemilik permintaan
**Updated:** 2026-12-19
**Related:** [Velocity Sprint](../sprint-velocity/spec.md), [service velocity](../../../internal/modules/insights/velocity_service.go), [UI velocity](../../../internal/modules/insights/view/components/VelocityReport.tsx), [types velocity](../../../internal/modules/insights/view/api.ts), [test velocity](../../../internal/modules/insights/view/VelocityApp.test.tsx)

## 1. Problem and context

Laporan **Tasks > Insights > Velocity** (spec Velocity Sprint, Approved) sudah menampilkan velocity per sprint sebagai jumlah task selesai (`Done`, termasuk subtask) pada tanggal acuan sprint ([`velocity_service.go`](../../../internal/modules/insights/velocity_service.go), [Velocity Sprint spec](../sprint-velocity/spec.md)). Nilai per sprint sudah bisa dibandingkan visual, tetapi belum ada ringkasan rata-rata sehingga pengguna masih harus menghitung manual untuk memperkirakan kapasitas sprint berikutnya.

## 2. Goals and success measures

- Anggota workspace dapat melihat **rata-rata velocity** dari sprint yang datanya tersedia pada laporan Velocity.
- Definisi rata-rata jelas (sprint mana yang dihitung) dan konsisten dengan nilai per-sprint yang sudah ada.

Teramati: saat membuka laporan Velocity, pengguna melihat nilai rata-rata dan tahu berapa sprint yang menjadi dasar perhitungan. Belum ada target angka adopsi/performa.

## 3. Scope and non-goals

### In scope
- Menampilkan metrik rata-rata velocity pada halaman **Tasks > Insights > Velocity** workspace terpilih.
- Perhitungan rata-rata dari data velocity yang sudah ada (unit `tasks`, per sprint).
- Label/definisi yang menjelaskan basis perhitungan.
- Lokalisasi id/en, state aksesibel, dan perilaku empty/error/loading yang konsisten.

### Non-goals
- Story point/estimasi, commitment, scope change, prediksi kapasitas otomatis.
- Mengubah definisi velocity per sprint (FR-03 Velocity Sprint) atau kontrak auth/data historis existing.
- Filter/periode laporan, drill-down, export, atau pengaturan target.
- Perubahan proyeksi/storage backend kecuali dibutuhkan untuk menyampaikan nilai ringkasan yang sama-sama dapat dihitung dari respons existing.

## 4. Actors and workflows

### Actor
- **Anggota workspace:** anggota aktif workspace terpilih (termasuk pemilik), sama seperti laporan Velocity existing.

### Main flow
1. Anggota membuka **Tasks > Insights > Velocity** dan memilih workspace.
2. Sistem memuat laporan velocity per sprint seperti saat ini.
3. UI menampilkan ringkasan rata-rata velocity beserta jumlah sprint yang dihitung.
4. Jika tidak ada sprint dengan velocity tersedia, UI menampilkan indikator rata-rata tidak tersedia (bukan `0` palsu).

## 5. Requirements

### Functional requirements

#### FR-01 [Must] Definisi rata-rata
Rata-rata velocity harus dihitung hanya dari item `points[]` yang `velocity`-nya bukan `null` (`history_available` true / nilai tersedia). Sprint dengan `velocity = 0` yang tersedia harus ikut dihitung. Sprint dengan `velocity = null` (tanggal acuan belum tiba atau riwayat belum tersedia) harus dikecualikan.

Rumus: `average = sum(velocity item tersedia) / count(item tersedia)`. Nilai ditampilkan dengan pembulatan yang jelas (maksimal 1 angka desimal; bila bulat tampil tanpa desimal). UI harus menampilkan `count` sprint yang dihitung.

#### FR-02 [Must] Ketersediaan rata-rata
Jika `count(item tersedia) = 0`, rata-rata harus ditampilkan sebagai tidak tersedia (`—`/label setara), bukan `0`. Jika `count > 0`, rata-rata harus selalu tampil bersama jumlah sprint pembentuknya.

#### FR-03 [Must] Tampilan ringkasan
Halaman Velocity harus menampilkan ringkasan rata-rata di area konten laporan (di atas chart atau dekat judul chart) yang memuat minimal: label "Rata-rata velocity", nilai rata-rata, unit (`task`), dan jumlah sprint yang dihitung. Ringkasan memakai data laporan yang sama dengan chart/tabel; tidak boleh menampilkan nilai yang bertentangan dengan `points[]`.

#### FR-04 [Must] Referensi visual pada chart
Chart velocity harus menampilkan garis referensi horizontal pada nilai rata-rata ketika rata-rata tersedia. Garis harus memiliki label/legenda tekstual yang aksesibel (mis. "Rata-rata: X") dan makna tidak bergantung warna saja. Ketika rata-rata tidak tersedia, garis referensi tidak ditampilkan.

#### FR-05 [Must] Konsistensi state existing
Perilaku loading, error, workspace kosong, sprint kosong, status per-sprint (`velocity` null vs 0), indikator delayed/freshness, dan disclosure data contoh tetap mengikuti perilaku Velocity Sprint existing. Penambahan rata-rata tidak boleh membuat error API terlihat seperti nilai rata-rata `0`/sukses.

#### FR-06 [Must] Lokalisasi
Semua label/teks baru rata-rata memakai katalog i18n Indonesia dan Inggris.

### Quality attributes

#### NFR-01 [Must] Konsistensi data
Nilai rata-rata yang ditampilkan harus sama dengan hasil perhitungan dari `points[]` yang diterima UI pada render yang sama. Tidak ada sumber data kedua.

#### NFR-02 [Should] Tanpa perubahan kontrak breaking
Implementasi memprioritaskan perhitungan dari respons `VelocityReport` yang sudah ada. Jika backend menambah field ringkasan opsional, field existing (`points`, `unit`, `generated_at`, dsb.) harus tetap kompatibel.

## 6. Data, interfaces, and constraints

- Sumber data: `VelocityReport.points[].velocity` dari endpoint existing `GET /{username}/api/insights/velocity?workspace_id=...`.
- Tidak ada perubahan auth/permission: tetap mengikuti FR-01/NFR-01 Velocity Sprint.
- Tidak ada model/storage baru. Perhitungan dapat dilakukan di frontend dari respons existing; alternatif setara adalah field ringkasan tambahan pada respons yang dihitung dari points yang sama.
- UI berada di modul Insights existing (`internal/modules/insights/view/...`), mengikuti batas SPA private-app.

## 7. Decisions, assumptions, risks, and open questions

### Decisions needed (approval)
- **D1 (basis rata-rata):** Rata-rata dihitung dari **semua sprint dengan velocity tersedia** (`velocity != null`), termasuk nilai `0`; sprint null dikecualikan. (Default yang diusulkan karena sesuai definisi "data tersedia" existing dan tidak menambah filter baru.)
- **D2 (bentuk tampilan):** Ringkasan angka + garis referensi horizontal pada chart + keterangan jumlah sprint yang dihitung. (Default yang diusulkan; minimalis dan mudah diverifikasi.)

### Assumptions
- "Paling gampang/related" berarti tanpa perubahan model task/proyeksi dan tanpa filter periode baru.
- Pembulatan 1 desimal cukup untuk unit task count.

### Risks
- Pengguna bisa salah tafsir rata-rata sebagai prediksi kapasitas pasti. Mitigasi: label menyebut "rata-rata dari N sprint dengan data tersedia".
- Jika sprint aktif (end_date kosong, reference date hari ini) ikut dihitung, nilainya bisa berubah; ini konsisten dengan perilaku velocity existing untuk sprint berjalan. Mitigasi: basisnya tetap "velocity tersedia" yang sudah dijelaskan spec existing.

### Open questions
- Tidak ada pertanyaan terbuka material selain approval D1-D2.

## 8. Acceptance criteria

### AC-01 (covers FR-01, FR-02, NFR-01)
Given laporan velocity berisi campuran sprint dengan `velocity` 3, 0, dan `null`, When halaman dirender, Then rata-rata yang ditampilkan adalah `1.5` (dari 2 sprint tersedia, termasuk 0) dan sprint `null` tidak ikut dihitung. Given tidak ada sprint dengan velocity tersedia, Then rata-rata tampil tidak tersedia, bukan `0`.

### AC-02 (covers FR-03, FR-06)
Given laporan velocity memiliki sprint tersedia, When pengguna membuka halaman Velocity, Then UI menampilkan label rata-rata, nilai rata-rata, unit task, dan jumlah sprint yang dihitung dalam bahasa locale aktif.

### AC-03 (covers FR-04, FR-05)
Given rata-rata tersedia, When chart ditampilkan, Then chart memiliki garis referensi rata-rata dengan label/legenda tekstual aksesibel. Given rata-rata tidak tersedia atau data gagal dimuat, Then garis referensi tidak ditampilkan dan state empty/error existing tetap berlaku.

### AC-04 (covers FR-05)
Given request velocity gagal atau workspace belum punya sprint, When halaman dirender, Then perilaku error/empty tetap sama seperti sebelum fitur ini dan tidak ada nilai rata-rata sukses palsu.

## 9. Task backlog

| ID | Deliverable | Depends on | Covers / Validation |
|---|---|---|---|
| T1 | Persetujuan eksplisit pemilik atas D1-D2 dan status spec | - | Status -> Approved |
| T2 | Implementasi perhitungan rata-rata dari `VelocityReport.points` (frontend/util kecil atau field ringkasan respons kompatibel) | T1 | FR-01, FR-02, NFR-01, NFR-02; unit/component test |
| T3 | UI ringkasan rata-rata + garis referensi chart + label aksesibel | T1,T2 | FR-03, FR-04, FR-05; component test |
| T4 | I18n id/en untuk label rata-rata/ringkasan | T1,T3 | FR-06; locale/render test |
| T5 | Quality gate terfokus area insights velocity | T2-T4 | AC-01..AC-04 |

## 10. Validation, rollout, and operations

- Validasi minimum: test frontend velocity untuk kasus campuran nilai/null/0, kasus tanpa nilai tersedia, render ringkasan + garis rata-rata + legend/label aksesibel, dan regresi state loading/empty/error/existing.
- Jika ada perubahan respons backend: test Go memastikan field existing tetap dan field ringkasan (bila ada) sesuai perhitungan points.
- Rollout: perubahan baca/UI kecil; tanpa migrasi storage. Aman dirilis setelah quality gate terfokus.
