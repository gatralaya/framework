# Wawasan Workspace — Spesifikasi

**Status:** Approved (revisi seed onboarding dan disclosure, 2026-12-15)
**Pemilik/pemberi persetujuan:** Peminta
**Diperbarui:** 2026-12-15
**Terkait:** [Perilaku workspace dan sprint](../workspaces-sprints/spec.md), [model task](../../../internal/modules/tasks/model.go), [service laporan task](../../../internal/modules/tasks/service.go), [proyeksi status harian](../../../internal/modules/tasks/status_projection.go), [halaman Insights](../../../internal/modules/insights/view/App.tsx), [model workspace](../../../internal/modules/workspaces/model.go), [model sprint](../../../internal/modules/sprints/model.go)

## 1. Masalah dan konteks

Workspace adalah batas kolaborasi proyek dan mewakili sebuah proyek; usulan ini
tidak mencakup entitas Project yang terpisah. Task, anggota, dan sprint sudah
berada dalam cakupan workspace. Anggota dapat mengelola status task, tenggat,
penanggung jawab, dan tanggal sprint, tetapi belum tersedia ringkasan tingkat
workspace untuk melihat kesehatan proyek atau tren penyelesaian kerja tim.

Fakta kondisi saat ini:

- Workspace dapat bersifat personal atau bersama dan memiliki peran pemilik
  atau anggota ([`workspaces/model.go`](../../../internal/modules/workspaces/model.go)).
- Task berada dalam cakupan workspace dan memiliki status, penanggung jawab,
  tenggat, `started_at`, `completed_at`, serta status arsip
  ([`tasks/model.go`](../../../internal/modules/tasks/model.go)).
- Sprint berada dalam cakupan workspace dan memiliki tanggal mulai/selesai
  opsional ([`sprints/model.go`](../../../internal/modules/sprints/model.go)).
- Data task menyimpan cap waktu kondisi saat ini, tetapi tidak menyimpan
  riwayat perubahan status. `started_at` adalah tanggal task yang dapat diedit,
  bukan bukti kapan pengerjaan benar-benar dimulai
  ([`tasks/repository.go`](../../../internal/modules/tasks/repository.go)).
- Proyeksi throughput harian yang sudah ada menggunakan bucket tanggal UTC;
  laporan saat ini menjumlahkannya menjadi satu total periode dan halaman hanya
  menampilkan total tersebut
  ([`tasks/model.go`](../../../internal/modules/tasks/model.go),
  [`tasks/service.go`](../../../internal/modules/tasks/service.go),
  [`insights/view/App.tsx`](../../../internal/modules/insights/view/App.tsx)).
- Data sprint tidak memiliki siklus hidup atau kolom tujuan/hasil
  ([`sprints/model.go`](../../../internal/modules/sprints/model.go)).
- Pembuatan akun saat ini memiliki seed task dan sprint awal. Seed riwayat
  Insights diterapkan untuk semua akun baru pada mode development maupun
  production-like tanpa gate `GATRA_DEV`; event status starter diproses melalui
  consumer normal untuk menghasilkan throughput/waktu siklus sampel
  ([`auth/service.go`](../../../internal/modules/auth/service.go),
  [`tasks/repository.go`](../../../internal/modules/tasks/repository.go)).

Karena itu, data saat ini cukup untuk menampilkan snapshot, tetapi metrik
throughput historis dan waktu siklus yang andal memerlukan pencatatan perubahan
status task. `updated_at` tidak boleh digunakan sebagai pengganti riwayat
perubahan status.

## 2. Tujuan dan ukuran keberhasilan

- Anggota workspace dapat memahami status task saat ini dan kondisi tenggat
  tanpa menghitung task secara manual di Tasks dan Sprints.
- Anggota workspace dapat melihat tren throughput dan waktu siklus tingkat tim
  berdasarkan peristiwa historis yang definisinya konsisten, termasuk tren
  throughput harian untuk periode yang dipilih.
- Definisi dan cakupan data setiap metrik dijelaskan dengan transparan.
- Metrik membantu perencanaan dan perbaikan proses; metrik tidak memberi skor
  atau membuat peringkat anggota secara individual.

Keberhasilan dapat diamati ketika anggota workspace dapat membuka halaman
Wawasan, memahami snapshot saat ini, memilih periode laporan, lalu melihat
metrik tingkat tim yang benar beserta definisi dan cakupan datanya. Belum ada
target angka untuk adopsi, performa, atau latensi.

## 3. Cakupan dan hal yang tidak dicakup

### Termasuk dalam cakupan

- Modul mandiri dengan ID teknis `insights` dan halaman hanya-baca untuk
  workspace yang sedang dipilih.
- Menu berlabel **Wawasan** dalam bahasa Indonesia dan **Insights** dalam
  bahasa Inggris; judul halaman **Wawasan Workspace** / **Workspace Insights**.
- Jumlah task aktif menurut status alur kerja, termasuk pekerjaan yang belum
  memiliki penanggung jawab.
- Jumlah task yang terlambat, belum selesai, dan belum diarsipkan.
- Metrik throughput dan waktu siklus tingkat workspace untuk periode yang
  dipilih, berdasarkan peristiwa status yang diproses asinkron menjadi proyeksi
  metrik.
- Grafik tren throughput harian yang memakai proyeksi bucket UTC dan
  diselaraskan dengan periode laporan yang dipilih.
- Pemrosesan event-driven di latar belakang agar request perubahan task tidak
  menunggu perhitungan atau pembaruan metrik.
- Definisi metrik yang jelas, batas periode, serta tampilan kosong, memuat, dan
  kesalahan yang terlihat.
- Otorisasi berdasarkan keanggotaan workspace dan teks UI dalam bahasa
  Indonesia dan Inggris.
- Untuk akun baru, starter task dapat menyertakan riwayat status sintetis
  yang diproses menjadi proyeksi Insights agar laporan periode default
  memiliki nilai throughput dan waktu siklus yang dapat diamati. Seed ini
  berlaku untuk onboarding seluruh akun, tanpa membatasi lingkungan pada
  `GATRA_DEV=1`.

