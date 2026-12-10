# Keputusan produk Subtask pada Tasks — SUB-01

Status: **Disetujui pengguna** (2026-12-10). Semua rekomendasi pada §7 proposal
`subtasks.md` diterima tanpa perubahan. Dokumen ini adalah sumber keputusan untuk
implementasi SUB-02 sampai SUB-08.

## Keputusan final

| Topik | Keputusan |
|---|---|
| Kedalaman | Maksimal satu tingkat: task → subtask. Subtask tidak boleh memiliki subtask. |
| Kelengkapan subtask | Task mandiri penuh: judul, detail, status/grup, tanggal mulai/tenggat, dan assignee sendiri. Bukan checklist ringan. |
| Board/List | Subtask tampil sebagai kartu/baris sendiri pada grup statusnya, dan juga terdaftar di detail parent dengan penanda judul parent. |
| Progres parent | Tampilkan `selesai/total` dari grup `is_done`; status parent tetap independen, tidak berubah otomatis. Task tanpa subtask tidak menampilkan indikator. |
| Hapus parent | Tolak penghapusan parent selama masih memiliki subtask. Subtask dihapus satu per satu oleh pengguna. |
| Arsip | Tiap task diarsipkan/dipulihkan secara independen; relasi `parent_task_id` tetap ada. |
| Status awal | Subtask baru masuk grup `todo`, tidak menyalin status parent. |
| Assignment awal | Subtask baru tidak memiliki assignee secara default; assignee boleh dipilih saat pembuatan atau setelahnya, tetapi tidak pernah diwarisi otomatis dari parent. |

## Kriteria penerimaan (checklist koordinator)

- [x] SUB-02 — `parent_task_id` opsional di model/API type; skema collection kompatibel dengan record lama; indeks pencarian berdasarkan workspace + parent; tes repository untuk relasi dan pencarian anak.
- [x] SUB-03 — `POST /{username}/api/tasks` menerima `parent_task_id` opsional; menolak parent tidak ada, diarsipkan, lintas workspace, dan subtask; otorisasi membership tetap berlaku; list memuat relasi + metadata `parent`; `PATCH` tidak mengubah parent; tes service/handler lulus.
- [x] SUB-04 — Modal detail parent menampilkan daftar/empty state, progres `selesai/total`, create/edit/status/assignment, serta error/loading/busy state; aksi tambah tidak tersedia pada subtask.
- [x] SUB-05 — Kartu/baris subtask mengikuti statusnya sendiri, menampilkan penanda + judul parent, drag/reorder/status actions tetap berfungsi, progres tidak menduplikasi sumber data.
- [x] SUB-06 — Hapus parent ditolak bila masih ada subtask; arsip/restore independen dan relasi tidak rusak; perilaku atomik dan aman terhadap hak akses; tes lifecycle lulus.
- [x] SUB-07 — Semua label, error, empty state, dan aksi tersedia di `locales/id.json` dan `locales/en.json`; manual `id`/`en` modul tasks menjelaskan workflow subtask.
- [x] SUB-08 — Tes backend/frontend + skenario integrasi/E2E lulus; Board/List/Archive tidak regresi; `make lint`, `make test`, dan `bun run e2e` exit 0.

## Batas MVP

Tidak termasuk hierarki tanpa batas, dependency antar-task, gantt/roadmap,
checklist tanpa status, otomasi status, notifikasi, time tracking, komentar, audit
trail, pemindahan subtask ke workspace lain, atau perubahan relasi lewat update.
Tidak memodifikasi bundle hasil build secara langsung; bundle dibangun dari source.
