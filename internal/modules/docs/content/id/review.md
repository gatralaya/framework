---
title: Review arsitektur Gatra Framework
description: Tinjauan menyeluruh atas colocation, modular monolith, lifecycle modul, pekerjaan latar belakang opsional, frontend, dokumentasi, developer experience, dan deployment Gatra Framework.
section: Panduan
order: 9
---

Review ini merangkum Gatra Framework sebagai framework fullstack yang menggabungkan Go
untuk server dengan React dan TypeScript untuk antarmuka. Gatra Framework memilih
**colocation**: kode yang membentuk suatu fitur tinggal bersama di
`internal/modules/<name>/`, bukan tersebar ke direktori global berdasarkan
jenis teknologinya.

Di atas fondasi itu, Gatra Framework kini memiliki lifecycle modul yang eksplisit serta
tiga modul pekerjaan latar belakang opsional: job queue, scheduler interval, dan
mailer. Ketiganya memperluas kemampuan aplikasi tanpa mengubah bentuk
deployment: tetap satu proses dan satu binary.

Pilihan struktur ini memberi Gatra Framework identitas yang jelas: satu aplikasi yang
tetap sederhana untuk dijalankan, tetapi kode fiturnya disusun dalam modul
yang punya tanggung jawab masing-masing. Berikut gambaran arsitekturnya,
keunggulannya, dan hal-hal yang perlu dipertimbangkan ketika aplikasi tumbuh.

## Colocation: satu fitur, satu rumah

Pada struktur layer-based tradisional, semua handler, model, template, dan
komponen UI biasanya dikelompokkan di tempat berbeda. Pola tersebut bisa
berjalan baik, tetapi saat mengubah satu fitur, pengembang perlu melompat
antara beberapa direktori. Gatra Framework membalik sudut pandang itu: fitur menjadi
unit utama, dan lapisan teknisnya tinggal di dalam rumah fitur tersebut.

```text
internal/modules/
├── index/        # halaman web inti dan aset
├── auth/
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── view/
│       ├── App.tsx
│       ├── components/
│       └── pages/
├── tasks/
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── view/
├── docs/
│   ├── content/
│   │   ├── id/
│   │   └── en/
│   ├── handler.go
│   └── view/
├── jobs/         # opsional: queue dan worker
├── scheduler/    # opsional: penjadwal interval
└── mailer/       # opsional: pengiriman email
```

Tidak semua modul harus memiliki semua lapisan. Modul yang tidak menyimpan
data, misalnya, tidak perlu membuat repository. Modul runtime seperti `jobs`,
`scheduler`, dan `mailer` juga tidak memiliki view React. Prinsip utamanya
adalah menjaga kode khusus fitur berdekatan, sementara kemampuan lintas fitur
berada di tempat bersama seperti `internal/framework/` atau
`internal/components/`.

| Aspek | Struktur layer-based | Colocation Gatra Framework |
|---|---|---|
| Pengelompokan utama | Jenis teknis, seperti `handlers/` atau `models/` | Fitur, seperti `auth/` atau `tasks/` |
| Mengubah satu fitur | Bisa melibatkan banyak direktori global | Umumnya dimulai dari satu direktori modul |
| Komponen bersama | Berpotensi bercampur dengan kode fitur | Dipisahkan di `internal/components/` |
| Risiko saat aplikasi tumbuh | Layer global dapat menumpuk banyak fitur | Modul dapat menjadi terlalu besar jika tidak dirapikan |

Colocation mengurangi konteks yang harus diingat saat mengerjakan fitur, tetapi
tidak otomatis menjamin arsitektur selalu rapi. Modul besar tetap perlu dibagi
secara internal dengan batas yang jelas.

## Apakah Gatra Framework termasuk modular monolith?

Ya. Gatra Framework memiliki ciri utama **monolith** pada cara aplikasi dibangun dan
dijalankan: modul-modul dikompilasi bersama ke satu aplikasi Go, berjalan
dalam satu proses, dan dirilis sebagai satu unit. Modul menggunakan runtime
bersama dan koneksi ke database SQLite aplikasi. Pemisahan modulnya bersifat
logis di dalam codebase, bukan pemisahan proses atau layanan.

