# Lead Time, On-Time Delivery Rate, and Workload per Assignee — Specification

**Status:** Approved
**Owner/approver:** Product owner (approved 2026-12-19)
**Updated:** 2026-12-19
**Related:** `internal/modules/insights/overview_service.go`, `internal/modules/insights/flow_service.go`, `docs/specs/flow-metrics/`, `docs/requirements/private-app-ui/spec.md`

## 1. Problem and context

Halaman **Wawasan** (`/insights`) saat ini menampilkan snapshot aktif, throughput, median cycle time, Created vs. Resolved, burndown/burnup sprint, velocity, dan penyelesaian sprint. Tiga metrik operasional sederhana yang umum di Jira belum tersedia:

1. **Lead Time** — berapa lama waktu yang dibutuhkan dari task dibuat hingga selesai (melengkapi *cycle time* yang hanya mengukur dari keluar *Todo*).
2. **On-Time Delivery Rate** — berapa persen task bertenggat yang selesai tepat waktu (melengkapi angka **Terlambat** di Snapshot).
3. **Workload per Assignee** — distribusi beban kerja aktif dan selesai per penanggung jawab (melengkapi angka **Belum ditugaskan** di Snapshot).

Bukti repo:
- `internal/modules/insights/flow_service.go` sudah memuat seluruh task aktif dan terarsip per workspace via `taskRepo.ListWorkspaceTasks` dan `taskRepo.ListWorkspaceArchivedTasks` serta memiliki `CreatedAt`, `CompletedAt`, dan `SyntheticStarterActivity`.
- `internal/modules/insights/overview_service.go` sudah mendelegasikan laporan periode UTC ke `tasks.Service.InsightsReport(userID, workspaceID, start, end)`.
- Batas arsitektur UI manage di `docs/requirements/private-app-ui/spec.md`: halaman React dan client API dimiliki modul `insights` dan dirender dalam satu SPA melalui `view/private-app.tsx`.

## 2. Goals and success measures

- Pengguna dapat membaca **Lead Time** (median dan P85), **On-Time Delivery Rate**, dan **Workload per Assignee** untuk workspace dan periode UTC yang dipilih langsung di **Tugas > Wawasan**.
- Tidak ada angka nol palsu: bila tidak ada task yang memenuhi syarat (mis. tidak ada task selesai atau tidak ada task dengan `due_date`), nilai ditampilkan sebagai tidak tersedia (`null` / `—`) dengan alasan eksplisit.
- Mengikuti pola otorisasi workspace, tenant isolation, dan notifikasi data sintetis yang sudah ada di modul `insights`.

## 3. Scope and non-goals

**Scope (in):**
- Endpoint API baru di modul `insights` untuk laporan ringkasan **Delivery & Workload** (workspace + rentang tanggal UTC `start`/`end`, default 30 hari terakhir seperti Ringkasan).
- Perhitungan berbasis record task (termasuk subtask sebagai item tersendiri) tanpa skema tabel/migrasi baru:
  - **Lead Time**: durasi `completed_at - created_at` untuk task yang selesai dalam periode.
  - **On-Time Delivery Rate**: persentase task selesai dalam periode yang memiliki `due_date` dan `completed_at <= akhir hari UTC due_date`.
  - **Workload per Assignee**: jumlah task aktif saat ini dan jumlah task selesai dalam periode per penanggung jawab (termasuk baris eksplisit untuk task belum ditugaskan).
- Tampilan section/panel di halaman **Wawasan** (`/insights`) dengan ringkasan kartu + tabel teks yang aksesibel (tidak hanya warna).
- Pembaruan manual bilingual di `internal/modules/insights/manual/{id,en}/manual.md`.

**Non-goals (out):**
- Tidak membuat proyeksi baru atau backfill riwayat status.
- Tidak menggunakan story point (tetap berbasis record task).
- Tidak menambah halaman SPA baru atau mengubah shell/router `private-app-ui`.
- Tidak mengubah rumus `Throughput`, `Median cycle time`, `Velocity`, atau `Penyelesaian Sprint` yang sudah ada.

## 4. Actors and workflows