### Tidak termasuk dalam cakupan

- Entitas Project terpisah; workspace tetap menjadi batas proyek.
- Skor performa, peringkat, papan peringkat, atau penilaian produktivitas
  otomatis untuk individu.
- Perbandingan anggota atau workspace berdasarkan jumlah task, estimasi, jam
  kerja, atau aktivitas commit.
- Pencatatan waktu, timesheet, pengelolaan biaya/anggaran, perkiraan kapasitas,
  daftar risiko, atau pengelolaan milestone.
- Siklus hidup sprint, pelacakan tujuan sprint, velocity, burndown/burnup, atau
  laporan carryover. Data sprint saat ini tidak menyediakan siklus hidup atau
  snapshot cakupan historis.
- Perubahan perilaku Tasks, Sprints, atau Gantt sebagai dampak dari melihat
  Wawasan.
- Pengisian riwayat perubahan status secara surut dari `updated_at` atau field
  task saat ini lainnya.

## 4. Aktor dan alur

### Aktor

- **Anggota workspace:** anggota aktif dari workspace yang dipilih, termasuk
  pemiliknya.

### Alur utama

1. Anggota memilih workspace lalu membuka menu **Wawasan**.
2. Tampilan menunjukkan snapshot terkini untuk workspace tersebut.
3. Anggota memilih periode laporan untuk metrik penyelesaian kerja tim.
4. Tampilan menunjukkan total dan grafik tren throughput harian serta waktu
   siklus, definisinya, dan periode yang tercakup oleh riwayat perubahan status
   yang tersedia.
5. Jika riwayat belum cukup untuk menghitung metrik, tampilan menjelaskan data
   yang belum tersedia, bukan menampilkan angka nol yang menyesatkan.

## 5. Persyaratan

### Persyaratan fungsional

#### FR-01 [Must] Batasi Wawasan pada workspace terkait

Halaman Wawasan dan setiap kueri data harus menggunakan workspace yang
sedang dipilih. Sebelum mengembalikan data Wawasan, layanan harus memastikan
peminta merupakan anggota aktif workspace tersebut.

#### FR-02 [Must] Tampilkan snapshot workspace terkini

Tampilan harus menunjukkan jumlah task aktif untuk setiap status alur kerja di
workspace yang dipilih, jumlah seluruh task aktif, jumlah task aktif yang belum
memiliki penanggung jawab, dan jumlah task terlambat yang belum selesai. Task
yang diarsipkan tidak boleh masuk ke dalam jumlah tersebut. Task dianggap
terlambat jika waktu tenggatnya lebih awal dari waktu UTC saat ini dan statusnya
bukan status selesai.

#### FR-03 [Must] Catat perubahan status untuk metrik historis

Setiap kali status task berubah, sistem harus menyimpan peristiwa perubahan
secara persisten melalui transactional outbox dalam transaksi yang sama dengan
perubahan task. Catatan setidaknya memuat ID peristiwa, ID workspace, ID task,
ID status sebelum dan sesudah perubahan, penanda apakah masing-masing status
dianggap selesai pada saat itu, serta waktu perubahan dalam UTC.

Peristiwa tidak boleh menyalin judul task, deskripsi, teks komentar, atau
konten task lainnya. Perubahan yang tidak mengubah status tidak boleh membuat
peristiwa perubahan status. Request perubahan task boleh menunggu commit
transaksi task dan outbox, tetapi tidak boleh menunggu consumer atau proyeksi
metrik selesai diproses.

#### FR-04 [Must] Tampilkan throughput tingkat tim

Untuk periode yang dipilih, throughput harus menghitung task berbeda yang
pertama kali berpindah dari status belum selesai ke status selesai selama
periode tersebut. Tampilan harus menunjukkan periode dan jumlahnya. Jika task
yang sama dibuka kembali lalu diselesaikan lagi, task itu tidak boleh dihitung
untuk kedua kalinya. Task yang diarsipkan setelah penyelesaian tetap dihitung
berdasarkan peristiwa penyelesaiannya.

#### FR-05 [Must] Tampilkan waktu siklus tingkat tim

Untuk periode yang dipilih, waktu siklus harus berupa median durasi antara
perubahan pertama task dari Todo ke status yang bukan Todo dan bukan status
selesai, dengan perubahan pertamanya ke status selesai, selama perubahan
pertama ke status selesai itu terjadi dalam periode yang dipilih. Task yang
diselesaikan tanpa catatan perubahan status yang menandai awal pengerjaan harus
dikecualikan dan pengecualian tersebut harus dijelaskan dalam definisi metrik.

#### FR-06 [Must] Jelaskan definisi dan cakupan metrik

Tampilan harus menjelaskan periode yang dipilih, satuan, definisi berbasis
peristiwa, dan cakupan riwayat dengan cara yang dapat dipahami anggota
workspace. Jika riwayat tidak tersedia, tampilan harus menyatakannya, bukan
menampilkan nol. Jika tidak ada task yang memenuhi syarat untuk waktu siklus,
tampilan harus menunjukkan keadaan kosong atau data belum cukup, bukan nol.
Nilai throughput nol hanya boleh ditampilkan ketika riwayat tersedia dan
memang tidak ada penyelesaian yang memenuhi definisi throughput pada periode
tersebut.

#### FR-07 [Must] Sediakan pemilihan periode

Saat halaman dibuka, periode default harus berupa 7 hari terakhir. Anggota
harus dapat memilih 7 hari terakhir, 14 hari terakhir, 30 hari terakhir, atau
rentang tanggal kustom untuk laporan throughput dan waktu siklus. Preset
tersebut dihitung mundur dari waktu permintaan dalam UTC. Untuk rentang kustom,
anggota memilih tanggal mulai dan tanggal akhir. Sistem harus menolak atau
menampilkan kesalahan secara jelas jika tanggal akhir lebih awal daripada
tanggal mulai atau lebih dari dua tahun kalender setelah tanggal mulai.

#### FR-08 [Must] Hindari penilaian performa individu

