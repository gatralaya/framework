---
title: Deploy ke GCE dengan Cloudflare
description: Konfigurasikan dan jalankan skrip deployment instance GCE yang tersedia.
section: Panduan
order: 6
---

## Gambaran umum

`scripts/deploy-gce.sh` membangun binary Linux/amd64 dan aset frontend secara
lokal, lalu memasang layanan systemd `gatraframework` terpisah pada VM GCE yang
telah ada. Skrip terhubung lewat IAP, menambahkan aturan allow firewall khusus
yang dibatasi pada rentang IPv6 Cloudflare yang dikonfigurasi, dan menghapus
cache Cloudflare setelah instalasi.

Skrip tidak membuat VM atau mengubah ulang layanan lain pada instance. VM harus
aktif, memiliki alamat IPv6 eksternal, dan menerima SSH lewat IAP. Persyaratan
lokal adalah Go, Bun, autentikasi gcloud, serta izin GCP dan IAP yang diperlukan.

## Konfigurasikan deployment

Salin ketiga berkas contoh. Simpan target GCP dan konfigurasi aplikasi deployment
di `.env.gcp`; `.env.cloudflare` khusus untuk pengaturan Cloudflare (`CF_*`),
sedangkan `.env.prod` menjadi sumber konfigurasi runtime produksi:

```bash
cp .env.gcp.example .env.gcp
cp .env.cloudflare.example .env.cloudflare
cp .env.prod.example .env.prod
chmod 600 .env.gcp .env.cloudflare .env.prod
```

Isi `SESSION_SECRET` dengan nilai acak yang kuat sebelum deploy. Key runtime
lainnya yang tidak diisi akan dihapus dari environment service dan memakai
default aplikasi.

| Variabel | Kegunaan |
|---|---|
| `GCP_PROJECT` | ID project GCP target di `.env.gcp` (wajib) |
| `GCP_ZONE` | Zone yang berisi VM di `.env.gcp` (wajib; contoh default `us-central1-a`) |
| `GCP_INSTANCE` | Nama VM yang sudah ada di `.env.gcp` (wajib) |
| `GATRA_PORT` | Port aplikasi di `.env.gcp`, dari 1024 sampai 65535 (wajib; contoh default `3000`) |
| `GATRA_HOSTNAME` | Hostname publik di `.env.gcp` yang diproksi Cloudflare (wajib) |
| `CF_IPV6_RANGES` | Rentang sumber IPv6 Cloudflare di `.env.cloudflare` (wajib) |
| `CF_API_TOKEN` | Token API Cloudflare di `.env.cloudflare` dengan izin menghapus cache zone (wajib) |
| `CF_ZONE_ID` | ID zone Cloudflare di `.env.cloudflare` (wajib) |
| Key runtime yang didukung | Konfigurasi runtime produksi di `.env.prod` |

`.env.prod` adalah sumber penuh konfigurasi runtime: pada setiap deployment,
environment service di VM dibangun ulang dari file itu. Key runtime yang tidak
dicantumkan dihapus dari environment VM, lalu aplikasi memakai nilai default.
`APP_ENV`, `PORT`, `DATABASE_URL`, `BASE_URL`, dan `CONFIG_FILE` dikelola oleh
deployment. `SESSION_SECRET` wajib diisi; menggantinya akan mengakhiri sesi
pengguna yang ada. `.env` lokal hanya untuk development dan tidak dikirim saat
deployment.

Variabel environment shell menimpa nilai dari file target/provider:

```bash
GCP_PROJECT=my-project GCP_ZONE=us-central1-a GCP_INSTANCE=my-vm \
GATRA_PORT=3001 GATRA_HOSTNAME=framework.example.com \
  ./scripts/deploy-gce.sh
```

## Deploy dan konfigurasikan DNS

Jalankan:

```bash
./scripts/deploy-gce.sh
```

Deployment selalu menjalankan rangkaian test repository sebelum menghitung atau
mengubah versi rilis. Jika test gagal, file versi, Git tag, GitHub release,
build, upload, maupun deployment VM tidak dijalankan. `make deploy` menjalankan
test sekali, sedangkan skrip deployment yang dipanggil langsung menjalankannya
secara otomatis.

Setiap deployment membuat versi rilis semantik berikutnya. Tanpa pilihan,
deployment memakai bump `patch`; gunakan `minor` atau `major` secara eksplisit:

```bash
make deploy
make deploy patch
make deploy minor
make deploy major
```

Skrip deployment juga menerima `--bump patch`, `--bump minor`, atau
`--bump major`. Bump major mengubah minor dan patch menjadi nol; bump minor
mengubah patch menjadi nol. Rilis saat ini disimpan di `VERSION`, diberi tag
lokal, lalu didorong ke Git remote `origin` setelah rilis berhasil dipasang.
Skrip deployment hanya meng-commit `VERSION` ke branch aktif, mendorong branch,
membuat tag, mendorong tag, lalu membuat GitHub Release dengan tag yang sama.

Setelah deployment, buat rekaman AAAA yang diproksi untuk `GATRA_HOSTNAME`
menunjuk ke alamat IPv6 eksternal instance. Konfigurasikan Cloudflare Origin
Rule agar cocok dengan hostname tersebut dan timpa port tujuan menjadi
`GATRA_PORT`. Koneksi origin memakai HTTP; HTTPS pengunjung dihentikan di
Cloudflare (misalnya dengan mode SSL Cloudflare Flexible).

