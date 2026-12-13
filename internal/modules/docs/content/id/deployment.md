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

Salin berkas contoh lalu isi target dan nilai Cloudflare yang diperlukan:

```bash
cp .env.cloudflare.example .env.cloudflare
```

| Variabel | Kegunaan |
|---|---|
| `GCP_PROJECT` | ID project GCP target (wajib) |
| `GCP_ZONE` | Zone yang berisi VM (wajib; contoh default `us-central1-a`) |
| `GCP_INSTANCE` | Nama VM yang sudah ada (wajib) |
| `GATRA_PORT` | Port aplikasi, dari 1024 sampai 65535 (wajib; contoh default `3000`) |
| `GATRA_HOSTNAME` | Hostname publik yang diproksi Cloudflare (wajib) |
| `CF_IPV6_RANGES` | Rentang sumber IPv6 Cloudflare yang diizinkan firewall (wajib) |
| `CF_API_TOKEN` | Token API Cloudflare dengan izin menghapus cache zone (wajib) |
| `CF_ZONE_ID` | ID zone Cloudflare untuk hostname (wajib) |

Nilai yang disediakan di environment shell menimpa nilai dalam `.env.cloudflare`:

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

Database layanan dan `SESSION_SECRET` disimpan di luar release, masing-masing di
`/var/lib/gatraframework` dan `/etc/gatraframework`. Jika `data/config.json`
lokal ada, `brand`, `exclude`, dan `seo.image` disalin ke
`/opt/gatraframework/site-config.json`; konfigurasi lain dan data runtime tidak
dimasukkan ke release. Daftar `exclude` mengatur tautan modul mana yang muncul
pada navigasi `/app`.

Versi aset CSS dan JavaScript diturunkan dari isi build agar browser mengambil
aset terbaru setelah deployment.

## Modul latar belakang opsional

Jobs, scheduler, dan mailer tetap dinonaktifkan secara default. Konfigurasikan
variabel `JOBS_*`, `SCHEDULER_*`, dan `MAILER_*` pada
`/etc/gatraframework/gatraframework.env` di VM. Installer mempertahankan
pengaturan Jobs dan scheduler antar-deployment. Jika `.env` lokal berisi
variabel `MAILER_*`, deploy akan menimpa key mailer yang sama di VM. Hanya
variabel tersebut yang dikirim lewat file staging terpisah; `.env` utuh tidak
dimasukkan ke bundle release. Key mailer yang tidak didefinisikan di `.env`
tetap dipertahankan dari VM.

Setelah mengubah berkas secara manual, restart layanan:

```bash
sudo systemctl restart gatraframework
```

Untuk SMTP, set `MAILER_ENABLED=true`, `MAILER_PROVIDER=smtp`, dan
`JOBS_ENABLED=true`. Batasi `MAILER_SMTP_PASS` pada berkas environment milik
root. Lihat [Jobs](job), [Scheduler](scheduler), dan [Mailer](mailer) untuk
masing-masing variabel beserta batasannya.