Halaman Wawasan tidak boleh membuat peringkat atau skor individu, maupun
membandingkan produktivitas antaranggota. Metrik tim harus diagregasikan pada
workspace yang dipilih.

#### FR-09 [Must] Tangani keadaan tampilan dan kesalahan

Tampilan harus membedakan keadaan memuat, kosong, dan kesalahan. Kegagalan API
atau penyimpanan harus terlihat dan tidak boleh disajikan sebagai laporan
berhasil dengan nilai nol.

#### FR-10 [Must] Sediakan modul dan menu Wawasan

Fitur harus didaftarkan sebagai modul mandiri dengan ID `insights`. Menu harus
menampilkan **Wawasan** dalam bahasa Indonesia dan **Insights** dalam bahasa
Inggris. Judul halaman harus mengikuti locale: **Wawasan Workspace** dalam
bahasa Indonesia dan **Workspace Insights** dalam bahasa Inggris.

#### FR-11 [Must] Hitung subtask sebagai item tersendiri

Throughput dan waktu siklus harus menghitung setiap task record sebagai item
kerja tersendiri, termasuk subtask. Relasi parent/subtask tidak boleh
menyebabkan subtask dikecualikan atau digabung dengan task induknya.

#### FR-12 [Must] Ikuti siklus hidup task dan workspace untuk retensi

Peristiwa perubahan status harus disimpan selama task dan workspace terkait
masih ada, tanpa kedaluwarsa otomatis berbasis waktu. Saat task atau workspace
dihapus, peristiwa terkait juga harus dihapus. Kontribusi metrik dari task yang
dihapus tidak boleh dipertahankan secara terpisah.

#### FR-13 [Must] Proses dan agregasikan peristiwa secara asinkron

Consumer latar belakang harus memproses peristiwa status yang tersimpan dan
memperbarui proyeksi metrik workspace. Request perubahan task tidak boleh
menjalankan agregasi atau menunggu pemrosesan consumer. Endpoint laporan Wawasan
harus membaca proyeksi metrik, bukan menghitung ulang seluruh riwayat peristiwa
secara sinkron untuk setiap request.

#### FR-14 [Must] Tampilkan kebaruan proyeksi metrik

Respons dan tampilan metrik harus menyertakan waktu terakhir proyeksi berhasil
diperbarui. Jika pemrosesan tertinggal, tampilan harus membedakan data yang
belum mutakhir dari keadaan kosong atau kegagalan.

#### FR-15 [Must] Tampilkan grafik tren throughput harian

Respons laporan harus menyertakan `throughput_by_day`, berupa daftar berurutan
yang setiap itemnya memuat `bucket_date` (`YYYY-MM-DD`, tanggal UTC) dan
`throughput_count` (bilangan bulat nonnegatif). Batas daftar adalah tanggal UTC
dari `period.start` sampai tanggal UTC dari `period.end`, inklusif, sama dengan
batas bucket harian yang digunakan untuk menghitung `throughput`. Daftar harus
memuat tepat satu item untuk setiap tanggal kalender UTC di rentang tersebut;
tanggal tanpa proyeksi harian harus bernilai `throughput_count: 0`, dan jumlah
seluruh nilainya harus sama dengan `throughput`.

Jika `history_available` bernilai `false`, `throughput_by_day` harus berupa
daftar kosong dan grafik harus menampilkan pesan bahwa riwayat belum tersedia,
bukan garis nol. Jika riwayat tersedia tetapi semua nilai dalam periode nol,
grafik harus tetap menampilkan seluruh tanggal dengan nilai nol serta pesan
terlokalisasi bahwa tidak ada throughput pada periode itu. Hal ini membedakan
periode tanpa penyelesaian dari riwayat yang belum tersedia.

Halaman harus menampilkan grafik garis dengan tanggal sebagai sumbu waktu dan
jumlah task sebagai sumbu nilai. Judul, label sumbu/nilai, keterangan, serta
format tanggal harus dilokalkan. Grafik harus memiliki nama/label aksesibel
dan representasi tabel tanggal serta nilai yang setara bagi teknologi bantu;
makna data tidak boleh bergantung pada warna saja.

#### FR-16 [Must] Seed riwayat starter untuk semua akun baru

Pada jalur onboarding normal akun baru, sistem harus membuat starter task
beserta riwayat status sintetis yang diperlukan untuk tersedia sebagai
proyeksi Insights, tanpa memeriksa atau mengandalkan `GATRA_DEV`. Perilaku ini
harus berlaku baik pada proses development maupun production-like. Riwayat
seed harus menggunakan perubahan status persisten yang dapat diproses
oleh consumer dan outbox yang sama dengan perubahan status task nyata.
Riwayat sintetis tidak boleh menyalin atau menampilkan konten task di luar
starter task yang disediakan pada onboarding.

#### FR-17 [Must] Batasi seed pada akun baru dan pertahankan idempotensi

Seed riwayat starter hanya boleh dijalankan untuk akun yang sedang melewati
onboarding/pembuatan akun. Sistem tidak boleh melakukan backfill riwayat
sintetis pada akun atau task yang sudah ada ketika aplikasi direstart,
migrasi dijalankan, consumer dijalankan ulang, atau seed onboarding dipanggil
ulang. Pengulangan seed yang sah harus menghasilkan state starter yang sama
tanpa menambah task, event outbox, atau kontribusi proyeksi dua kali.

#### FR-18 [Must] Tandai metrik yang mencakup riwayat starter sintetis

Throughput dan waktu siklus tetap menghitung riwayat starter sintetis agar
laporan awal memiliki nilai. Jika periode laporan mencakup aktivitas starter
sintetis yang berkontribusi pada metrik, Wawasan harus menampilkan
pemberitahuan terlokalisasi bahwa laporan mencakup data contoh. Pemberitahuan
harus tetap terlihat selama aktivitas contoh tersebut termasuk dalam periode
laporan dan tidak ditampilkan ketika periode tidak mencakupnya.

### Atribut kualitas

#### NFR-01 [Must] Otorisasi dan isolasi tenant

