# Plan — Spesifikasi

**Status:** Approved
**Pemilik/approver:** Pemilik permintaan
**Diperbarui:** 2026-12-12
**Terkait:** Gambar referensi yang diberikan; [`Task`](../../../internal/modules/tasks/model.go), [`Sprint`](../../../internal/modules/sprints/model.go), modul [`sprints`](../../../internal/modules/sprints), dan pola registrasi menu/modul framework.

## 1. Masalah dan konteks

Modul Tasks saat ini menampilkan pekerjaan dalam tampilan Board, List, dan
Archive. Tampilan tersebut menampilkan status serta tanggal task, tetapi belum
menunjukkan hubungan waktu antar-task. Pengguna belum dapat melihat dengan
cepat task mana yang overlap, task mana yang harus dilakukan lebih dulu, atau
apakah task dijadwalkan dalam konteks workspace dan sprint.

Fitur baru **Plan** ditambahkan sebagai item menu navigasi utama, bukan sebagai
tab pada Tasks. Halaman Plan membaca seluruh sprint yang sudah dibuat pada
workspace aktif dan menampilkan setiap sprint sebagai baris utama pada sisi kiri
chart. Setiap sprint dapat dibuka untuk menampilkan task-task yang berada di
dalamnya. Jika pengguna telah membuat sprint bernama **Sprint2**, baris Sprint2
harus dapat dibuka untuk menampilkan task yang sudah ditambahkan ke Sprint2,
bukan daftar task buatan baru atau task dari sprint lain.

Gambar referensi menunjukkan chart Gantt:

- daftar sprint dan task bernomor di sisi kiri;
- timeline horizontal dengan kolom tanggal/periode;
- batang berwarna teal yang menunjukkan interval sprint dan task;
- panah dependency berwarna pink dari task pendahulu ke task penerus;
- grid yang menjaga posisi label task tetap sejajar dengan batangnya.

Model task saat ini sudah memiliki `started_at` dan `due_date`
([`model.go`](../../../internal/modules/tasks/model.go)), tetapi belum memiliki
kontrak dependency task yang eksplisit. Chart tidak boleh membuat dependency
berdasarkan field yang tidak berkaitan.

## 2. Tujuan dan ukuran keberhasilan

- Pengguna dapat membuka menu **Plan** dari navigasi utama dan memahami jadwal
  task aktif pada workspace yang dipilih.
- Chart mempertahankan workspace aktif dan menggunakan data sprint/task yang
  sudah ada.
- Nama sprint/task, interval jadwal, dan panah dependency tetap sejajar serta mudah
  dibaca pada ukuran desktop normal.
- Pengguna dapat menggeser batang task dan sprint pada timeline untuk mengubah
  tanggal mulai dan jatuh tempo masing-masing secara bersamaan.
- Penggeseran task tidak mengubah status, relasi sprint, judul, atau dependency
  task.
- Penggeseran sprint tidak mengubah task yang berada di dalam sprint.
- Bukti keberhasilan yang dapat diamati: pengguna membuka Plan, melihat sprint
  yang sudah dibuat seperti Sprint2, membuka sprint tersebut, melihat task aktif
  sprint sebagai baris anak, melihat tanggal mulai/jatuh tempo yang valid sebagai
  batang task, dan
  melihat panah dependency hanya jika relasi pendahulu/penerus yang valid
  tersedia.
- Belum ada target numerik untuk performa atau adopsi.

## 3. Scope dan non-goal

### Dalam scope

- Item menu navigasi utama baru bernama **Plan**.
- Halaman/modul Plan yang terpisah dari tab Board/List/Archive Tasks.
- Semua sprint yang sudah dibuat pada workspace aktif.
- Baris sisi kiri berisi sprint dan, setelah dibuka, task aktif miliknya.
- Expand/collapse per sprint untuk menampilkan atau menyembunyikan task.
- Batang durasi sprint dan batang task yang mengikuti tanggal masing-masing.
- Menggeser batang task secara horizontal untuk memindahkan jadwal task.
- Menggeser batang sprint secara horizontal untuk memindahkan durasi sprint.
- Pembaruan otomatis `started_at` dan `due_date` setelah batang task digeser.
- Pembaruan otomatis `start_date` dan `end_date` setelah batang sprint digeser.
- Sinkronisasi ulang batang task, batang sprint, dan panah dependency setelah
  jadwal berhasil disimpan.