- **Pengguna terautentikasi dengan akses workspace** membuka **Tugas > Wawasan** (`/insights`), memilih workspace dan periode (`7`, `14`, `30` hari, atau `Kustom`), lalu melihat panel **Lead Time**, **On-Time Delivery Rate**, dan **Workload per Assignee** diperbarui sesuai filter tersebut.

## 5. Requirements

### FR-01 [Must] Lead Time (Median & P85)
- Service harus memilih task (aktif maupun terarsip) dalam workspace yang memiliki `created_at` valid dan `completed_at` valid berada di dalam rentang UTC `[start, end]` inklusif (tanggal kalender UTC).
- Durasi lead time setiap task dihitung dalam detik (atau jam/hari saat ditampilkan) sebagai `completed_at - created_at`. Task dengan `completed_at < created_at` harus diabaikan dari sampel.
- Output harus menyertakan `sample_count`, `median_seconds` (`null` jika `sample_count == 0`), dan `p85_seconds` (`null` jika `sample_count == 0`, persentil ke-85 menggunakan metode nearest-rank pada sampel terurut naik).

### FR-02 [Must] On-Time Delivery Rate
- Dari himpunan task yang selesai dalam rentang UTC `[start, end]`, service harus memilih task yang memiliki `due_date` tidak kosong.
- Sebuah task dihitung **tepat waktu** jika `completed_at <= akhir hari UTC dari due_date` (`23:59:59.999999999Z`).
- Output harus menyertakan `eligible_count`, `on_time_count`, `late_count` (`eligible_count - on_time_count`), dan `on_time_rate_pct` (`on_time_count / eligible_count * 100`, atau `null` jika `eligible_count == 0`).

### FR-03 [Must] Workload per Assignee
- Service harus mengelompokkan **task aktif** (belum diarsipkan) saat ini berdasarkan `assignee_id` (dan menampilkan nama/label pengguna jika tersedia di repo pengguna; bila tidak ada, fallback ke ID atau label belum ditugaskan).
- Setiap baris assignee harus menyertakan: `assignee_id` (`null` atau `""` untuk belum ditugaskan), `assignee_label`, `active_count`, `overdue_count` (task aktif yang belum selesai dan melewati `due_date` saat ini), serta `completed_in_period_count` (task milik assignee tersebut yang `completed_at` berada dalam `[start, end]`).
- Baris diurutkan menurun berdasarkan `active_count`, lalu `completed_in_period_count`, dengan baris **Belum ditugaskan** tetap ditampilkan jika memiliki minimal 1 task aktif atau selesai dalam periode.

### FR-04 [Must] Penanda data sintetis & state kosong
- Respons harus menyertakan `includes_synthetic_starter_activity: true` jika ada task yang berkontribusi pada metrik tersebut yang memiliki `SyntheticStarterActivity == true`.
- UI harus membedakan secara jelas nilai **0%** / **0** (data tersedia) dari **Tidak tersedia (`—`)** (tidak ada sampel memenuhi syarat).
- Jika pemuatan API gagal, UI harus menampilkan pesan error dan tidak menampilkan angka nol palsu.

### NFR-01 [Must] Akses, isolasi tenant, dan konsistensi
- Endpoint harus memvalidasi sesi pengguna dan kepemilikan/akses workspace melalui `workspaces.Service.GetWorkspace(userID, workspaceID)` sebelum membaca task.
- Semua batas hari dan perbandingan tanggal harus dihitung dalam UTC.
- Format teks pada tabel harus cukup jelas dibaca tanpa bergantung semata pada warna.

## 6. Data, interfaces, and constraints

- **Endpoint API (baru):** `GET /api/insights/delivery-workload?workspace_id=<id>&start=<YYYY-MM-DD>&end=<YYYY-MM-DD>` (mengikuti pola query dan auth di `internal/modules/insights/handler.go`).
- **Struktur respons JSON:**
  ```json
  {
    "workspace_id": "...",
    "start": "2026-11-20",
    "end": "2026-12-19",
    "lead_time": {
      "sample_count": 0,
      "median_seconds": null,
      "p85_seconds": null
    },
    "on_time_delivery": {
      "eligible_count": 0,
      "on_time_count": 0,
      "late_count": 0,
      "on_time_rate_pct": null
    },
    "workload": [
      {
        "assignee_id": "",
        "assignee_label": "Unassigned",
        "active_count": 0,
        "overdue_count": 0,
        "completed_in_period_count": 0
      }
    ],
    "includes_synthetic_starter_activity": false,
    "generated_at": "2026-12-19T10:00:00Z"
  }
  ```