```mermaid
flowchart TB
    Main["cmd/gatra/main.go"] --> Facade["internal/framework<br/>facade aplikasi"]
    Facade -->     Builtins["internal/framework/builtins<br/>impor blank"]
    Builtins --> Registry["Registri modul<br/>init()"]
    Registry --> Runtime["Satu proses Go<br/>router dan modul"]
    Runtime --> Modules["auth · tasks · docs · index"]
    Runtime --> Optional["jobs · scheduler · mailer<br/>opsional"]
    Modules --> Database[("SQLite bersama")]
    Optional --> Database
```

Pendaftaran modul dijalankan saat package diinisialisasi. Modul fitur biasa
memakai `framework.RegisterModule` atau `RegisterModuleNamed`, sedangkan modul
yang membutuhkan lifecycle memakai `RegisterModuleInstance` dan
mengimplementasikan `Start`, `Stop`, serta `Health` bila relevan. Modul bawaan
diimpor secara blank oleh `internal/framework/builtins/modules.go`; facade
`internal/framework` memuat registry tersebut, sementara modul bergantung pada
`internal/framework/core` untuk menghindari siklus import. Pola ini membuat
komposisi aplikasi tetap sederhana, tetapi bukan sistem plugin yang membuat
modul dapat dipasang dan dilepas secara mandiri setelah aplikasi dibangun.

| Karakteristik | Monolith tradisional | Gatra Framework: modular monolith | Microservices |
|---|---|---|---|
| Unit deployment | Satu aplikasi | Satu aplikasi | Banyak layanan |
| Unit proses | Umumnya satu proses | Satu proses Go | Proses terpisah per layanan |
| Batas kode | Sering dikelompokkan per layer | Dikelompokkan per fitur/modul | Dikelompokkan per layanan |
| Komunikasi internal | Pemanggilan fungsi | Pemanggilan fungsi dalam aplikasi | Umumnya melalui jaringan |
| Database | Sering berbagi database | Runtime berbagi SQLite aplikasi | Kepemilikan data per layanan lebih lazim |
| Operasional | Sederhana di awal | Tetap relatif sederhana | Lebih banyak komponen untuk dioperasikan |
| Skalabilitas independen | Tidak | Tidak | Bisa, jika dirancang dan dioperasikan demikian |

Modularitas Gatra Framework memberi fondasi yang lebih tertata daripada monolith tanpa
batas yang jelas. Namun, batas ini terutama dijaga oleh struktur dan konvensi
tim; ia bukan isolasi teknis sekuat proses atau layanan terpisah. Jika suatu
modul kelak perlu menjadi layanan mandiri, batas modul akan membantu
perencanaan, tetapi ekstraksi tetap membutuhkan pekerjaan pada kontrak API,
kepemilikan data, autentikasi, deployment, dan observabilitas. Perpindahan ke
microservices tidak otomatis menjadi mudah hanya karena foldernya sudah
terpisah.

## Lifecycle modul dan pekerjaan latar belakang

Registrasi hanya memasang modul. Resource runtime baru dibuat pada fase start,
dan hanya untuk modul yang mengimplementasikan `Start` serta memenuhi
prasyaratnya. State modul dicatat sebagai `registered`, `disabled`, `started`,
`stopped`, atau `failed`.

Urutan startup-nya adalah:

1. `init()` tiap modul mendaftar tanpa membuat worker.
2. `MountModules` memanggil `Register` untuk migrasi dan rute.
3. Setelah locale dan halaman inti terpasang, `StartEnabledModules` menjalankan
   `Start` modul.
4. Server mulai melayani request.

Kegagalan `Start` menghentikan proses startup agar aplikasi tidak berjalan
dengan resource setengah siap. Saat shutdown, HTTP dikuras lebih dulu, lalu
modul dihentikan dalam urutan terbalik dengan batas waktu, dan database ditutup
setelah server serta modul berhenti. Setiap transisi state dicatat sebagai satu
baris `module=<nama> state=<state>`; saat modul nonaktif karena konfigurasi atau
prasyarat, log menambahkan `reason=`.

Status dapat diperiksa melalui `GET /internal/health/modules`. Endpoint ini
privat dan melaporkan state, `last_error`, serta `health_error` bila modul punya
health check. Status tersebut bersifat in-process; ia membantu operasional
dasar, bukan pengganti metrics atau tracing terpusat.