- Tabel sprint/task di kiri dan grid timeline yang dapat di-scroll di kanan.
- Satu batang teal untuk setiap task aktif yang memiliki interval jadwal
  yang dapat digunakan.
- Garis grid horizontal dan vertikal dengan tinggi baris yang sejajar.
- Panah dependency antar-task jika data dependency yang valid tersedia.
- Scope workspace dan sprint yang konsisten dengan modul Sprints/Tasks.
- State loading, empty, tanpa tanggal, error, dan tanpa hasil.
- Wording Bahasa Indonesia/Inggris serta semantic chart yang dapat diakses.
- Component test terfokus dan quality gate repository.

### Di luar scope

- Mengubah status, sprint, judul, atau dependency melalui batang chart.
- Mengubah durasi task dengan resize/menarik ujung batang.
- Membuat, menghapus, atau mengurutkan ulang task dari tampilan Gantt.
- Modul chart umum baru di luar Tasks.
- Mengubah perilaku Board, List, atau Archive.
- Mengganti routing URL atau konteks workspace Tasks/Sprints yang sudah ada.
- Menambah relasi dependency ke model task kecuali keputusan terbuka
  menyetujui kontrak tersebut.
- Menampilkan task terarsip atau data task dari workspace lain.
- Export Gantt, printing, PDF, preset zoom, atau pengaturan timeline
  permanen milik pengguna.

## 4. Aktor dan alur pengguna

### Aktor

- **Anggota workspace:** anggota aktif dari workspace yang dipilih.
- **Sprint yang sudah dibuat:** sprint milik workspace aktif, misalnya
  Sprint2, yang ditampilkan pada Plan.
- **Data/API task/sprint:** API Tasks/Sprints yang sudah ada dan, jika
  disetujui, kontrak dependency.

### Alur utama

1. Anggota membuka menu **Plan** dari navigasi utama.
2. Anggota memilih workspace.
3. Chart memuat seluruh sprint milik workspace aktif.
4. Anggota membuka Sprint2 untuk melihat task-tasknya.
5. Anggota dapat membuka atau menutup sprint lain dengan perilaku yang sama.
6. Chart menghitung rentang timeline dari tanggal sprint/task yang terlihat.
7. Chart menampilkan baris sprint, baris task anak, dan batang yang sesuai
   dengan tanggal masing-masing; relasi dependency yang valid
   ditampilkan sebagai panah.
8. Anggota dapat menggeser batang task atau sprint secara horizontal.
9. Plan memperbarui tanggal mulai dan jatuh tempo dengan delta waktu yang sama,
   lalu menyimpan task melalui API Tasks atau sprint melalui API Sprints.
10. Setelah berhasil, chart memperbarui posisi batang task/sprint dan panah
    dependency.
11. Anggota dapat melakukan scroll timeline secara horizontal dan vertikal
   jika chart melebihi viewport.
12. Anggota dapat berpindah ke menu atau workspace lain tanpa chart
   mengubah data task.

### Alur alternatif dan edge case

- Task tidak memiliki `started_at` maupun `due_date`: task tetap ditampilkan
  dalam daftar, tetapi tidak memiliki batang.
- Task hanya memiliki `started_at`: task ditampilkan dengan batang yang
  akhir waktunya menggunakan fallback tanggal yang disetujui pada keputusan
  terbuka.
- Task hanya memiliki `due_date`: task ditampilkan dengan batang yang awal
  waktunya menggunakan fallback tanggal yang disetujui pada keputusan
  terbuka.
- Task memiliki interval tanggal yang tidak valid atau terbalik: task
  tidak mendapat batang dan menampilkan state “tanggal tidak tersedia”.
- Sprint memiliki hanya satu tanggal atau interval tanggal yang tidak valid:
  sprint tetap ditampilkan, tetapi tidak memiliki batang durasi.
- Dependency mengacu ke task yang tidak terlihat, terarsip, lintas workspace,
  atau tidak ada: panah tidak ditampilkan.
- Tidak ada task aktif pada suatu sprint: sprint tetap ditampilkan, tetapi
  tidak memiliki baris task anak dan menampilkan state tanpa task.