Pembacaan laporan Wawasan dan penulisan peristiwa perubahan status harus tetap berada
dalam tenant kanonis dan workspace yang dipilih. Nonanggota atau anggota
workspace lain tidak boleh membaca atau menyimpulkan metrik maupun riwayat
perubahan status workspace tersebut.

#### NFR-02 [Must] Minimalisasi data

Peristiwa perubahan status hanya boleh memuat field yang diperlukan untuk
agregasi dan otorisasi workspace. Peristiwa tidak boleh memuat konten task atau
ditampilkan sebagai umpan aktivitas individu.

#### NFR-03 [Must] Lokalisasi dan aksesibilitas

Semua teks yang ditampilkan kepada pengguna harus menggunakan katalog bahasa
Indonesia dan Inggris. Dashboard dan kontrol tanggal harus dapat digunakan
dengan keyboard serta menyediakan label bagi teknologi bantu untuk kontrol dan
nilai metrik. Grafik throughput harian harus menyediakan label aksesibel dan
representasi tekstual lengkap atas nilai hariannya sesuai FR-15.

#### NFR-04 [Must] Keandalan pencatatan peristiwa

Perubahan status yang gagal tidak boleh meninggalkan peristiwa outbox yang
menyatakan bahwa perubahan tersebut terjadi. Perubahan status yang berhasil
harus memiliki peristiwa outbox yang sesuai dalam commit transaksinya.

#### NFR-05 [Should] Batasi beban kueri laporan

Kueri laporan harus dibatasi pada workspace terkait dan menggunakan proyeksi
metrik dengan jalur akses terindeks atau terbatas; request laporan tidak boleh
memindai seluruh riwayat peristiwa. Target latensi produksi belum ditentukan;
validasi implementasi harus mengukur perilaku kueri menggunakan fixture yang
mewakili dan melaporkan hasilnya.

#### NFR-06 [Must] Pemrosesan event yang tahan gagal dan idempoten

Consumer harus dapat mencoba ulang kegagalan dan memproses ulang peristiwa
tanpa menggandakan dampak pada proyeksi metrik. Restart consumer atau delivery
ulang tidak boleh menghilangkan peristiwa maupun menghitung event yang sama
lebih dari sekali.

#### NFR-07 [Should] Observabilitas pemrosesan latar belakang

Kegagalan pemrosesan, jumlah retry, dan keterlambatan consumer harus dapat
diamati oleh operator. Pekerjaan latar belakang harus diproses dalam batch
terbatas agar satu backlog tidak menghabiskan resource tanpa batas.

## 6. Data, antarmuka, dan batasan

- Workspace yang dipilih adalah satu-satunya batas laporan; agregasi lintas
  workspace tidak termasuk cakupan.
- Field snapshot terkini berasal dari data task/workspace yang sudah tersedia.
  Metrik historis memerlukan catatan perubahan status persisten yang baru dan
  proyeksi yang dibangun secara asinkron.
- Perubahan task dan pencatatan peristiwa outbox harus disimpan atomik.
  Consumer latar belakang memproses peristiwa dengan delivery minimal satu
  kali, deduplikasi berdasarkan ID peristiwa, retry, dan pembaruan proyeksi
  yang idempoten.
- Request Wawasan membaca proyeksi workspace yang mungkin tertinggal dari
  event terbaru; waktu pembaruan proyeksi harus dikembalikan dan ditampilkan.
- Peristiwa perubahan harus menyimpan makna `is_done` dari kedua status pada
  saat perubahan terjadi; konfigurasi grup alur kerja saat ini mungkin tidak
  mencerminkan makna historis.
- Waktu peristiwa harus menggunakan UTC. API dan UI harus menerapkan batas
  periode secara konsisten.
- Seri throughput harian menggunakan tanggal UTC yang sama dengan bucket
  `StatusDailyProjection` dan batas tanggal inklusif yang dipakai total
  throughput. Jika riwayat tersedia, seri lengkap dan total seri harus sama
  dengan total periode; jika riwayat tidak tersedia, seri kosong dan tidak
  boleh ditafsirkan sebagai data nol.
- Riwayat task yang sudah ada tidak dapat direkonstruksi dengan andal. Metrik
  sebelum pencatatan peristiwa dimulai harus ditandai tidak tersedia; riwayat
  sintetis tidak boleh disimpulkan dari `created_at`, `updated_at`,
  `started_at`, atau `completed_at`.
- Untuk akun baru, seed dapat membuat event status sintetis yang menyertakan
  transaksi dan outbox pada proses onboarding. Seed tidak boleh menjadi
  mekanisme backfill ketika aplikasi dijalankan untuk akun lama.
- Bentuk API dan collection/tabel penyimpanan merupakan keputusan implementasi
  yang belum ditetapkan. Kebijakan retensi mengikuti FR-12.
- Peristiwa perubahan status bukan log audit atau umpan aktivitas publik.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

### Keputusan terkonfirmasi

- Workspace mewakili proyek; jangan menambahkan entitas Project terpisah.
- Penilaian atau pemeringkatan performa individu bukan tujuan fitur ini.
- Fitur menggunakan modul mandiri dengan ID teknis `insights`.
- Label menu adalah **Wawasan** (Indonesia) dan **Insights** (Inggris);
  judul halaman adalah **Wawasan Workspace** / **Workspace Insights**.
- Semua anggota aktif workspace, termasuk pemilik, dapat melihat metrik
  agregat workspace.
- Periode default adalah 7 hari terakhir; anggota juga dapat memilih 14 hari,
  30 hari terakhir, atau rentang tanggal kustom maksimal dua tahun kalender
  setelah tanggal mulai. Pilihan 30 hari berarti 30 hari berjalan, bukan bulan
  kalender. Batas dua tahun dipilih oleh peminta pada 2026-12-15.
- Throughput dan waktu siklus menghitung setiap task record sebagai item
  tersendiri, termasuk subtask.
- Waktu siklus dimulai saat task pertama kali berpindah dari Todo ke status
  apa pun yang bukan Todo dan bukan status selesai, termasuk status kustom.
