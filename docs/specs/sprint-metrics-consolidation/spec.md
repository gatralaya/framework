# Sprint Metrics Consolidation into `sprints` Module — Specification

**Status:** Approved
**Owner/approver:** Product owner (approved 2026-12-19)
**Updated:** 2026-12-19
**Related:** `internal/modules/sprints/`, `internal/modules/insights/`, `docs/requirements/private-app-ui/spec.md`

## 1. Problem and context

Saat ini metrik yang berkaitan langsung dengan sprint (**Burndown/Burnup**, **Velocity**, dan **Sprint Completion**) berada di modul `internal/modules/insights/`, sedangkan pengelolaan sprint berada di `internal/modules/sprints/`. Akibatnya:
- Pengguna harus berpindah dari menu **Sprint** ke **Wawasan** untuk melihat performa sprint.
- Modul `insights` menjadi terlalu gemuk padahal perannya adalah ringkasan/overview workspace (`overview`, `flow`, `delivery-workload`, `aging-wip`).

## 2. Goals and success measures

- Memindahkan seluruh metrik sprint (**Burndown/Burnup**, **Velocity**, **Sprint Completion**) beserta service, handler, route, UI, test, dan manualnya ke modul `internal/modules/sprints/`.
- Menyediakan sub-menu di bawah **Sprint** (`/sprints/burndown`, `/sprints/velocity`, `/sprints/completion`) sehingga navigasi metrik sprint menyatu dengan modul Sprint.
- Modul `insights` hanya menyimpan overview & metrik aliran/workload workspace (`overview`, `flow`, `delivery-workload`, `aging-wip`).

## 3. Scope and non-goals

**Scope (in):**
- **Backend (`internal/modules/sprints/`):**
  - Pindahkan `sprint_chart_service.go`, `velocity_service.go`, `sprint_completion_service.go` (beserta unit test & handler test terkait) dari `insights` ke `sprints`.
  - Tambah route API baru di `sprints`:
    - `GET /api/sprints/{sprint_id}/chart` (dan `/burndown` alias)
    - `GET /api/sprints/velocity`
    - `GET /api/sprints/completion`
  - Tambah route halaman di `sprints`:
    - `GET /sprints/burndown`
    - `GET /sprints/velocity`
    - `GET /sprints/completion`
- **Frontend (`internal/modules/sprints/view/` & `private-app` nav):**
  - Pindahkan komponen UI `SprintChartApp`, `VelocityApp`, `SprintCompletionApp` (beserta test) ke `internal/modules/sprints/view/`.
  - Tambahkan sub-menu di bawah **Sprint** pada navigasi aplikasi.
- **Cleanup (`internal/modules/insights/`):**
  - Hapus service, handler, route, dan komponen UI sprint metrics dari `insights`.
- **Manual:**
  - Pindahkan dokumentasi metrik sprint ke `internal/modules/sprints/manual/{id,en}/manual.md` dan rapikan manual `insights`.

**Non-goals (out):**
- Tidak mengubah rumus perhitungan *Burndown/Burnup*, *Velocity*, atau *Sprint Completion*.
- Tidak memindahkan metrik workspace (`overview`, `flow`, `delivery-workload`, `aging-wip`) keluar dari `insights`.

## 4. Acceptance criteria

- **AC-01:** Seluruh endpoint API & halaman metrik sprint berjalan di bawah `/sprints/*` dan `/api/sprints/*` milik modul `sprints`.
- **AC-02:** Sub-menu **Sprint** menampilkan akses ke *Burndown/Burnup*, *Velocity*, dan *Sprint Completion*.
- **AC-03:** Modul `insights` tidak lagi memuat kode/route metrik sprint, dan seluruh test `go test ./internal/modules/sprints/... ./internal/modules/insights/...` serta test UI Vitest lulus.

## 5. Implementation tasks

- **T1:** Pindahkan service & test (`sprint_chart_service`, `velocity_service`, `sprint_completion_service`) ke `internal/modules/sprints/`.
- **T2:** Daftarkan route & handler di `internal/modules/sprints/routes.go` dan `handler.go`, serta hapus dari `insights`.
- **T3:** Pindahkan komponen UI & test ke `internal/modules/sprints/view/` dan perbarui navigasi sub-menu Sprint.
- **T4:** Perbarui manual bilingual `sprints` & `insights`, jalankan seluruh test Go & Vitest, lalu lengkapi `handoff.md`.