- Sprint yang sudah dibuat dapat dibuka dan ditutup; task anak hanya muncul
  ketika sprint tersebut dibuka.
- Batang sprint menggunakan `start_date` dan `end_date` milik sprint.
- Task anak memiliki batang sendiri yang posisinya mengikuti
  `started_at`/`due_date` task tersebut.
- Sprint memiliki batang sendiri yang posisinya mengikuti `start_date`/`end_date`
  sprint tersebut.
- Pengguna menggeser batang task: tanggal mulai dan jatuh tempo task berubah
  dengan jumlah hari/periode yang sama sehingga durasi task tidak berubah.
- Pengguna menggeser batang sprint: tanggal mulai dan jatuh tempo sprint berubah
  dengan jumlah hari/periode yang sama sehingga durasi sprint tidak berubah.
- Pengguna menekan tombol keyboard pada batang task atau sprint: durasi dapat
  dipindahkan satu periode timeline ke kiri atau kanan sebagai alternatif drag.
- Penyimpanan jadwal gagal: batang dan tanggal task dikembalikan ke nilai
  sebelumnya, lalu error yang dilokalisasi ditampilkan.
- Task aktif ada, tetapi tidak ada task yang memiliki tanggal yang dapat
  digunakan: chart tetap menampilkan baris task dan state “tidak ada jadwal”.

## 5. Requirement

### FR-01 [Harus] Menambahkan menu dan halaman Plan

Framework harus mendaftarkan item menu navigasi utama bernama **Plan**. Plan
harus membuka halaman/modul terpisah yang menggunakan namespace pengguna,
konteks workspace, dan pola navigasi yang sudah ada. Membuka Plan tidak boleh
melakukan full-page reload jika host SPA sudah mendukung navigasi client-side.

### FR-02 [Harus] Membatasi data chart berdasarkan workspace dan sprint

Plan hanya boleh menampilkan sprint dan task aktif milik workspace yang sedang
aktif. Chart tidak boleh menampilkan task terarsip, task backlog, atau task dari
workspace lain. Chart tidak boleh mengubah workspace atau data sprint/task.

### FR-02A [Harus] Menampilkan task dari sprint yang sudah dibuat

Setiap sprint pada sisi kiri chart harus berasal dari sprint yang sudah dibuat
dan masih berada pada workspace aktif. Sprint bernama **Sprint2** harus dapat
dibuka untuk menampilkan task aktif yang sudah terhubung ke Sprint2. Plan tidak
boleh membuat sprint atau task baru hanya untuk mengisi chart.

### FR-02B [Harus] Menampilkan hierarchy Sprint → Task

Chart harus menampilkan sprint sebagai baris induk dan task aktif miliknya
sebagai baris anak. Sprint harus memiliki kontrol expand/collapse yang dapat
digunakan dengan keyboard. Ketika sprint dibuka, task anak harus muncul di
bawah sprint dengan indentasi yang jelas. Ketika sprint ditutup, task anak
harus disembunyikan tanpa mengubah data task atau sprint.

### FR-03 [Harus] Menampilkan baris sprint/task yang sejajar

Chart harus menampilkan satu baris untuk setiap sprint yang terlihat dan satu
baris untuk setiap task anak yang dibuka. Setiap baris harus berisi nama sprint
atau judul task serta nomor yang stabil. Label baris dan batang timeline yang
sesuai harus berada pada posisi vertikal serta tinggi baris yang sama. Judul
yang panjang harus tetap dapat diakses dan tidak boleh bertumpuk dengan baris
lain.

### FR-04 [Harus] Menampilkan batang jadwal sprint dan task

Untuk sprint dengan `start_date` dan `end_date` yang valid, chart harus
menampilkan satu batang teal sprint. Untuk task dengan interval jadwal yang
valid, chart harus menampilkan satu batang teal task sendiri. Posisi horizontal
dan lebarnya harus proporsional terhadap tanggal masing-masing di dalam
timeline yang terlihat. Batang sprint dan task harus mempertahankan urutan
waktu serta tidak boleh terpotong oleh area label.

### FR-04A [Harus] Menggeser batang task untuk mengubah jadwal