Tiga modul opsional memakai lifecycle ini untuk menunda resource sampai benar-
benar dibutuhkan:

| Modul | Tanggung jawab | Aktif hanya jika | Saat nonaktif |
|---|---|---|---|
| `jobs` | Antrean job persisten di SQLite dan worker in-process | `JOBS_ENABLED=true` dan ada handler terdaftar | Tidak ada worker atau polling; log memakai `jobs_disabled` atau `no_handlers` |
| `scheduler` | Memasukkan job berdasarkan interval | `SCHEDULER_ENABLED=true`, `JOBS_ENABLED=true`, `jobs` berstatus `started`, dan ada schedule | Tidak ada ticker atau query schedule; log memakai `scheduler_disabled`, `jobs_disabled`, `jobs_not_started`, atau `no_schedules` |
| `mailer` | Mengirim email lewat provider `noop`, `log`, atau SMTP | `MAILER_ENABLED=true` | Provider `noop` tanpa koneksi; log memakai `mailer_disabled`. Provider SMTP juga membutuhkan `jobs` |

```mermaid
flowchart TD
    App["Handler atau service"] -->|Enqueue| Jobs[("Jobs queue<br/>SQLite")]
    Scheduler["Scheduler interval"] -->|Enqueue| Jobs
    Jobs --> Worker["Job worker"]
    Worker --> Handler["Handler job"]
    Handler --> Mailer["Mailer<br/>log, noop, atau SMTP"]
```

Pendekatan ini menjaga default tetap ringan: tanpa konfigurasi, tidak ada
goroutine tambahan, polling, atau koneksi jaringan. Namun antrean berjalan di
proses dan SQLite yang sama, sehingga bukan pengganti queue terdistribusi.
Scheduler hanya mendukung interval, belum ekspresi cron, dan mailer mengirim
satu penerima per pesan. Pada provider SMTP, `mailer.Send` memasukkan job
`mail.send` ke antrean yang sama agar request HTTP tidak tertahan koneksi SMTP.
Detail perilaku dan konfigurasi ada di [Job](job), [Scheduler](scheduler),
[Mailer](mailer), dan [Contoh penggunaan di modul](module-usage).

## Alur request dan tanggung jawab komponen

Untuk API yang mengakses data, pemisahan handler, service, dan repository
membuat alur tanggung jawab lebih mudah dibaca. Handler berurusan dengan HTTP,
service menampung aturan bisnis, dan repository mengerjakan akses database.
Ini adalah pola yang tersedia untuk modul yang membutuhkannya, bukan
persyaratan bahwa setiap modul harus memiliki seluruh lapisan.

```mermaid
flowchart TD
    Browser["Browser"] --> Router["Router Go"]
    Router --> Handler["Handler"]
    Handler --> Service["Service"]
    Service --> Repository["Repository"]
    Repository --> SQLite[("SQLite")]
```

| Komponen | Tanggung jawab umum |
|---|---|
| Model/request | Bentuk data domain dan payload yang diterima atau dikirim |
| Repository | Query dan penyimpanan data |
| Service | Validasi dan aturan bisnis |
| Handler | Menerjemahkan request HTTP menjadi pemanggilan aplikasi dan response |
| Route | Menghubungkan method/path ke handler dan aturan akses |
| View | Template halaman dan antarmuka React milik fitur |

Karena lapisan ini berada dalam satu proses, komunikasi antarkomponen tetap
berupa pemanggilan fungsi, bukan request jaringan. Pemisahan tersebut membantu
pemeliharaan dan pengujian, tetapi bukan mekanisme isolasi data atau keamanan
antar-modul. Response API kembali melalui lapisan yang sama ke browser.
Pekerjaan yang tidak harus selesai di dalam request dapat dipindahkan ke job
queue, tetapi jalur sinkron ini tetap menjadi default untuk operasi biasa.

## SSR, React, dan pengalaman halaman

Halaman yang memakai React memiliki template `.gohtml` yang mengirim dokumen
awal, metadata, data inisialisasi, dan kerangka tampilan. Setelah bundle
frontend berjalan, React melakukan hydration dan memasang interaktivitas.
Dengan demikian, browser mendapat HTML awal sebelum antarmuka interaktif siap.