- **Batas repo:** tidak ada perubahan skema SQLite atau migrasi. Reuse `tasks.Repository` dan `workspaces.Service`.

## 7. Decisions, assumptions, risks, and open questions

- **Asumsi:** `completed_at` pada record task saat ini merepresentasikan waktu penyelesaian yang dipakai juga oleh `flow_service.go`.
- **Risiko:** Jika task pernah dibuka kembali lalu diselesaikan ulang, `completed_at` bisa mencerminkan penyelesaian terbaru (bukan pertama kali selesai). Ini berbeda dari `Throughput` yang memakai proyeksi riwayat status; dicatat jelas di manual.
- **Pertanyaan terbuka (perlu konfirmasi sebelum eksekusi jika diinginkan berubah):**
  1. Apakah ketiganya digabung di satu halaman `/insights` (Ringkasan), atau dipisah menjadi sub-rute `/insights/delivery-workload`? (Rekomendasi default spec ini: section di `/insights`.)
  2. Apakah untuk Lead Time & On-Time Delivery ingin menggunakan `completed_at` langsung dari record task (tanpa proyeksi baru) agar ringan? (Rekomendasi default spec ini: ya.)

## 8. Acceptance criteria

- **AC-01 (covers FR-01):** Given workspace berisi task selesai dalam `[start, end]` dengan `created_at` valid, When `GET /api/insights/delivery-workload` dipanggil, Then `lead_time.sample_count`, `median_seconds`, dan `p85_seconds` sesuai dengan kalkulasi nearest-rank dalam detik.
- **AC-02 (covers FR-01):** Given tidak ada task selesai dalam `[start, end]` (atau `completed_at < created_at`), When endpoint dipanggil, Then `lead_time.sample_count == 0`, `median_seconds == null`, dan `p85_seconds == null`.
- **AC-03 (covers FR-02):** Given task selesai dengan `due_date` yang berakhir di hari UTC yang sama atau lebih lambat dari `completed_at`, When endpoint dipanggil, Then task dihitung dalam `on_time_count`; task yang melewati akhir hari UTC `due_date` dihitung dalam `late_count`.
- **AC-04 (covers FR-02):** Given tidak ada task selesai dengan `due_date`, When endpoint dipanggil, Then `eligible_count == 0` dan `on_time_rate_pct == null` (UI menampilkan `—`, bukan `0%`).
- **AC-05 (covers FR-03):** Given ada task aktif yang ditugaskan ke beberapa pengguna dan task belum ditugaskan, When endpoint dipanggil, Then `workload` menampilkan jumlah `active_count`, `overdue_count`, dan `completed_in_period_count` per assignee termasuk baris belum ditugaskan, terurut menurun berdasarkan `active_count`.
- **AC-06 (covers FR-04, NFR-01):** Given pengguna tidak punya akses ke workspace, When endpoint dipanggil, Then respons ditolak (`403`/`404` sesuai `workspaces.Service.GetWorkspace`). Given task sintetis berkontribusi, Then `includes_synthetic_starter_activity == true`.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Tambah `delivery_workload_service.go` dan unit test `delivery_workload_service_test.go` di `internal/modules/insights/` | Approval spec | AC-01..AC-06 |
| T2 | Tambah handler dan route `GET /api/insights/delivery-workload` di `handler.go` dan `routes.go` beserta test handler | T1 | AC-01..AC-06 |
| T3 | Tambah section UI **Lead Time**, **On-Time Delivery Rate**, dan **Workload per Assignee** di view modul `insights` | T2 | Manual/browser check & AC-04, AC-06 |
| T4 | Perbarui manual bilingual `internal/modules/insights/manual/{id,en}/manual.md` | T3 | Review dokumen |

## 10. Validation, rollout, and operations

- Jalankan `go test ./internal/modules/insights/...` setelah T1–T2.
- Verifikasi visual dan state kosong/error di browser pada `/insights` setelah T3.
- Tidak memerlukan migrasi data atau flag rollout khusus karena hanya menambah endpoint baca dan panel UI read-only.