Batang task harus dapat digeser secara horizontal pada timeline. Saat drag
dimulai, Plan harus menyimpan nilai `started_at` dan `due_date` awal. Saat drag
berakhir, Plan harus mengubah kedua tanggal dengan delta waktu yang sama.
Durasi task harus tetap sama; hanya posisi jadwal yang berpindah.

Perubahan harus disnap ke satuan periode timeline yang sedang aktif. Jika
timeline menggunakan hari atau minggu, perubahan harus dihitung dalam satuan
tersebut. Waktu dalam hari harus dipertahankan bila field task menyimpan waktu
lebih detail daripada tanggal.

Batang task tidak boleh mengubah status, sprint, judul, assignee, dependency,
atau field task lain.

### FR-04B [Harus] Menggeser batang sprint untuk mengubah durasi

Batang sprint harus dapat digeser secara horizontal pada timeline. Saat drag
dimulai, Plan harus menyimpan nilai `start_date` dan `end_date` awal. Saat drag
berakhir, Plan harus mengubah kedua tanggal dengan delta waktu yang sama.
Durasi sprint harus tetap sama; hanya posisi jadwal sprint yang berpindah.

Perubahan harus disnap ke satuan periode timeline yang sedang aktif. Drag sprint
tidak boleh mengubah tanggal task, nama sprint, workspace, atau field sprint
lain. Sprint tanpa `start_date` atau `end_date` tidak memiliki batang yang dapat
digeser sampai kedua tanggal tersedia.

### FR-05 [Harus] Menghitung rentang timeline yang dapat digunakan

Chart harus menentukan timeline dari tanggal sprint/task yang terlihat.
Rentang harus mencakup tanggal mulai paling awal dan tanggal jatuh tempo paling
akhir, ditambah padding periode yang dilokalisasi di kedua ujung. Kolom periode
harus menggunakan satuan dan format label yang konsisten. Chart tidak boleh
menampilkan rentang kosong atau terbalik.

### FR-06 [Harus] Menampilkan panah dependency

Jika data dependency tersedia dan disetujui, chart harus menampilkan panah
pink berarah dari task pendahulu ke task penerus. Panah harus sejajar dengan
ujung batang pendahulu dan awal batang penerus. Dependency hanya boleh
ditampilkan jika kedua task terlihat dalam scope chart dan memiliki interval
batang yang valid. Relasi yang tidak valid, hilang, terarsip, lintas workspace,
atau circular tidak boleh menghasilkan panah.

### FR-07 [Harus] Menyediakan state chart

Tampilan Plan harus menampilkan:

- state loading saat data task sedang dimuat;
- empty state Plan jika workspace tidak memiliki sprint;
- state “tidak ada task” yang dilokalisasi jika satu sprint tidak memiliki task
  aktif;
- state “tidak ada jadwal” yang dilokalisasi jika sprint/task aktif ada tetapi
  tidak ada durasi yang memiliki interval valid;
- state error yang dilokalisasi jika data chart tidak dapat dimuat.

Chart tidak boleh menampilkan error state sebagai chart kosong yang berhasil.

### FR-08 [Harus] Menyimpan perubahan jadwal task dan sprint

Setelah pengguna menjatuhkan batang task, Plan harus mengirim perubahan
`started_at` dan `due_date` ke API Tasks yang sudah ada. Setelah pengguna
menjatuhkan batang sprint, Plan harus mengirim perubahan `start_date` dan
`end_date` ke API Sprints yang sudah ada. Plan harus menampilkan state menyimpan
dan tidak boleh menyatakan perubahan berhasil sebelum API mengembalikan respons
sukses.

Jika API gagal, Plan harus mengembalikan batang task/sprint dan nilai tanggal ke
nilai sebelum drag, menampilkan error yang dilokalisasi, dan tidak mengubah
field lain. Jika API berhasil, Plan harus memperbarui task/sprint lokal dan
menghitung ulang posisi batang task/sprint serta panah dependency.

Perubahan melalui keyboard harus menggunakan delta satu periode timeline:
panah kiri memindahkan jadwal task/sprint lebih awal dan panah kanan memindahkan
jadwal task/sprint lebih akhir. Perubahan keyboard harus mengikuti aturan
penyimpanan dan rollback yang sama seperti drag.

Expand/collapse sprint hanya mengubah tampilan hierarchy dan tidak mengubah
data sprint atau task.

### FR-09 [Harus] Menjaga aksesibilitas dan lokalisasi