Aturan firewall mengizinkan port aplikasi yang dikonfigurasi dari rentang IPv6
Cloudflare yang ditentukan. Aturan ini tidak menggantikan kebijakan firewall
atau menonaktifkan aturan lain yang sudah ada pada VM.

## Data runtime dan aset

Database layanan dan `SESSION_SECRET` disimpan di luar release. Database kontrol
utama berada di `/opt/gatralaya/data/gatraframework/data/app.db`, sedangkan
database tenant per identitas pemilik berada di
`/opt/gatralaya/data/gatraframework/data/users/<tenant-id>/main.db`.
`SESSION_SECRET` berada di `/etc/gatraframework`.

Cadangkan database kontrol dan seluruh direktori database tenant secara terpisah
atau sebagai satu snapshot disk data yang konsisten. Jangan mengandalkan
binary/release sebagai cadangan: database dan semua file tenant harus dipertahankan
dan dipulihkan secara terpisah dari file aplikasi.

Modul WhatsApp (POC) menyimpan sesi pairing dan log OTP dalam satu file SQLite.
Set `WHATSAPP_DB_PATH` di `.env.prod` ke
`/opt/gatralaya/data/gatraframework/data/whatsapp.db` agar file itu berada di data
dir persisten dan tidak ikut terhapus saat release diganti. Bila key tidak
dicantumkan, modul memakai `USER_DATABASE_DIR` yang di-set installer (normalnya
`/opt/gatralaya/data/gatraframework/data/users`), lalu jatuh kembali ke
`data/whatsapp.db` hanya untuk development. Sertakan file ini dalam cadangan
data dir; validator runtime deployment menerima key tersebut.

Jika `data/config.json` lokal ada, `brand`, `exclude`, dan `seo.image` disalin ke
`/opt/gatraframework/site-config.json`; konfigurasi lain dan data runtime tidak
dimasukkan ke release. Daftar `exclude` mengatur tautan modul mana yang muncul
pada navigasi `/app`.

Versi aset CSS dan JavaScript diturunkan dari isi build agar browser mengambil
aset terbaru setelah deployment.

## Health dan metrics

`GET /health` hanya mengembalikan status layanan serta status dan latency ping
database kontrol. Respons HTTP `200` berarti database kontrol siap; bila
pemeriksaan gagal, status menjadi `degraded` dengan HTTP `503`. Detail error
dan path database tidak ditampilkan.

Metrik operasional format Prometheus tersedia di `/internal/metrics`, termasuk
ukuran file database dan WAL serta metrik resolver tenant dan autentikasi.

`GET /health/capacity` memerlukan sesi login dan mengembalikan snapshot agregat
runtime: jumlah goroutine, kapasitas paralel Go/CPU, penggunaan heap dan stack,
statistik serta batas koneksi database kontrol, dan jumlah handle database
tenant dibanding batas resolver. Jumlah goroutine bukan batas kapasitas;
`max_procs` menunjukkan jumlah pekerjaan Go yang dapat berjalan paralel.
Respons tidak memuat ID tenant atau path file.

Ambang kapasitas operasional awal untuk profil 2 vCPU, RAM 1 GB, dan disk data
20 GB adalah 80% CPU, 80% RAM, dan 80% disk. Nilai ini bukan klaim kapasitas
produksi; atur ulang melalui `CAPACITY_CPU_THRESHOLD_PERCENT`,
`CAPACITY_MEMORY_THRESHOLD_PERCENT`, `CAPACITY_DISK_THRESHOLD_PERCENT`,
`CONTROL_DB_MAX_OPEN_CONNS`, dan `CONTROL_DB_MAX_IDLE_CONNS`. Pengaturan tenant
yang sudah ada (`TENANT_*`) tetap dipakai ulang dan nilai operator tetap menjadi
prioritas.

Saat kapasitas penuh, endpoint permintaan dan verifikasi OTP publik
mengembalikan HTTP `503` JSON dengan kode `CAPACITY_FULL` dan pesan terlokalisasi.
Halaman login menampilkan pesan khusus kapasitas tersebut. Header `Retry-After`
hanya disertakan bila estimasi waktu coba ulang tersedia; respons penolakan
tidak mengungkap pengukuran sumber daya, ambang, atau jumlah pool/handle.

## Modul latar belakang opsional

Jobs, scheduler, dan mailer tetap dinonaktifkan secara default. Atur variabel
`JOBS_*`, `SCHEDULER_*`, dan `MAILER_*` yang ingin digunakan di `.env.prod`.
File tersebut menjadi sumber penuh runtime; key yang tidak dicantumkan tidak
dipertahankan dari VM dan aplikasi memakai default-nya. `.env` development tidak
digunakan untuk deployment dan tidak dimasukkan ke bundle release.

Setelah mengubah berkas secara manual, restart layanan:

```bash
sudo systemctl restart gatraframework
```

Untuk SMTP, set di `.env.prod` `MAILER_ENABLED=true`,
`MAILER_PROVIDER=smtp`, dan `JOBS_ENABLED=true`. Batasi `MAILER_SMTP_PASS` pada
berkas environment milik root. Isi `SESSION_SECRET` di file tersebut dan jangan
mengubahnya kecuali ingin merotasi sesi. Lihat [Jobs](job), [Scheduler](scheduler),
dan [Mailer](mailer) untuk masing-masing variabel beserta batasannya.