- Task yang diarsipkan setelah diselesaikan tetap dihitung dalam throughput
  berdasarkan peristiwa penyelesaiannya.
- Riwayat perubahan status disimpan selama task dan workspace masih ada tanpa
  kedaluwarsa otomatis; riwayat dihapus saat task atau workspace dihapus.
  Kontribusi metrik task yang dihapus tidak dipertahankan secara terpisah.
- Pemeliharaan metrik menggunakan transactional outbox dan consumer
  event-driven asinkron. Request perubahan task hanya menunggu commit task dan
  event yang persisten, bukan pemrosesan consumer atau agregasi metrik;
  pembaruan metrik dapat tertunda dan ditampilkan dengan waktu kebaruannya.
- Scope revisi ini menetapkan `all_new_accounts`: setiap akun yang baru
  berhasil dibuat, dalam development maupun production-like, harus menerima
  starter task beserta riwayat status sintetis untuk laporan Insights.
- Akun yang sudah ada tidak boleh menerima riwayat sintetis sebagai backfill.
- Metrik tetap menghitung event starter sintetis. Selama periode laporan
  mencakup aktivitas contoh yang berkontribusi pada metrik, Insights
  menampilkan pemberitahuan persisten dan terlokalisasi bahwa laporan
  mencakup data contoh; pemberitahuan tidak tampil untuk periode yang tidak
  mencakup aktivitas contoh.

### Asumsi yang diusulkan (belum disetujui)

- Metrik historis mulai dihitung hanya sejak pencatatan peristiwa diterapkan.
- Status dianggap selesai berdasarkan konfigurasi status sebagai selesai pada
  saat peristiwa perubahan terjadi.

### Keputusan tambahan yang disetujui

- Respons laporan menambahkan seri `throughput_by_day` lengkap untuk rentang
  tanggal UTC inklusif; tidak adanya proyeksi harian dalam hari tertentu
  direpresentasikan sebagai nol hanya ketika riwayat tersedia.
- Grafik tren ditampilkan sebagai grafik garis, dengan tabel tanggal/nilai
  sebagai alternatif aksesibel dan state yang berbeda untuk riwayat belum
  tersedia versus periode tanpa throughput.
- Rentang tanggal kustom dibatasi maksimal dua tahun kalender untuk menjaga
  ukuran seri harian dan grafik tetap terkendali.

### Risiko dan mitigasi

- **Perbandingan menyesatkan:** tim dapat menafsirkan throughput sebagai skor
  produktivitas universal. Tampilkan definisi dan periode, agregasikan hanya
  pada tingkat workspace, serta jelaskan bahwa metrik ditujukan untuk
  perencanaan dan pembelajaran proses.
- **Riwayat tidak lengkap:** metrik mungkin tampak rendah atau belum tersedia
  segera setelah rilis. Tampilkan awal cakupan peristiwa dan jangan mengisi
  riwayat berdasarkan tebakan.
- **Riwayat starter disalahpahami sebagai performa nyata:** nilai awal
  pengguna baru dapat tampak seperti throughput, siklus, atau produktivitas
  yang telah dicapai. Mitigasi minimum adalah mempertahankan starter task
  sebagai contoh yang dapat dibedakan dalam UI atau menambahkan penjelasan
  dan provenance sintetis sebelum nilai itu disebut metrik nyata.
- **Ketidakkonsistenan peristiwa/task:** penyimpanan parsial dapat merusak
  metrik. Simpan peristiwa secara atomik bersama perubahan status dan uji
  skenario kegagalan.
- **Perubahan konfigurasi alur kerja:** konfigurasi status saat ini mungkin
  berbeda dari makna historisnya. Simpan makna status selesai/belum selesai
  dalam setiap peristiwa.

### Pertanyaan terbuka

Tidak ada pertanyaan produk terbuka untuk revisi grafik throughput harian,
batas dua tahun kalender, seed akun baru, dan disclosure data contoh. Peminta
menyetujui grafik serta batas rentang kustom dua tahun pada 2026-12-15, memilih
seed untuk semua akun baru, dan menyetujui pemberitahuan persisten pada periode
yang mencakup aktivitas contoh pada 2026-12-15. Revisi spesifikasi ini tetap
menunggu persetujuan eksplisit sebelum implementasi.

## 8. Kriteria penerimaan

### AC-01 (mencakup FR-01, NFR-01)

Diberikan anggota workspace A meminta Wawasan untuk workspace A, ketika
permintaan diotorisasi, maka hanya data workspace A yang dikembalikan.
Diberikan nonanggota atau anggota workspace B meminta Wawasan workspace A,
maka permintaan ditolak dan jumlah maupun peristiwa workspace A tidak
bocor.

### AC-02 (mencakup FR-02)

Diberikan terdapat task aktif dengan berbagai status, task aktif tanpa
penanggung jawab, task yang diarsipkan, dan task yang terlambat di suatu
workspace, ketika anggota membuka snapshot, maka jumlah per status dan jumlah
keseluruhan hanya mencakup task aktif, jumlah tanpa penanggung jawab hanya
mencakup task aktif yang tidak memiliki penanggung jawab, dan jumlah
terlambat hanya mencakup task belum selesai yang tenggatnya telah lewat.

### AC-03 (mencakup FR-03, NFR-04)

Diberikan perubahan status task berhasil, maka perubahan task dan satu
peristiwa outbox terkait dengan workspace, task, status lama/baru, makna
selesai status lama/baru, serta waktu UTC tersimpan dalam commit yang sama.
Request dapat selesai setelah commit tersebut tanpa menunggu consumer.
Diberikan transaksi gagal, maka perubahan task maupun peristiwa outbox tidak
tersimpan. Perubahan field task tanpa perubahan status tidak membuat peristiwa.

### AC-04 (mencakup FR-04)

Diberikan task dengan perubahan pertama ke status selesai yang tercatat di
dalam dan di luar periode terpilih, ketika throughput diminta, maka hasil
menghitung task berbeda yang perubahan pertamanya dari status belum selesai ke
status selesai terjadi dalam periode. Membuka kembali dan menyelesaikan ulang
task yang sudah dihitung tidak menambah jumlah. Task yang kemudian diarsipkan
tetap masuk hitungan berdasarkan peristiwa penyelesaian pertamanya.