Semua wording UI chart harus menggunakan sistem locale Indonesia/Inggris yang
ada. Chart harus menyediakan padanan teks untuk judul task, jadwal, dan
informasi dependency. Kontrol expand/collapse sprint harus menyampaikan nama
sprint serta state terbuka/tutup. Pengguna keyboard harus dapat melakukan scroll
timeline serta menjangkau tautan detail task yang sudah ada. Garis grid dan
panah dekoratif tidak boleh diumumkan sebagai kontrol mandiri.

### FR-10 [Harus] Menjaga perilaku chart tetap responsif

Chart harus tetap dapat digunakan pada ukuran desktop dan tidak boleh
memperlebar viewport horizontal halaman melebihi layout aplikasi yang sudah ada.
Kolom label task dan timeline harus mendukung scrolling independen atau
terkoordinasi sambil menjaga label dan batang tetap sejajar. Chart tidak boleh
menyembunyikan label task saat timeline di-scroll.

### NFR-01 [Seharusnya] Menghindari re-render chart yang tidak perlu

Chart harus menghitung timeline dan layout baris hanya jika data input chart
atau pengaturan tampilan berubah. Re-render chart tidak boleh mengambil ulang
data task kecuali mekanisme refresh Plan yang sudah ada memang membutuhkannya.

### NFR-02 [Seharusnya] Mempertahankan perilaku yang sudah ada

Halaman Plan tidak boleh menyebabkan regresi pada Board, List, Archive,
pergantian workspace, CRUD task, pencarian, filter sprint, atau perilaku URL
yang sudah ada.

## 6. Data, interface, dan batas teknis

- Chart harus menggunakan bentuk respons API Tasks/Sprints yang sudah ada.
- `Task.started_at`/`Task.due_date` dan `Sprint.start_date`/`Sprint.end_date`
  adalah field tanggal yang tersedia untuk menghitung batang.
- Chart tidak boleh menyimpulkan dependency dari `parent_task_id`, karena
  field tersebut menunjukkan hierarki parent/subtask, bukan kontrak
  pendahulu/penerus.
- Chart harus mengirim perubahan `started_at`/`due_date` melalui API update task
  dan perubahan `start_date`/`end_date` melalui API update sprint yang sudah ada.
  Chart tidak boleh mengubah field lain atau relasi dependency.
- Route Plan harus menggunakan namespace pengguna yang sudah ada. Parameter
  `workspace` harus tetap kanonis serta mempertahankan workspace yang sedang
  aktif.
- Chart harus menggunakan i18n key yang sudah ada atau menambahkan key
  Indonesia/Inggris yang berpasangan. Wording yang terlihat pengguna tidak
  boleh di-hardcode.
- Library chart boleh digunakan hanya jika tetap mempertahankan label task,
  grid timeline, panah, scrolling, aksesibilitas, dan lokalisasi yang
  diwajibkan. Library merupakan pilihan implementasi, bukan requirement produk.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

### Keputusan yang sudah ditetapkan

1. **Lokasi chart:** Plan adalah halaman/modul terpisah yang ditambahkan ke
   navigasi utama. Keputusan ini sudah ditetapkan berdasarkan permintaan
   pengguna.
2. **Isi dan hierarchy baris kiri:** Baris utama berasal dari seluruh sprint
   yang sudah dibuat pada workspace aktif. Setiap sprint dapat dibuka untuk
   menampilkan task aktif miliknya. Sprint2 adalah sprint yang sudah dibuat.
   Keputusan ini sudah ditetapkan berdasarkan permintaan pengguna.
3. **Batang durasi sprint:** Batang sprint menunjukkan durasi aktual
   `start_date`/`end_date` sprint dan dapat digeser. Keputusan ini sudah
   ditetapkan berdasarkan permintaan pengguna.
4. **Semantik drag task/sprint:** Drag batang task atau sprint memindahkan
   seluruh interval dengan durasi tetap. Resize ujung batang tidak termasuk
   scope awal. Keputusan ini sudah ditetapkan berdasarkan permintaan pengguna.

### Keputusan final yang disetujui

