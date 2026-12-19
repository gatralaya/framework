# Sprint

Sprint mengelompokkan task aktif dalam workspace. Pilih workspace dari
switcher di atas navigasi kiri.

## Membuat dan mengelola sprint

Buka **Sprint > Kelola Sprint** untuk mengelola sprint. Buat sprint dengan nama
dan, jika perlu, tanggal mulai serta selesai. Tanggal
selesai tidak boleh lebih awal dari tanggal mulai. Gunakan **Ubah** untuk
mengedit atau **Hapus** untuk menghapus sprint. Menghapus sprint melepaskan
task dari sprint, tetapi tidak menghapus task.

## Memindahkan task

Backlog adalah tampilan task aktif berstatus **Belum dikerjakan** yang belum
masuk sprint, bukan sprint tersendiri. Buat task dari header Backlog atau
sprint. Pindahkan task dan subtask dengan drag-and-drop atau pemilih sprint.
Task yang dikembalikan ke Backlog berstatus **Belum dikerjakan**; statusnya
tidak dapat diubah sampai dimasukkan ke sprint.

Gunakan menu avatar untuk memilih atau menghapus penanggung jawab. Task arsip
tidak ditampilkan dan mempertahankan sprint-nya saat dipulihkan.

## Sprint awal akun baru

Workspace personal akun baru berisi lima sprint contoh, termasuk sprint
selesai, sprint berjalan, dan sprint mendatang. Sprint mendatang dan riwayat
yang belum tersedia ditampilkan sebagai belum tersedia; sistem tidak mengisi
hasil sebagai nol atau menyatakan task masa depan sudah selesai. Percobaan
ulang onboarding tidak mengubah nama, tanggal, atau keanggotaan yang sudah
diubah atau dihapus pengguna.

## Metrik Sprint (Burndown/Burnup, Velocity, Sprint Completion)

Metrik sprint kini tersedia di bawah modul **Sprint**:
- **Burndown / Burnup**: `/sprints/burndown` (`GET /api/sprints/{sprint_id}/chart`)
- **Velocity**: `/sprints/velocity` (`GET /api/sprints/velocity`)
- **Sprint Completion**: `/sprints/completion` (`GET /api/sprints/completion`)
