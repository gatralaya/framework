# Spesifikasi: Metrik Flow Insights (Created vs. Resolved & Throughput)

**Status:** Approved (API endpoint mengikuti konvensi eksisting `insights`)  
**Modul:** `internal/modules/insights`  
**Tanggal:** 2026-12-19

## 1. Masalah & Tujuan

Saat ini modul `insights` sudah menyediakan metrik berbasis sprint (*Burndown*, *Velocity*, dan *Sprint Completion*), tetapi belum memiliki metrik *workspace-level* untuk memantau kesehatan backlog dan laju penyelesaian pekerjaan secara kontinu.

**Tujuan:**
1. Menampilkan tren **Created vs. Resolved** agar tim dapat melihat apakah backlog bertambah atau berkurang dari waktu ke waktu.
2. Menampilkan **Throughput** (jumlah task dan story points yang selesai per periode) untuk melengkapi *Velocity* bagi pekerjaan di luar atau lintas sprint.
3. Menempatkan kedua metrik ini di halaman utama `/insights` (Overview) tanpa menambah menu sidebar baru.

## 2. Scope & Non-Goal

**In-Scope:**
- Endpoint API baru di `insights` untuk mengambil data *Created vs. Resolved* dan *Throughput* pada level workspace (berbasis rentang tanggal / periode mingguan atau harian).
- Bagian/chart baru di halaman `/insights` (Overview) untuk menampilkan *Created vs. Resolved* dan *Throughput*.
- Unit test backend (`go test`) dan frontend (`App.test.tsx` / `api.test.ts`).
- Pembaruan manual modul `internal/modules/insights/manual/{id,en}/manual.md`.

**Non-Goal:**
- Tidak menambah menu sidebar atau rute halaman baru (`/insights/flow` ditunda kecuali diperlukan nanti).
- Tidak melacak riwayat perpindahan status (*Cycle Time* per kolom) pada iterasi ini.

## 3. Requirements

- **FR-01 (API Created vs. Resolved):** Menyediakan endpoint `GET /api/insights/flow` (atau `/api/insights/created-vs-resolved`) yang mengembalikan deret waktu (*time series*) jumlah task `created` dan `resolved` (`done`) per bucket waktu (default: mingguan, misal 8–12 minggu terakhir) untuk workspace aktif.
- **FR-02 (API Throughput):** Dalam respons yang sama (atau field terpisah di `/api/insights/flow`), mengembalikan jumlah task `done` dan total `story_points` yang selesai per bucket waktu, beserta rata-rata throughput.
- **FR-03 (UI Overview `/insights`):** Menampilkan chart/ringkasan **Created vs. Resolved** dan **Throughput** di halaman `/insights` dengan state loading, empty state, dan error state yang konsisten dengan komponen `insights` lainnya.
- **NFR-01 (Akses & Keamanan):** Endpoint API menggunakan `AccessPrivate` dan memvalidasi keanggotaan workspace sama seperti `/api/insights/velocity`.

## 4. Acceptance Criteria

- **AC-01:** `GET /api/insights/flow` mengembalikan HTTP 200 dengan array bucket waktu berisi `period_start`, `created_count`, `resolved_count`, dan `resolved_story_points`.
- **AC-02:** Halaman `/insights` merender chart/kartu *Created vs. Resolved* dan *Throughput* menggunakan data dari API.
- **AC-03:** Seluruh test backend (`go test ./internal/modules/insights/...`) dan frontend (`npm test` di `internal/modules/insights/view`) lulus.

## 5. Rencana Task

- **T1:** Implementasi service & handler backend (`flow_service.go`, `handler.go`, `routes.go`) + unit test.
- **T2:** Implementasi API client & UI chart di `internal/modules/insights/view/` + unit test.
- **T3:** Pembaruan manual `internal/modules/insights/manual/{id,en}/manual.md` dan verifikasi akhir.