### AC-05 (mencakup FR-05)

Diberikan task dengan perubahan pertama dari Todo ke status bukan Todo dan
bukan selesai, termasuk status kustom, lalu perubahan ke status selesai,
ketika waktu siklus diminta untuk suatu periode, maka median yang ditampilkan
dihitung dari durasi antara perubahan awal tersebut dan perubahan pertama ke
status selesai dalam periode. Task tanpa perubahan status awal pengerjaan yang
tercatat dikecualikan dan pengecualiannya dijelaskan.

### AC-06 (mencakup FR-06, FR-07)

Diberikan rentang tanggal yang valid, ketika anggota melihat metrik, maka
periode dan definisinya terlihat. Diberikan tidak ada riwayat yang memenuhi
syarat, maka tampilan menunjukkan keadaan eksplisit tanpa data/riwayat belum
cukup. Diberikan tanggal akhir lebih awal daripada tanggal mulai, maka UI atau
API melaporkan kesalahan validasi dan tidak mengembalikan laporan yang
tampak berhasil.

### AC-07 (mencakup FR-08)

Diberikan anggota workspace memiliki jumlah task yang berbeda, ketika Wawasan
dilihat, maka tidak ada skor individu, papan peringkat, atau perbandingan
produktivitas antaranggota yang ditampilkan.

### AC-08 (mencakup FR-09)

Diberikan API Wawasan sedang memuat, tidak memiliki data yang memenuhi syarat,
atau mengalami kegagalan, ketika tampilan dirender, maka keadaan memuat,
kosong, dan kesalahan dapat dibedakan; kegagalan API/penyimpanan tidak
ditampilkan sebagai laporan berhasil dengan nilai nol.

### AC-09 (mencakup NFR-02, NFR-03)

Diberikan peristiwa perubahan status disimpan, maka peristiwa tersebut tidak
memuat judul task, detail, atau isi komentar. Diberikan halaman digunakan
dalam bahasa Indonesia atau Inggris dan dengan navigasi keyboard, maka semua
label UI dilokalkan dan semua kontrol serta nilai metrik memiliki label yang
dapat diakses.

### AC-10 (mencakup FR-10, NFR-03)

Diberikan pengguna membuka aplikasi dalam bahasa Indonesia, maka menu
menampilkan **Wawasan** dan halaman menampilkan judul **Wawasan Workspace**.
Diberikan aplikasi menggunakan bahasa Inggris, maka menu menampilkan
**Insights** dan halaman menampilkan judul **Workspace Insights**. Memilih
menu tersebut membuka modul mandiri `insights` untuk workspace yang sedang
dipilih.

### AC-11 (mencakup FR-07)

Diberikan anggota membuka halaman Wawasan, maka periode 7 hari terakhir
terpilih secara default. Anggota dapat beralih ke 14 hari terakhir, 30 hari
terakhir, atau memasukkan rentang tanggal kustom. Preset 7/14/30 hari dihitung
mundur dari waktu permintaan dalam UTC. Rentang kustom dengan tanggal akhir
sebelum tanggal mulai atau lebih dari dua tahun kalender setelah tanggal mulai
ditolak atau menampilkan kesalahan validasi yang jelas.

### AC-12 (mencakup FR-11)

Diberikan task induk dan subtask masing-masing memenuhi syarat untuk throughput
atau waktu siklus, ketika metrik dihitung, maka setiap task dihitung sebagai
item tersendiri; status atau penyelesaian induk tidak menggantikan peristiwa
subtask dan sebaliknya.

### AC-13 (mencakup FR-12)

Diberikan task dan workspace masih ada, maka peristiwa status task tetap
tersedia tanpa kedaluwarsa otomatis berbasis waktu. Diberikan task atau
workspace dihapus, maka peristiwa terkait ikut dihapus dan task tersebut tidak
lagi menyumbang nilai pada metrik historis.

### AC-14 (mencakup NFR-05)

Diberikan fixture dengan proyeksi metrik pada beberapa workspace, ketika kueri
laporan dijalankan untuk satu workspace, maka hasil hanya menggunakan proyeksi
workspace tersebut dan tidak memindai seluruh riwayat peristiwa. Validasi
mencatat perilaku kueri pada fixture yang mewakili tanpa mengklaim target
latensi produksi yang belum ditetapkan.

### AC-15 (mencakup FR-13, FR-14)

Diberikan consumer metrik sedang dihentikan atau tertinggal, ketika request
mengubah status task, maka request selesai setelah task dan peristiwa outbox
tersimpan tanpa menunggu consumer. Wawasan menunjukkan waktu pembaruan
proyeksi terakhir dan menandai data yang belum mutakhir. Ketika consumer
melanjutkan pemrosesan, proyeksi diperbarui dan waktu pembaruan bergerak maju.

### AC-16 (mencakup NFR-06, NFR-07)

Diberikan consumer menerima peristiwa yang sama lebih dari sekali atau
mengalami restart setelah kegagalan, maka retry tidak menggandakan dampak
peristiwa pada metrik dan peristiwa tidak hilang. Keterlambatan, kegagalan, dan
retry dapat diamati operator; batch pemrosesan tetap terbatas.

### AC-17 (mencakup FR-15, NFR-03)

Diberikan laporan untuk rentang periode yang valid dan riwayat tersedia, maka
respons memuat satu titik `throughput_by_day` untuk setiap tanggal UTC dari
`period.start` hingga `period.end` inklusif, hari tanpa throughput bernilai
nol, dan jumlah seluruh nilai titik sama dengan `throughput`. Diberikan
riwayat belum tersedia, maka seri kosong dan grafik menjelaskan bahwa riwayat
belum tersedia; diberikan riwayat tersedia tetapi tidak ada throughput pada
rentang tersebut, maka grafik menampilkan semua tanggal bernilai nol dan pesan
tanpa throughput.
Dalam kedua locale, judul/label grafik dan tanggal/nilai harus dapat dipahami,
serta representasi tekstual setara tersedia bagi teknologi bantu tanpa
bergantung pada warna.

