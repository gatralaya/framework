# Panduan Wawasan

Wawasan merangkum task dan metrik pada workspace yang dipilih.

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

## Burndown dan Burnup Sprint

Buka **Tugas > Wawasan > Ringkasan** untuk melihat ringkasan workspace yang
sudah ada. Untuk melihat chart sprint, buka **Tugas > Wawasan > Burnup &
Burndown**. Halaman terbuka dengan tab **Burndown** terpilih. Gunakan tab
**Burndown** dan **Burnup** untuk berpindah grafik, lalu pilih workspace dan
sprint yang ingin dibaca. Daftar sprint hanya berasal dari workspace yang
dipilih.

- **Burndown** menampilkan sisa task yang belum selesai pada akhir setiap hari
  UTC.
- **Burnup** menampilkan task yang sudah selesai dan total scope sprint pada
  akhir setiap hari UTC.
- Jumlah nol yang benar tetap ditampilkan sebagai angka 0.
- Jika riwayat proyeksi belum mencakup awal periode, hari sebelum batas
  riwayat ditandai “Tidak tersedia” dan tidak dianggap bernilai nol.
- Tabel data harian menampilkan nilai setiap tanggal beserta nilai yang tidak
  tersedia.
- Jika riwayat belum tersedia atau pemuatan chart gagal, halaman menampilkan
  status yang jelas dan tidak menggambar hasil nol palsu.
- Pemberitahuan menandai task awal sintetis jika chart sprint terpilih
  menyertakannya; pemberitahuan tidak muncul jika periode yang ditampilkan
  tidak mencakupnya.

## Velocity

Buka **Tugas > Wawasan > Velocity**, lalu pilih workspace. Halaman
menampilkan tren untuk semua sprint dalam workspace terpilih, dalam urutan
kronologis. Velocity adalah jumlah record task yang selesai, termasuk subtask
yang dihitung sebagai item tersendiri; velocity bukan story point.

Tanggal acuan adalah tanggal akhir sprint jika tersedia. Jika sprint belum
memiliki tanggal akhir, tanggal acuan menggunakan tanggal UTC saat laporan
dimuat, sehingga nilainya dapat berubah. Grafik batang menunjukkan jumlah task
selesai pada tanggal acuan. Tabel merinci nama dan periode sprint, tanggal
acuan, velocity, serta status riwayat untuk setiap sprint.

- Angka **0** berarti riwayat tersedia dan tidak ada task yang selesai pada
  tanggal acuan.
- **Tanggal acuan belum tiba** berarti tanggal akhir sprint masih di masa
  depan; velocity belum tersedia.
- **Riwayat belum tersedia** berarti tanggal acuan sudah tiba, tetapi proyeksi
  belum memiliki data untuk tanggal tersebut. Nilai ini bukan nol.
- **Proyeksi terakhir diperbarui** menunjukkan tanggal pembaruan data bila
  tersedia. Pesan **Data mungkin tertunda** menandakan pembaruan proyeksi
  mungkin belum selesai.
- Pemberitahuan menandai task contoh sintetis jika task tersebut berkontribusi
  pada velocity yang ditampilkan.

Data bersumber dari proyeksi chart sprint yang tersedia. Tidak ada backfill
otomatis untuk riwayat sebelum proyeksi mulai tersedia, sehingga nilai sprint
lama dapat tetap ditandai **Riwayat belum tersedia**.

## Penyelesaian Sprint

Buka **Tugas > Wawasan > Penyelesaian Sprint** pada rute
`/insights/sprint-completion`, lalu pilih workspace melalui pemilih
**Workspace** di header aplikasi. Halaman menampilkan persentase penyelesaian
untuk setiap sprint dalam workspace yang dipilih, dalam urutan kronologis.
Tujuannya adalah membandingkan hasil sprint dengan besarnya scope pada tanggal
acuan, bukan menilai pemenuhan komitmen awal.

Penyelesaian dihitung sebagai:

`completion_rate = completed / total_scope * 100`

`completed` dan `total_scope` menggunakan satuan record task, termasuk subtask.
Tanggal acuan adalah tanggal akhir sprint jika tersedia. Jika sprint tidak
memiliki tanggal akhir, tanggal acuan adalah tanggal UTC saat laporan dimuat,
sehingga nilainya dapat berubah. Penyebut **total_scope** adalah scope pada
tanggal acuan, bukan jumlah task yang dijanjikan pada awal sprint.

Grafik menampilkan satu hasil per sprint, sedangkan tabel menyediakan nama
sprint, periode, tanggal acuan, jumlah task selesai, total scope,
persentase, scope awal, reliabilitas komitmen, penambahan scope, pengurangan
scope, carryover, dan status dalam teks.

Jika `start_date` dan `end_date` tersedia serta riwayat proyeksi mencakup
kedua batas tanpa pembaruan tertunda, tabel juga menampilkan:

- **Scope awal**: jumlah record task unik di sprint pada akhir `start_date`.
- **Reliabilitas komitmen**: persentase `initial_scope` yang selesai pada atau
  sebelum akhir `end_date` (`null` jika `initial_scope` bernilai nol).
- **Penambahan / pengurangan scope**: transisi keanggotaan task masuk atau
  keluar sprint selama `[start_date, end_date]`.
- **Carryover**: task dari `initial_scope` yang masih belum selesai pada akhir
  `end_date`, termasuk jika dipindahkan keluar sprint.

Jika `start_date` atau `end_date` kosong, batas masih di masa depan, riwayat
belum lengkap, atau pembaruan proyeksi tertunda, metrik komitmen ini tidak
tersedia (`—`) dan alasan statusnya ditampilkan secara eksplisit.

- **0%** berarti riwayat tersedia, scope lebih dari nol, dan tidak ada task
  yang selesai pada tanggal acuan.
- **Scope sprint kosong** berarti riwayat tersedia tetapi `total_scope`
  bernilai nol, sehingga persentase adalah `null` dan tidak ditampilkan sebagai
  0%.
- **Tanggal acuan belum tiba** berarti tanggal akhir sprint masih di masa
  depan. Selesai, scope, dan persentase belum tersedia dan tidak boleh dibaca
  sebagai nol.
- **Riwayat belum tersedia** berarti tanggal acuan sudah tiba tetapi proyeksi
  belum mencakup tanggal tersebut. Nilai tersebut bukan nol.
- **Data mungkin tertunda** berarti pembaruan proyeksi mungkin belum selesai.
  **Proyeksi terakhir diperbarui** dan awal riwayat ditampilkan jika metadata
  tersebut tersedia.

Riwayat sebelum proyeksi tersedia tidak dibackfill. Jika workspace tidak
memiliki sprint, halaman menampilkan state kosong; kegagalan pemuatan API
menampilkan error, bukan persentase nol. Semua status dan nilai tersedia dalam
tabel teks serta tidak hanya dibedakan dengan warna.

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
