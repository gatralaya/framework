# Panduan Wawasan

Buka **Tugas > Wawasan** untuk melihat ringkasan task dan metrik pada workspace
yang dipilih.

## Workspace dan periode

Pilih periode **7**, **14**, atau **30 hari**, atau gunakan **Kustom** untuk
memilih rentang hingga dua tahun. Periode dihitung dalam UTC.

## Snapshot

- **Task aktif:** task yang belum diarsipkan.
- **Belum ditugaskan:** task aktif tanpa penanggung jawab.
- **Terlambat:** task aktif yang belum selesai dan melewati tenggat.
- Daftar status menunjukkan jumlah task aktif per status.

## Metrik

- **Throughput** menghitung task yang pertama kali selesai dalam periode.
  Task yang dibuka kembali tidak dihitung dua kali.
- **Median waktu siklus** mengukur waktu dari pertama kali task keluar dari
  Todo hingga pertama kali selesai dalam periode. Subtask dihitung tersendiri.
- Grafik menampilkan jumlah task yang selesai setiap hari.

Akun baru memiliki riwayat task contoh; pemberitahuan muncul jika periode
mencakup data tersebut. Akun lama tidak mendapat data contoh secara surut.

Jika riwayat status tidak tersedia, halaman menyatakannya. Ini berbeda dari
throughput nol, yang berarti riwayat tersedia tetapi tidak ada task yang selesai.
**Proyeksi terakhir diperbarui** menunjukkan waktu pembaruan metrik.

## Created vs. Resolved & Weekly Throughput

Bagian ini menampilkan ringkasan mingguan jumlah task yang dibuat (*Created*) dibandingkan dengan task yang diselesaikan (*Resolved*), perubahan bersih backlog (*Net Backlog*), serta rata-rata *Weekly Throughput* pada halaman utama `/insights`.

## Lead Time, On-Time Delivery & Workload

Bagian ini pada `/insights` menampilkan tiga metrik berbasis record task (termasuk subtask) dalam rentang tanggal UTC yang dipilih:

- **Lead Time (Median & P85)**: waktu dari task dibuat (`created_at`) hingga selesai (`completed_at`). Jika tidak ada sampel valid dalam periode, nilai ditampilkan sebagai `—`.
- **On-Time Delivery Rate**: persentase task bertenggat yang selesai pada atau sebelum akhir hari UTC `due_date`. Jika tidak ada task bertenggat yang selesai, nilai ditampilkan sebagai `—`, bukan `0%`.
- **Workload per Assignee**: tabel jumlah task aktif saat ini, task aktif yang melewati tenggat (*Overdue*), dan task selesai dalam periode per penanggung jawab, termasuk baris **Unassigned** untuk task belum ditugaskan.

Metrik ini membaca `completed_at` langsung dari record task (bukan proyeksi riwayat status), sehingga task yang dibuka kembali dan diselesaikan ulang memakai waktu penyelesaian terbaru.

## Aging WIP & Stale Tasks

Bagian **Aging WIP & Stale Tasks** di halaman **Wawasan** (`/insights`) menampilkan:

- **Active WIP**: jumlah task aktif yang belum selesai (`done`) dan belum diarsipkan.
- **Median Age & Max Age**: umur median dan terlama sejak `updated_at` terakhir (fallback ke `created_at`).
- **Stale Tasks**: jumlah dan persentase task aktif yang tidak diperbarui minimal `7` hari (default `stale_days=7`), beserta daftar maksimal 10 task terlama.