### AC-18 (mencakup FR-16)

Diberikan registrasi akun baru normal dijalankan dengan mode production-like,
`GATRA_DEV` kosong, dan `APP_ENV` tidak bernilai development, ketika
onboarding selesai, maka workspace personal menerima starter task dan seed
riwayat status sintetis yang melewati jalur outbox yang sama. Riwayat tidak
dihasilkan hanya berdasarkan flag `GATRA_DEV`.

### AC-19 (mencakup FR-16, FR-06)

Diberikan akun baru dari AC-18 telah menyelesaikan onboarding dan consumer
latar belakang memproses outbox seed, ketika laporan periode default 7 hari
terakhir diminta dari UTC `period.start` sampai UTC `period.end`, maka
`history_available` bernilai `true`, `throughput` bernilai lebih besar dari
nol, `throughput_by_day` memiliki satu titik untuk setiap tanggal inklusif dan
jumlah titiknya sama dengan `throughput`, serta `CycleTaskCount` atau nilai
ekuivalennya bernilai lebih besar dari nol dan median siklus bernilai lebih
besar dari nol.

### AC-20 (mencakup FR-17)

Diberikan akun dan task yang sudah ada sebelum revisi ini diterapkan atau
sebelum jalur seed dijalankan ulang, ketika restart aplikasi, rerun migrasi,
atau pemrosesan consumer tidak menghasilkan peristiwa onboarding baru, maka
tidak ada event atau kontribusi metrik sintetis yang ditambahkan untuk
akun/task tersebut. Diberikan task nyata pengguna sudah ada, seed tidak boleh
mengubah status, penanggung jawab, sprint, atau waktu penyelesaian task
tersebut.

### AC-21 (mencakup FR-16, FR-17, NFR-06)

Diberikan seed onboarding dipanggil ulang untuk akun baru yang sama, ketika
task starter dan event onboarding sudah ada, maka pemanggilan tidak menambah
task baru, event status duplikat, atau throughput dua kali. Delivery ulang
event yang sama oleh consumer juga tidak mengubah proyeksi di luar satu
kontribusi per event ID.

### AC-22 (mencakup FR-18, FR-06)

Diberikan laporan workspace yang periode terpilihnya mencakup aktivitas
starter sintetis yang berkontribusi pada throughput atau waktu siklus, ketika
laporan dimuat, maka UI menampilkan pemberitahuan persisten dalam bahasa aktif
bahwa metrik periode tersebut mencakup data contoh. Diberikan periode yang
tidak mencakup aktivitas starter sintetis, ketika laporan dimuat, maka
pemberitahuan tersebut tidak ditampilkan. Informasi cakupan harus tersedia
pada respons laporan agar UI dapat membedakan kedua kondisi secara akurat.

## 9. Backlog tugas

| ID | Hasil kerja | Bergantung pada | Validasi |
|---|---|---|---|
| T1 | Tambahkan pencatatan peristiwa status persisten melalui transactional outbox yang atomik dengan perubahan task, meminimalkan data, dan membersihkan riwayat sesuai retensi. | — | AC-01, AC-03, AC-09, AC-13, AC-15 |
| T2 | Tambahkan consumer event-driven asinkron untuk memperbarui proyeksi metrik workspace dengan idempotensi, retry, batch terbatas, dan observabilitas. | T1 | AC-14–AC-16 |
| T3 | Tambahkan snapshot workspace terotorisasi serta laporan throughput/waktu siklus dari proyeksi metrik dan waktu kebaruannya. | T2 | AC-01–AC-08, AC-12–AC-15 |
| T4 | Tambahkan modul mandiri `insights`, menu Wawasan/Insights, halaman Wawasan Workspace/Workspace Insights, pilihan periode 7/14/30 hari dan kustom, penjelasan metrik, kebaruan data, serta keadaan memuat/kosong/kesalahan. | T3 | AC-02, AC-04–AC-11, AC-15 |
| T5 | Tambahkan pengujian API, penyimpanan, otorisasi, agregasi, consumer, UI, dan end-to-end; dokumentasikan perilaku Wawasan yang terlihat oleh pengguna. | T1–T4 | AC-01–AC-16, AC-18–AC-21 |
| T6 | Tambahkan seri laporan throughput harian yang lengkap dan grafik tren pada halaman Insights, termasuk state riwayat/tanpa throughput, lokalisasi, dan aksesibilitas. | T3, T4 | AC-17 |
| T7 | Ubah seed onboarding task agar menyertakan riwayat status starter untuk semua akun baru tanpa mengandalkan `GATRA_DEV`, tanpa backfill akun lama, dan dengan pemanggilan ulang serta delivery outbox yang idempotent. | T1, T2 | AC-18–AC-21 |
| T8 | Tandai laporan yang mencakup aktivitas starter sintetis dengan disclosure persisten dan terlokalisasi; uji disclosure saat data contoh termasuk dan tidak termasuk dalam periode, lalu perbarui manual bilingual. | T7, T3, T4 | AC-22 |

### Status pelacakan (diperbarui 2026-12-15)

| Item | Status | Catatan |
|---|---|---|
| Penyusunan spek dan keputusan produk | Done | Keputusan tercatat di bagian 7; spek siap untuk persetujuan. |
| Persetujuan versi awal spek | Done | Versi awal disetujui secara eksplisit oleh peminta pada 2026-12-14 untuk eksekusi satu task per satu task; persetujuan tersebut tidak mencakup revisi ini. |
| T1 | Approved | Pencatatan outbox persisten dan atomik telah selesai dan lolos tes fokus. |
| T2 | Approved | Consumer batch asinkron, deduplikasi, proyeksi state harian, dan freshnes telah selesai serta lolos tes fokus. |
| T3 | Approved | API laporan terotorisasi, snapshot, throughput, waktu siklus, periode, dan freshness telah selesai serta lolos tes fokus. |
| T4 | Approved | Modul insights, menu, halaman SPA, periode, state UI, lokalisasi, dan bundle telah selesai serta lolos tes/build. |
| T5 | Approved | API, storage, otorisasi, agregasi, consumer, UI, E2E, manual bilingual, lint, dan test penuh telah selesai serta lolos. |
| T6 | Approved | Grafik throughput harian, batas rentang kustom dua tahun, manual bilingual, dan validasi FR-15/AC-17 selesai serta lulus review. |
| Persetujuan revisi grafik throughput harian | Done | Disetujui secara eksplisit oleh peminta pada 2026-12-15 untuk dieksekusi. |
| Revisi seed onboarding `all_new_accounts` dan disclosure | Approved | Peminta menyetujui FR-16–FR-18, AC-18–AC-22, dan T7–T8 pada 2026-12-15. Persetujuan versi awal maupun revisi grafik throughput harian tidak mencakup seed semua akun baru atau disclosure data contoh. |