```mermaid
flowchart TB
    Browser["Browser meminta halaman"] --> Handler["Go handler"]
    Handler --> Template["Template .gohtml<br/>metadata dan initial data"]
    Template --> HTML["HTML awal dan kerangka tampilan"]
    HTML --> Bundle["Browser memuat React bundle"]
    Bundle --> Hydration["Hydration pada mount point"]
```

Pola ini menggabungkan dokumen awal yang disajikan server dengan interaktivitas
React. Namun, penggunaan template server tidak berarti seluruh isi halaman
React dirender di server atau seluruh konten otomatis tersedia untuk mesin
pencari. Kualitas SEO tetap bergantung pada konten HTML yang benar-benar
dikirimkan, dan pengalaman transisi bergantung pada keselarasan kerangka
server dengan tampilan setelah hydration.

| Kelebihan | Hal yang perlu diperhatikan |
|---|---|
| Dokumen awal, metadata, dan kerangka dapat dikirim sebelum React aktif | Kerangka dan UI terhidrasi perlu menjaga urutan serta ukuran elemen |
| Interaktivitas dapat dibangun dengan komponen React | Konten yang baru muncul setelah JavaScript berjalan bukan otomatis SSR |
| Data awal halaman dapat disiapkan oleh handler | Perubahan pada bentuk initial data perlu dijaga konsisten dengan frontend |

## Frontend dan sistem build

Frontend ditulis menggunakan React dan TypeScript. TypeScript membantu
menemukan sejumlah kesalahan pada waktu kompilasi, sementara komponen bersama
seperti Button, Card, Avatar, dan ikon menjaga konsistensi antarmuka. Karena
TypeScript tidak melakukan validasi otomatis pada setiap data yang datang saat
runtime, validasi request dan response tetap penting di batas API.

Bun menjalankan skrip frontend dan esbuild membundel entrypoint tiap modul.
Root build menemukan modul dengan skrip build dan menjalankannya. Pemisahan
bundle membantu aset tersusun per fitur, tetapi tidak dengan sendirinya
menerapkan lazy-loading; perilaku pemuatan tetap bergantung pada bagaimana
bundle tersebut dipanggil oleh halaman.

| Bagian | Peran |
|---|---|
| React | Menyusun antarmuka dan interaksi |
| TypeScript | Pemeriksaan tipe pada waktu pengembangan/build |
| Bun | Menjalankan skrip dan memasang dependency frontend |
| esbuild | Membuat bundle JavaScript per entrypoint |
| `internal/components/` | Menyediakan primitif UI yang digunakan lintas modul |
| `scripts/build-modules.mjs` | Menemukan dan membangun modul frontend yang terdaftar |

## Dokumentasi sebagai modul

Dokumentasi bukan situs terpisah. Modul `docs` memiliki konten Markdown di
`internal/modules/docs/content/id/` dan `internal/modules/docs/content/en/`,
template halaman, dan UI React sendiri.
Frontmatter menentukan judul, deskripsi, section, dan urutan; konten di-embed
ke binary saat build lalu dirender dengan dukungan GFM dan syntax
highlighting.

Diagram Mermaid dirender di klien setelah hydration, sehingga diagram bukan
bagian dari HTML awal. Navigasi, daftar isi, dan tautan prev/next dibangun dari
katalog yang sama, dan endpoint kanonis `/api/docs/id/{slug}` tersedia untuk
data halaman versi Indonesia (gunakan `/api/docs/en/{slug}` untuk bahasa
Inggris). URL kompatibilitas lama `/api/docs/{slug}` tetap didukung.

Konsekuensinya, memperbarui dokumentasi berarti membangun ulang binary, bukan
mengedit konten di production. Sebaliknya, dokumentasi selalu sejalan dengan
versi aplikasi yang dikirim dan tidak menambah layanan eksternal.

## Developer experience dan kualitas

Gatra Framework menyediakan beberapa kebiasaan kerja yang membantu siklus pengembangan.
Saat mode development aktif, live reload dapat menyegarkan browser setelah
perubahan aplikasi. Teks UI dikelola dalam `locales/id.json` dan
`locales/en.json`, sehingga template Go dan React dapat menggunakan sumber
terjemahan yang sama.