5. **Sumber dependency:** Plan menggunakan kontrak dependency eksplisit baru
   bernama `dependency_task_ids`. Field tersebut adalah daftar ID task
   pendahulu milik workspace yang sama; `parent_task_id` tetap hanya menjadi
   relasi parent/subtask dan tidak boleh dipakai sebagai dependency.
6. **Fallback tanggal parsial:** Task atau sprint yang hanya memiliki satu
   tanggal tidak mendapat batang. Batang hanya dibuat bila kedua tanggal
   tersedia dan interval valid.
7. **Satuan timeline:** Timeline memakai satuan hari bila rentang terlihat
   maksimal 42 hari, dan satuan minggu bila rentang lebih panjang. Padding
   periode tetap ditambahkan di kedua ujung.

### Asumsi untuk penyusunan draft

- Plan adalah item menu baru dan halaman/modul terpisah.
- Chart ditujukan untuk seluruh sprint dan task aktif miliknya dalam workspace.
- Sprint adalah baris induk; task aktif miliknya adalah baris anak yang dapat
  dibuka/tutup.
- Batang sprint dan batang task adalah durasi yang dapat digeser secara
  independen.
- Sprint2 adalah sprint yang sudah dibuat; nama sprint aktual harus
  dibaca dari data, bukan di-hardcode.
- Gambar yang diberikan adalah referensi visual, bukan spesifikasi piksel yang
  harus ditiru persis.
- Chart menggunakan timeline tanggal horizontal dan kolom label task yang
  tetap.

### Risiko dan mitigasi

- **Kontrak dependency tidak jelas:** panah dapat dibuat secara keliru dari
  field parent/subtask. Mitigasi: jangan menampilkan panah sampai kontrak
  dependency eksplisit disetujui.
- **Tanggal tidak valid atau hilang:** batang dapat menyesatkan. Mitigasi:
  tampilkan state baris yang jelas dan hilangkan batang yang tidak valid.
- **Timeline terlalu lebar:** chart dapat memperlebar halaman atau menyembunyikan
  label. Mitigasi: pertahankan chart di dalam layout aplikasi dan sediakan
  timeline yang dapat di-scroll.
- **Scope workspace/sprint salah:** pengguna dapat melihat task yang tidak
  berkaitan. Mitigasi: gunakan scope workspace/sprint yang sudah ada dan
  tambahkan test terfokus.

## 8. Acceptance criteria

### AC-01 (mencakup FR-01): Menu dan routing Plan

Diberikan seorang anggota workspace membuka aplikasi,
Ketika anggota memilih menu **Plan**,
Maka halaman Plan dimuat tanpa full-page reload dan URL sesuai namespace
pengguna serta route Plan yang terdaftar.

### AC-02 (mencakup FR-02, FR-02A): Scope workspace dan sprint

Diberikan sprint dan task tersedia pada beberapa workspace,
Ketika anggota membuka Plan pada satu workspace,
Maka seluruh sprint pada workspace tersebut tampil sebagai baris utama dan task
aktif milik sprint tersebut dapat ditampilkan sebagai baris anak.

### AC-02A (mencakup FR-02B): Breakdown sprint menjadi task

Diberikan Sprint2 sudah dibuat dan memiliki task aktif,
Ketika pengguna membuka/expand Sprint2,
Maka task aktif milik Sprint2 muncul sebagai baris anak dengan indentasi,
sedangkan task dari sprint atau workspace lain tidak muncul.

Ketika pengguna menutup/collapse Sprint2,
Maka baris task anak disembunyikan dan data sprint/task tidak berubah.

### AC-03 (mencakup FR-03): Baris sprint/task yang sejajar

Diberikan task yang terlihat memiliki judul dengan panjang berbeda,
Ketika Gantt dirender,
Maka setiap judul berada pada baris yang sama dengan batang timeline-nya dan
judul panjang tidak bertumpuk dengan baris lain.

### AC-04 (mencakup FR-04): Batang jadwal sprint/task

Diberikan task memiliki `started_at` dan `due_date` yang valid,
Ketika Gantt dirender,
Maka satu batang teal task muncul pada posisi awal/akhir yang proporsional
dan batang menggunakan baris task tersebut.

Diberikan Sprint2 memiliki `start_date` dan `end_date` yang valid,
Ketika Plan dirender,
Maka satu batang teal Sprint2 muncul pada posisi awal/akhir yang proporsional
dan menggunakan durasi sprint tersebut.

