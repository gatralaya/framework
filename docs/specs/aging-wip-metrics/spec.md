# Aging WIP & Stale Tasks — Specification

**Status:** Approved
**Owner/approver:** Product owner (approved 2026-12-19)
**Updated:** 2026-12-19
**Related:** `internal/modules/insights/flow_service.go`, `internal/modules/insights/delivery_workload_service.go`, `docs/specs/delivery-workload-metrics/spec.md`, `docs/requirements/private-app-ui/spec.md`

## 1. Problem and context

Halaman **Wawasan** (`/insights`) saat ini menampilkan *Throughput*, *Median cycle time*, *Lead Time*, *On-Time Delivery Rate*, dan *Workload per Assignee*, tetapi belum menampilkan **Aging WIP (Work In Progress)** atau **Stale Tasks** (task aktif yang macet terlalu lama tanpa pembaruan).

Akibatnya, tim sulit mendeteksi task yang sedang dikerjakan (*in-progress*) namun terhenti/terlupakan sebelum melewati `due_date` atau sebelum sprint berakhir.

Bukti repo:
- `internal/modules/insights/flow_service.go` dan `delivery_workload_service.go` sudah memuat task aktif per workspace via `taskRepo.ListWorkspaceTasks` dengan field `Status`, `CreatedAt`, `UpdatedAt`, `AssigneeID`, dan `SyntheticStarterActivity`.
- Halaman React dan client API dimiliki oleh modul `insights` dan dirender dalam satu SPA melalui `view/private-app.tsx` (`docs/requirements/private-app-ui/spec.md`).

## 2. Goals and success measures

- Pengguna dapat melihat ringkasan **Aging WIP** (jumlah WIP aktif, median umur WIP, dan jumlah *stale tasks*) serta daftar singkat task paling lama tidak diperbarui di **Tugas > Wawasan** (`/insights`).
- Tidak ada angka nol palsu: bila tidak ada WIP aktif, nilai umur ditampilkan sebagai tidak tersedia (`null` / `—`).
- Mengikuti pola otorisasi workspace, isolasi tenant, dan penanda data sintetis yang sudah ada di modul `insights`.

## 3. Scope and non-goals