`make module name=<snake_case>` menjalankan generator yang membuat skeleton
modul colocation lengkap: handler, service, repository, routes, halaman React,
key i18n, contoh tes, dan pendaftaran di
`internal/framework/builtins/modules.go`. Generator mempercepat titik awal,
tetapi hasil scaffold tetap perlu disesuaikan karena ia tidak memilih skema
domain atau aturan akses secara otomatis.

Panduan pengembangan berbantuan agen juga tersedia di repository: `AGENTS.md`,
feature skill, conventions, dan definisi `feature-builder`. Panduan ini
menyatukan prosedur bagi pengembang dan coding agent. Seperti generator, ia
adalah alat bantu pengembangan, bukan bagian dari binary aplikasi atau autopilot
yang menggantikan keputusan manusia.

Quality gate menggabungkan pemeriksaan backend dan frontend. `make lint`
menjalankan pemeriksaan format dan analisis Go, TypeScript, serta ESLint.
`make test` menjalankan tes Go dan Vitest. Ini memberi satu jalur standar
untuk memeriksa perubahan sebelum digabungkan.

| Fasilitas | Manfaat | Catatan |
|---|---|---|
| Live reload | Mempercepat umpan balik saat mengembangkan | Aktif di mode development, bukan fitur runtime produksi |
| Locale Indonesia dan Inggris | Mengurangi teks UI yang tersebar dan hardcoded | Key dan terjemahan tetap perlu dipelihara berpasangan |
| Module generator | Menyiapkan modul Go, React, i18n, dan tes dalam satu perintah | Hasil scaffold tetap perlu ditinjau dan disesuaikan |
| Panduan agentic | Menjaga prosedur fitur konsisten antara pengembang dan agent | Tidak menegakkan aturan saat compile dan tidak menggantikan review |
| TypeScript | Membantu menangkap kesalahan tipe sebelum runtime | Tidak menggantikan validasi data dari jaringan |
| Go tests dan Vitest | Memeriksa logika backend dan frontend | Tes tetap perlu mencakup alur penting yang sesuai |
| `make lint` dan `make test` | Memberi perintah quality gate yang mudah diulang | Hasil bergantung pada pemeriksaan yang benar-benar dijalankan |

Satu konsekuensi praktisnya adalah kontributor frontend perlu memasang Bun
selain toolchain Go. Tim yang belum memakai Bun mungkin memerlukan waktu
adaptasi, walaupun penggunaan toolchain yang konsisten juga memudahkan
reproduksi build.

## Deployment dan cache aset

Alur deployment yang tersedia saat ini ditujukan untuk VM GCE yang sudah ada
dengan Cloudflare sebagai proxy. Skrip membangun binary Linux/amd64 dan aset,
mengunggah release melalui SSH-over-IAP, lalu memasang layanan systemd
`gatraframework` tanpa mengganti layanan aplikasi lain di VM.

```mermaid
flowchart TB
    Source["Kode sumber"] --> Build["Build binary dan aset"]
    Build --> Package["Paket release"]
    Package --> Upload["Upload lewat IAP"]
    Upload --> Install["Install dan restart systemd"]
    Install --> Firewall["Rule IPv6 Cloudflare"]
    Firewall --> Purge["Purge cache Cloudflare"]
```

Firewall yang dibuat mengizinkan rentang IPv6 Cloudflare yang dikonfigurasi ke
port aplikasi. Setelah instalasi, skrip meminta purge cache Cloudflare.
Versi aset diturunkan dari isi CSS dan JavaScript lalu ditambahkan ke URL
sebagai cache-busting version; ini bukan berarti nama setiap berkas memakai
hash.

Modul `scheduler` dan `mailer` nonaktif secara default; `jobs` aktif secara
default untuk mendukung antrean feed global. Deployment
standar karena itu tidak menambah worker, polling, atau koneksi jaringan.
Mengaktifkan modul tersebut mengubah profil runtime di proses yang sama, bukan
topologi deployment; untuk SMTP, `jobs` juga harus aktif.
Konfigurasi runtime modul disimpan di
`/etc/gatraframework/gatraframework.env` pada VM dan dipertahankan oleh
installer saat deploy ulang; nilainya tidak dimasukkan ke paket release.