### AC-05 (mencakup FR-04, FR-05): Tanggal tidak valid dan parsial

Diberikan task memiliki interval yang tidak valid atau terbalik,
Ketika Gantt dirender,
Maka tidak ada batang dan state “tanggal tidak tersedia” yang dilokalisasi
ditampilkan.

Diberikan Sprint2 hanya memiliki `start_date` atau `end_date`,
Ketika Gantt dirender,
Maka Sprint2 tetap ditampilkan tanpa batang durasi dan state tanggal tidak
tersedia ditampilkan.

Diberikan task hanya memiliki satu tanggal,
Ketika Gantt dirender,
Maka perilaku batang mengikuti fallback tanggal parsial yang disetujui;
sebelum keputusan tersebut disetujui, task tidak boleh diberi interval tebakan.

### AC-06 (mencakup FR-05): Rentang timeline

Diberikan task yang terlihat memiliki tanggal pada beberapa periode,
Ketika Gantt menghitung rentang,
Maka tanggal paling awal dan paling akhir yang terlihat disertakan dengan
padding dan timeline memiliki kumpulan label periode yang tidak kosong serta
berurutan.

### AC-07 (mencakup FR-06): Panah dependency

Diberikan kontrak dependency valid disetujui dan kedua task terlihat,
Ketika Gantt dirender,
Maka panah berarah menghubungkan ujung batang pendahulu ke awal batang
penerus.

Diberikan dependency mengacu ke task yang hilang, terarsip, lintas workspace,
atau tidak terlihat,
Ketika Gantt dirender,
Maka tidak ada panah untuk dependency tersebut.

### AC-08 (mencakup FR-07): State chart

Diberikan data task sedang dimuat,
Ketika Gantt dirender,
Maka state loading terlihat.

Diberikan Sprint2 tidak memiliki task aktif,
Ketika Gantt dirender,
Maka Sprint2 tetap ditampilkan dan state tanpa task yang dilokalisasi
ditampilkan.

Diberikan task aktif ada tetapi tidak ada task dengan interval yang dapat digunakan,
Ketika Gantt dirender,
Maka baris task tetap terlihat dan state “tidak ada jadwal” yang dilokalisasi
ditampilkan.

### AC-09 (mencakup FR-04A, FR-04B, FR-08): Menggeser batang task/sprint

Diberikan task memiliki `started_at` dan `due_date` yang valid,
Ketika pengguna menggeser batang task sejauh satu periode timeline,
Maka `started_at` dan `due_date` keduanya bergeser satu periode dengan durasi
task tetap sama.

Diberikan pengguna menggunakan panah kiri/kanan pada batang task,
Ketika interaksi selesai,
Maka jadwal berpindah satu periode timeline dan perubahan disimpan dengan
aturan yang sama seperti drag.

Diberikan sprint memiliki `start_date` dan `end_date` yang valid,
Ketika pengguna menggeser batang sprint sejauh satu periode timeline,
Maka `start_date` dan `end_date` keduanya bergeser satu periode dengan durasi
sprint tetap sama.

Diberikan pengguna menggunakan panah kiri/kanan pada batang sprint,
Ketika interaksi selesai,
Maka durasi sprint berpindah satu periode timeline dan perubahan disimpan
dengan aturan yang sama seperti drag.

Diberikan API update gagal,
Ketika pengguna menjatuhkan batang task,
Maka batang dan tanggal dikembalikan ke nilai sebelumnya dan error
dilokalisasi ditampilkan.

Diberikan API update sprint gagal,
Ketika pengguna menjatuhkan batang sprint,
Maka batang dan tanggal sprint dikembalikan ke nilai sebelumnya dan error
dilokalisasi ditampilkan.

Diberikan API update berhasil,
Ketika pengguna menjatuhkan batang task,
Maka batang task dan panah dependency dihitung ulang sesuai jadwal baru tanpa
mengubah status, sprint, judul, atau field lain.

Diberikan API update sprint berhasil,
Ketika pengguna menjatuhkan batang sprint,
Maka batang sprint dihitung ulang sesuai jadwal baru tanpa mengubah tanggal task,
nama sprint, workspace, atau field lain.

### AC-10 (mencakup FR-09): Aksesibilitas dan lokalisasi