## 10. Validasi, peluncuran, dan operasional

### Validasi

- Tes unit harus mencakup deteksi penyelesaian pertama, task yang dibuka
  kembali, makna status selesai kustom, kelayakan awal pengerjaan,
  perhitungan median, batas periode, penghitungan subtask, task yang
  diarsipkan, riwayat kosong, deduplikasi delivery, dan retry consumer.
- Tes integrasi harus membuktikan atomisitas perubahan task/peristiwa,
  otorisasi workspace, isolasi tenant, minimalisasi peristiwa, pembersihan
  peristiwa saat task/workspace dihapus, perilaku ketika penyimpanan gagal,
  pembatasan kueri ke workspace yang diminta, dan pemrosesan consumer setelah
  restart.
- Tes UI harus mencakup nama modul/menu/judul halaman dalam kedua locale,
  workspace dan periode terpilih, pilihan preset 7/14/30 hari serta rentang
  kustom, definisi metrik dan waktu kebaruan proyeksi,
  keadaan memuat/kosong/kesalahan, lokalisasi, label aksesibilitas, serta
  tidak adanya peringkat per anggota.
- Untuk revisi FR-15, tes API harus memverifikasi seri tanggal UTC inklusif,
  pengisian nol untuk hari tanpa throughput, kecocokan jumlah seri dengan
  total, dan seri kosong saat riwayat tidak tersedia. Tes UI harus memverifikasi
  grafik dan pesan state untuk riwayat tidak tersedia serta nol throughput,
  label dalam kedua locale, dan representasi tabel yang dapat diakses.
- Untuk revisi all-new-accounts, tes harus menjalankan onboarding dalam mode
  production-like dengan `GATRA_DEV` kosong, memproses outbox seed, lalu
  memverifikasi periode default memiliki `history_available=true`,
  throughput nonzero, jumlah cycle task nonzero, median cycle nonzero, serta
  seri harian yang cocok dengan total. Tes onboarding juga harus menjalankan
  seed/consumer ulang dan membuktikan tidak ada task, event, atau kontribusi
  proyeksi duplikat. Tes laporan dan UI harus membuktikan disclosure data
  contoh tampil secara persisten ketika periode mencakup kontribusi seed dan
  tidak tampil ketika periode tidak mencakupnya; periksa kedua locale.
- Tes akun lama harus memulai dari task/account yang sudah ada, menjalankan
  restart atau rerun seed/onboarding yang tidak sah untuk akun lama, dan
  membuktikan tidak ada backfill sintetis serta task nyata tidak berubah.
- Tes E2E harus membuka menu Wawasan, membuat dan mengubah status task,
  memastikan request selesai tanpa menunggu consumer, lalu menunggu proyeksi
  asinkron diperbarui dan memverifikasi snapshot serta metrik tim pada halaman
  Wawasan.
- Data tes harus membedakan nilai kondisi saat ini dari metrik historis
  berbasis peristiwa; `updated_at` tidak boleh digunakan untuk membuat
  perubahan status palsu.

### Peluncuran dan operasional

- Rilis pencatatan outbox dan consumer sebelum mengaktifkan tampilan metrik
  historis. Consumer harus dapat mengejar backlog durable setelah restart.
  Task yang sudah ada tidak boleh diberi peristiwa historis sintetis.
- Rolout onboarding harus menggunakan seed all-new-accounts untuk signup
  development dan production tanpa gate `GATRA_DEV`. Tidak boleh menjalankan
  seed sintetik sebagai startup migration atau backfill akun lama.
- Laporan yang mencakup aktivitas starter sintetis harus menampilkan
  disclosure data contoh sebelum nilai tersebut disajikan kepada pengguna
  production; disclosure tidak boleh hilang selama aktivitas contoh masih
  tercakup dalam periode laporan.
- UI/API harus menyampaikan awal cakupan peristiwa agar pengguna memahami
  alasan periode sebelumnya tidak memiliki data historis.
- Pantau keterlambatan consumer, retry, dan kegagalan pemrosesan agar proyeksi
  yang tertinggal dapat diketahui operator.
- Perilaku migrasi dan rollback harus mempertahankan task yang sudah ada.
  Retensi dan pembersihan riwayat perubahan status harus mengikuti FR-12;
  tidak ada riwayat historis sintetis yang dibuat saat migrasi.
- Target latensi produksi dan ambang batas peringatan belum ditentukan dalam
  spesifikasi ini.

## Daftar periksa kesiapan

- [x] Workspace ditetapkan sebagai batas proyek; tidak ada usulan entitas
      Project terpisah.
- [x] Fakta kondisi saat ini merujuk ke model dan repository terkait.
- [x] Keterbatasan data historis dijelaskan; tidak ada pengisian riwayat
      berdasarkan perkiraan.
- [x] Skor/peringkat performa individu secara eksplisit tidak termasuk.
- [x] Pertanyaan produk yang berdampak pada akses, UX, retensi peristiwa, dan
      makna metrik telah diselesaikan.
- [x] Persyaratan, kriteria penerimaan, backlog, dan validasi telah diperiksa
      kembali berdasarkan keputusan yang disetujui.
- [x] Spesifikasi ini telah mendapat persetujuan manusia.