**Scope (in):**
- Endpoint API baru di modul `insights` untuk laporan **Aging WIP & Stale Tasks** per workspace.
- Perhitungan berbasis record task aktif (belum diarsipkan dan belum berstatus selesai/*done*) tanpa skema tabel/migrasi baru:
  - **Umur WIP**: durasi `now_utc - updated_at` (fallback ke `created_at` jika `updated_at` kosong) untuk setiap task aktif yang belum selesai.
  - **Stale Tasks**: task aktif yang belum selesai dengan umur `>= stale_days` (default `7` hari).
  - **Top Stale List**: daftar ringkas (maksimal 10) task paling lama tidak diperbarui, diurutkan dari umur terlama.
- Panel/section di halaman **Wawasan** (`/insights`) dengan kartu ringkasan + tabel teks yang aksesibel (tidak hanya bergantung pada warna).
- Pembaruan manual bilingual di `internal/modules/insights/manual/{id,en}/manual.md`.

**Non-goals (out):**
- Tidak membuat tabel histori transisi status baru atau backfill log aktivitas.
- Tidak mengubah rumus *Throughput*, *Cycle Time*, *Lead Time*, atau *Workload per Assignee* yang sudah ada.
- Tidak menambah halaman SPA baru atau mengubah router `private-app-ui`.

## 4. Actors and workflows

- **Pengguna terautentikasi dengan akses workspace** membuka **Tugas > Wawasan** (`/insights`), memilih workspace (dan opsional ambang batas hari stale, default `7` hari), lalu melihat ringkasan **Aging WIP** serta daftar **Stale Tasks** yang perlu ditindaklanjuti.

## 5. Requirements

### FR-01 [Must] Ringkasan Aging WIP
- Service harus memilih seluruh task aktif (belum diarsipkan) dalam workspace yang statusnya bukan kategori selesai (*done*).
- Umur setiap task dihitung dalam detik sebagai `now_utc - reference_time`, di mana `reference_time` adalah `updated_at` yang valid, atau `created_at` jika `updated_at` kosong. Task dengan `reference_time > now_utc` diabaikan dari sampel umur atau dianggap `0`.
- Output harus menyertakan:
  - `active_wip_count`: jumlah total task aktif yang belum selesai.
  - `median_age_seconds`: median umur WIP dalam detik (`null` jika `active_wip_count == 0`).
  - `max_age_seconds`: umur WIP terlama dalam detik (`null` jika `active_wip_count == 0`).

### FR-02 [Must] Stale Tasks & Daftar Terlama
- Service harus menerima parameter opsional `stale_days` (integer positif, default `7`, batas wajar mis. `1..90`).
- Setiap task aktif yang memiliki umur `>= stale_days * 86400` detik dihitung sebagai **stale**.
- Output harus menyertakan:
  - `stale_days`: nilai ambang batas yang digunakan.
  - `stale_count`: jumlah task yang memenuhi syarat stale.
  - `stale_rate_pct`: persentase `stale_count / active_wip_count * 100` (`null` jika `active_wip_count == 0`).
  - `stale_tasks`: daftar maksimal 10 task stale yang diurutkan menurun berdasarkan umur (`age_seconds`), berisi `task_id`, `title`, `status`, `assignee_label`, `age_seconds`, dan `updated_at`.

### FR-03 [Must] Penanda data sintetis & state kosong
- Respons harus menyertakan `includes_synthetic_starter_activity: true` jika ada task yang berkontribusi pada metrik tersebut yang memiliki `SyntheticStarterActivity == true`.
- UI harus membedakan secara jelas nilai **0** / **0%** (data tersedia, tidak ada yang stale) dari **Tidak tersedia (`—`)** (tidak ada WIP aktif).
- Jika pemuatan API gagal, UI harus menampilkan pesan error dan tidak menampilkan angka nol palsu.

### NFR-01 [Must] Akses, isolasi tenant, dan konsistensi
- Endpoint harus memvalidasi sesi pengguna dan kepemilikan/akses workspace melalui `workspaces.Service.GetWorkspace(userID, workspaceID)` sebelum membaca task.
- Semua perhitungan waktu menggunakan UTC.
- Tampilan tabel/kartu harus dapat dibaca jelas melalui teks/angka tanpa bergantung semata pada warna.

## 6. Data, interfaces, and constraints

- **Endpoint API (baru):** `GET /api/insights/aging-wip?workspace_id=<id>&stale_days=<int>` (mengikuti pola query dan auth di `internal/modules/insights/handler.go`).
- **Struktur respons JSON:**
  ```json
  {
    "workspace_id": "ws-1",
    "stale_days": 7,
    "active_wip_count": 12,
    "median_age_seconds": 345600,
    "max_age_seconds": 1209600,
    "stale_count": 3,
    "stale_rate_pct": 25.0,
    "includes_synthetic_starter_activity": false,
    "stale_tasks": [
      {
        "task_id": "task-123",
        "title": "Integrasi webhook",
        "status": "in_progress",
        "assignee_label": "Budi",
        "age_seconds": 1209600,
        "updated_at": "2026-12-05T10:00:00Z"
      }
    ]
  }
  ```

## 7. Acceptance criteria

- **AC-01 (FR-01, FR-02):** Diberikan workspace dengan task aktif berbagai umur, endpoint `/api/insights/aging-wip` mengembalikan `active_wip_count`, `median_age_seconds`, `max_age_seconds`, `stale_count`, `stale_rate_pct`, dan maksimal 10 `stale_tasks` terurut dari umur terlama.
- **AC-02 (FR-01, FR-03):** Jika workspace tidak memiliki task aktif yang belum selesai, `active_wip_count` bernilai `0`, sedangkan `median_age_seconds`, `max_age_seconds`, dan `stale_rate_pct` bernilai `null`, dan UI menampilkan `—`.
- **AC-03 (NFR-01):** Permintaan tanpa sesi valid atau ke workspace milik tenant lain ditolak sesuai pola auth modul `insights`.
- **AC-04 (FR-03):** Jika API mengembalikan error, UI menampilkan pesan error tanpa angka nol palsu.

## 8. Implementation tasks

- **T1:** Tambah `aging_wip_service.go` dan unit test `aging_wip_service_test.go` di `internal/modules/insights/`.
- **T2:** Daftarkan route & handler `GET /api/insights/aging-wip` di `internal/modules/insights/routes.go` dan `handler.go`, serta tambah test di `handler_test.go`.
- **T3:** Tambah komponen/panel **Aging WIP & Stale Tasks** di UI `internal/modules/insights/view/` beserta test komponen.
- **T4:** Perbarui dokumentasi manual bilingual di `internal/modules/insights/manual/{id,en}/manual.md`.