Diberikan pengguna screen reader atau keyboard membuka Gantt,
Ketika chart diumumkan atau dinavigasi,
Maka padanan teks untuk nama sprint, judul task, jadwal, dan dependency
tersedia; state expand/collapse dapat dibaca; semua wording terlihat menggunakan
locale key id/en; dan tautan detail task tetap dapat dijangkau dengan keyboard.

Diberikan pengguna keyboard memindahkan batang task dengan panah kiri/kanan,
Ketika perubahan disimpan,
Maka tanggal mulai dan jatuh tempo berubah dengan durasi tetap dan hasil
disampaikan melalui status yang dapat dibaca screen reader.

### AC-11 (mencakup FR-10, NFR-02): Layout dan regresi

Diberikan timeline lebih lebar daripada viewport,
Ketika anggota melakukan scroll horizontal,
Maka halaman tidak melebar melebihi layout aplikasi dan label task tetap sejajar
dengan batangnya.

Diberikan Board, List, Archive, pencarian, filter sprint, atau pergantian
workspace digunakan,
Ketika Plan tidak dibuka,
Maka perilaku yang sudah ada tetap tidak berubah.

## 9. Task backlog

| ID | Deliverable | Dependency | Validasi |
|---|---|---|---|
| T1 | Selesaikan keputusan terbuka dan finalisasi kontrak data Plan, routing, hierarchy, serta fallback tanggal. | Approval manusia untuk keputusan 5–7 | Spek yang disetujui dan decision log |
| T2 | Daftarkan menu Plan dan buat route/module halaman Plan dengan konteks workspace serta daftar sprint. | T1 | AC-01, AC-02 |
| T3 | Bangun hierarchy sprint/task, layout baris/timeline, kalkulasi rentang tanggal, serta batang durasi sprint dan task. | T2 | AC-02A, AC-03–AC-06 |
| T3A | Tambahkan drag/keyboard move pada batang task/sprint, update API, rollback gagal, dan sinkronisasi ulang chart. | T3 | AC-09 |
| T4 | Tambahkan rendering dependency hanya setelah kontrak dependency disetujui. | T1, T3A | AC-07 |
| T5 | Tambahkan state loading/empty/no-schedule/error, lokalisasi, dan teks aksesibilitas. | T2, T3A | AC-08, AC-10 |
| T6 | Tambahkan component/routing test terfokus dan jalankan quality gate repository. | T2–T5, T3A | AC-01–AC-11 |

## 10. Validasi, rollout, dan operasi

### Validasi

- Component test untuk expand/collapse sprint, hierarchy sprint/task,
  alignment baris/batang, kalkulasi rentang tanggal, tanggal parsial dan tidak
  valid, drag/keyboard move task/sprint, update API task/sprint, rollback
  gagal, serta state tanpa jadwal.
- Routing test untuk menu Plan, namespace pengguna, dan workspace.
- Test dependency hanya setelah kontrak dependency disetujui.
- Accessibility test untuk padanan teks jadwal task dan navigasi keyboard.
- Component test Tasks yang sudah ada untuk memverifikasi tidak ada regresi
  pada Board/List/Archive.

### Rollout dan operasi

- Tidak ada migrasi yang diperlukan untuk perubahan jadwal chart kecuali data
  dependency disetujui.
- Rollout menggunakan proses build dan deployment modul/framework yang sudah
  ada.
- Tidak ada monitoring atau alert operasional yang diperlukan untuk chart
  awal kecuali kontrak dependency menambahkan API baru.
- Rollback dilakukan ke build Plan sebelumnya. Jika API update gagal, UI harus
  mengembalikan nilai task/sprint lokal ke keadaan sebelum perubahan.

## 11. Checklist approval

- [x] Lokasi menu Plan dan halaman terpisah disetujui.
- [x] Isi dan hierarchy baris kiri dari sprint/task yang ditampilkan disetujui.
- [x] Batang durasi sprint dan batang task disetujui.
- [x] Sumber dan kontrak dependency disetujui.
- [x] Fallback tanggal parsial disetujui.
- [x] Satuan/skala timeline disetujui.
- [x] Semantik drag task/sprint dan durasi tetap disetujui.
- [ ] Status hanya diubah dari **Draft** menjadi **Approved** setelah approval
  eksplisit manusia.