| Bagian deployment | Yang dilakukan | Batas cakupan |
|---|---|---|
| Build release | Menghasilkan binary Linux/amd64 dan aset web | Bukan build multi-arsitektur |
| Upload | Menggunakan SSH melalui IAP ke VM tujuan | VM harus sudah ada dan dapat diakses |
| Service | Memasang layanan systemd terpisah | Tidak membuat VM atau mengatur ulang layanan lain |
| Firewall | Membuka port aplikasi untuk rentang IPv6 Cloudflare | Rentang dan kebijakan jaringan harus tetap dikelola |
| Cache | Meminta purge setelah instalasi | Memerlukan token dan zone Cloudflare yang sesuai |
| Runtime opsional | Worker job, scheduler, dan mailer berjalan di proses aplikasi | Tidak menambah layanan; tetap membutuhkan konfigurasi env |

Dengan demikian, deployment ini adalah alur operasional yang spesifik dan
terdokumentasi, bukan abstraksi deployment yang langsung cocok untuk semua
cloud atau platform.

## Kekuatan dan trade-off

| Kekuatan | Trade-off atau hal yang perlu dijaga |
|---|---|
| Kode backend dan UI fitur mudah ditemukan bersama | Modul yang tumbuh besar tetap perlu struktur internal |
| Satu binary dan satu proses memudahkan deployment awal | Modul dirilis dan diskalakan bersama aplikasi |
| Registrasi modul menyederhanakan komposisi aplikasi | Batas modul bergantung pada konvensi, bukan isolasi proses |
| Lifecycle, health endpoint, dan shutdown berurutan membuat operasional lebih jelas | Status bersifat in-process; queue dan scheduler tetap berjalan di proses dan SQLite yang sama |
| Pekerjaan latar belakang tersedia tanpa layanan tambahan | Bukan pengganti queue terdistribusi; scheduler hanya interval dan mailer satu penerima per pesan |
| SSR shell dan React menggabungkan HTML awal dengan interaktivitas | Geometri SSR dan UI perlu dijaga agar tidak terjadi layout shift |
| Bundle per modul membuat aset terorganisasi | Bundle terpisah tidak otomatis berarti lazy-loading |
| Dokumentasi, generator, dan panduan agent hidup di repo yang sama | Dokumentasi perlu rebuild; hasil scaffold dan saran agent tetap perlu ditinjau |
| Toolchain dan quality gate terdokumentasi | Frontend membutuhkan Bun dan pemeriksaan runtime tetap diperlukan |
| Batas fitur membantu perubahan terarah | Memisahkan modul menjadi microservice tetap membutuhkan desain dan pekerjaan tambahan |

Gatra Framework paling sesuai untuk tim yang ingin mengembangkan aplikasi Go dan React
sebagai satu kesatuan, tetapi tetap menginginkan struktur berorientasi fitur.
Untuk aplikasi internal atau SaaS yang belum membutuhkan deployment dan
scaling per layanan, pendekatan ini dapat menghindari kompleksitas jaringan
antar-service. Saat skala atau kebutuhan organisasi berubah, keputusan untuk
memisahkan layanan sebaiknya didasarkan pada kebutuhan nyata, bukan hanya
karena modul sudah memiliki direktori tersendiri.

## Kesimpulan

Gatra Framework adalah **modular monolith yang feature-oriented**: satu aplikasi Go
dengan modul yang mengelompokkan backend dan frontend per fitur. Colocation,
komposisi modul, lifecycle yang eksplisit, pekerjaan latar belakang opsional,
SSR shell, toolchain frontend, serta quality gate membentuk pengalaman yang
terarah tanpa memerlukan infrastruktur layanan terdistribusi sejak awal.

Nilai utamanya bukan bahwa setiap modul sudah terisolasi seperti microservice,
melainkan bahwa satu aplikasi tetap memiliki batas tanggung jawab yang lebih
mudah dipahami. Batas tersebut perlu dipelihara lewat konvensi, dokumentasi,
dan tes, terutama ketika codebase dan jumlah kontributor bertambah.
