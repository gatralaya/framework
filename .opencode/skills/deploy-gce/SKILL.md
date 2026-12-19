---
name: deploy-gce
description: Panduan deploy Gatra Framework ke VM Google Compute Engine yang sudah ada lewat Cloudflare. Gunakan ketika pengguna meminta deploy ke GCE, setup/review deploy production, menjalankan atau men-debug scripts/deploy-gce.sh, konfigurasi .env.gcp/.env.cloudflare/.env.prod, firewall Cloudflare IPv6, Origin Rule, systemd service gatraframework, atau masalah release/health check di VM.
---

# Deploy Gatra ke GCE (Cloudflare)

Skill ini adalah prosedur deploy production untuk repo ini. Sumber kebenaran
implementasi adalah:

- `scripts/deploy-gce.sh` — build, upload (IAP), install, firewall, purge cache.
- `scripts/install-gce-release.sh` — installer yang dijalankan di VM via `sudo`.
- `scripts/write-gce-env.awk` — validasi dan penulisan runtime produksi.
- `.env.gcp.example` — template target GCP dan konfigurasi aplikasi deployment.
- `.env.gcp` — konfigurasi target GCP lokal; script membacanya langsung.
- `.env.cloudflare.example` — template konfigurasi khusus Cloudflare (`CF_*`).
- `.env.cloudflare` — konfigurasi Cloudflare lokal; script membacanya langsung.
- `.env.prod.example` — template runtime produksi.
- `.env.prod` — sumber konfigurasi runtime produksi untuk VM.
- `internal/modules/docs/content/id/deployment.md` dan
  `internal/modules/docs/content/en/deployment.md` — dokumentasi pengguna.

Jangan menebak perilaku deploy; jika ada keraguan, baca script di atas.

## Kapan dipakai

- User minta "deploy ke GCE", "deploy production", "rilis ke server GCE".
- Menyiapkan/memeriksa `.env.gcp`, `.env.cloudflare`, `.env.prod`, atau variabel
  `GCP_*` / `GATRA_*` / `CF_*`.
- Men-debug kegagalan `scripts/deploy-gce.sh` (auth gcloud, IAP SSH, health check,
  firewall, purge cache Cloudflare).
- Mengubah alur deploy GCE (script/installer/dokumen) dengan aman.

## Model deploy (penting)

- Target: **VM GCE yang sudah ada** (script tidak membuat VM, tidak mengubah
  service lain di VM).
- Akses VM: `gcloud compute ssh/scp` dengan `--tunnel-through-iap`.
- Origin app: **HTTP** di `GATRA_PORT` (1024-65535). HTTPS terminasi di Cloudflare.
- Firewall GCP: rule khusus `allow-gatraframework-<PORT>-cloudflare-v6` untuk
  tag `gatraframework-<PORT>`, source hanya `CF_IPV6_RANGES` (IPv6 Cloudflare).
- Service systemd: `gatraframework.service` (user `www-data`, binary
  `/opt/gatraframework/current/gatraframework`).
- Persistent disk kedua dipasang di `/opt/gatralaya/data`; installer menolak
  instalasi jika mount ini tidak tersedia, dan service menunggu mount saat boot.
- Data persisten di VM (di luar release, tidak ditimpa deploy):
  - `/opt/gatralaya/data/gatraframework/releases/<id>` + symlink
    `/opt/gatraframework/current` (kode rilis)
  - `/opt/gatralaya/data/gatraframework/data/app.db` (SQLite)
  - `/opt/gatralaya/data/gatraframework/data/users/` (database pengguna dan data
    tenant; `USER_DATABASE_DIR` dikelola oleh installer)
  - `/etc/gatraframework/gatraframework.env` (runtime dibangun ulang dari
    `.env.prod` pada setiap deployment; key runtime yang tidak dicantumkan
    dihapus dan aplikasi memakai default-nya)
  - `/opt/gatraframework/site-config.json` (`brand`, `exclude`, dan
    `seo.image`, bila `data/config.json` lokal ada)
- Asset version di-embed saat build (`internal/framework.assetVersion`) dari
  hash isi CSS/JS agar cache browser invalid setelah deploy.
- Setelah install, script cek `http://127.0.0.1:<PORT>/health` di VM; lalu purge
  Cloudflare cache (`CF_API_TOKEN` + `CF_ZONE_ID` wajib).

## Prasyarat lokal

- Tools: `go`, `bun`, `gcloud`, `tar`, `python3`, `curl`, `make`.
- `gcloud auth login` sudah aktif; akun punya izin Compute + IAP tunnel/SSH.
- VM status `RUNNING` dan punya external IPv6.
- `.env.gcp` dan `.env.cloudflare` terisi (atau env var set). `.env.prod`
  opsional; jangan commit file konfigurasi lokal atau secret.
- `.env.prod` wajib dan harus berisi `SESSION_SECRET` non-kosong.

## Konfigurasi

```bash
cp .env.gcp.example .env.gcp
cp .env.cloudflare.example .env.cloudflare
cp .env.prod.example .env.prod
chmod 600 .env.gcp .env.cloudflare .env.prod
# isi nilai, lalu:
./scripts/deploy-gce.sh
```

`GCP_*` dan `GATRA_*` hanya berada di `.env.gcp`. `.env.cloudflare` hanya
memuat `CF_*`. `.env.prod` adalah sumber penuh konfigurasi runtime aplikasi.
Variabel environment shell meng-override nilai dari file target/provider.

Runtime di VM ditulis ulang dari `.env.prod` pada setiap deployment. Key runtime
yang tidak dicantumkan dihapus dari environment VM, sehingga aplikasi memakai
default untuk key tersebut. `APP_ENV`, `PORT`, `DATABASE_URL`, `BASE_URL`, dan
`CONFIG_FILE` ditentukan oleh proses deployment. `SESSION_SECRET` wajib
ditentukan di `.env.prod`; perubahan nilainya mengakhiri sesi pengguna yang ada.

Variabel wajib:

| Variabel | Fungsi |
|---|---|
| `GCP_PROJECT` | Project GCP tujuan (`.env.gcp`) |
| `GCP_ZONE` | Zone VM (contoh `us-central1-a`, `.env.gcp`) |
| `GCP_INSTANCE` | Nama VM yang sudah ada (`.env.gcp`) |
| `GATRA_PORT` | Port app (1024-65535, `.env.gcp`) |
| `GATRA_HOSTNAME` | Hostname publik (tanpa skema, `.env.gcp`) |
| `CF_IPV6_RANGES` | Rentang IPv6 Cloudflare untuk firewall (`.env.cloudflare`) |
| `CF_API_TOKEN` | Token Cloudflare untuk purge cache (`.env.cloudflare`) |
| `CF_ZONE_ID` | Zone ID Cloudflare (`.env.cloudflare`) |
| Key runtime yang didukung | Sumber konfigurasi aplikasi produksi (`.env.prod`) |

Catatan: `CF_API_TOKEN`/`CF_ZONE_ID` dipakai saat purge cache (tahap akhir).
Semua variabel di atas divalidasi script sebelum deploy.

## Prosedur aman (jalankan/diagnosa)

1. **Baca dan validasi konfigurasi target sebelum bertanya**:
   - Periksa `.env.gcp` untuk `GCP_PROJECT`, `GCP_ZONE`, `GCP_INSTANCE`,
     `GATRA_PORT`, dan `GATRA_HOSTNAME`; periksa hanya nama key `CF_*` pada
     `.env.cloudflare`. Periksa key runtime yang didefinisikan di `.env.prod`
     tanpa mencetak nilainya. `.env` lokal tidak digunakan untuk deployment.
   - Jangan `source` file konfigurasi saat sekadar memeriksanya. Baca hanya
     variabel target yang diperlukan; jangan mencetak atau mengungkap token,
     secret, atau nilai konfigurasi sensitif. Seluruh `.env` tidak pernah
     dimasukkan ke bundle release.
   - Nilai environment yang diekspor meng-override kedua file, sesuai perilaku
     script deploy. Jika permintaan deploy langsung diberikan dan
     project serta VM sudah ditentukan secara tunggal oleh konfigurasi, gunakan
     target itu dan lanjutkan tanpa meminta pengguna mengulang atau mengonfirmasi
     nilai yang sudah tersedia. Beri tahu target yang akan dipakai secara
     ringkas sebelum menjalankan deploy.
   - Tanyakan hanya jika project/VM tidak tersedia, konfigurasi saling
     bertentangan, atau pengguna meminta target berbeda yang belum jelas.
   - Pastikan `.env.gcp`, `.env.cloudflare`, dan `.env.prod` diabaikan Git dan
     tidak ada secret yang ikut ter-commit.
2. **Quality gate wajib sebelum setiap deploy**:
   - Dari root repo, jalankan `make test`; perintah harus selesai dengan exit code 0.
   - Jika tes gagal, hentikan proses. Jangan jalankan deploy atau perintah lain
     yang mengubah VM, firewall, atau Cloudflare sampai kegagalan diperbaiki dan
     `make test` lulus.
3. **Preflight manual (opsional, saat debug)**:
   - `gcloud auth list --filter=status:ACTIVE`
   - `gcloud compute instances describe "$GCP_INSTANCE" --project "$GCP_PROJECT" --zone "$GCP_ZONE" --format='value(status,networkInterfaces[0].ipv6AccessConfigs[0].externalIpv6)'`
   - cek IAP SSH: `gcloud compute ssh "$GCP_INSTANCE" --project "$GCP_PROJECT" --zone "$GCP_ZONE" --tunnel-through-iap --command=true`
4. **Jalankan deploy** (dari root repo):
   ```bash
   ./scripts/deploy-gce.sh
   ```
   Script akan: preflight → build (`bun run build` + `go build` linux/amd64)
   → paket `release.tar.gz` → upload ke `/tmp/gatraframework-deploy-*` → install
   via sudo → tag+firewall rule → purge Cloudflare cache → cetak instruksi DNS.
   Script mengirim `.env.prod` melalui file staging terpisah. Installer
   membangun ulang environment runtime dari file itu; runtime VM yang tidak
   dicantumkan tidak dipertahankan. `.env` lokal tidak dikirim.
5. **Konfigurasi Cloudflare (setelah deploy berhasil)**:
   - Proxied AAAA: `GATRA_HOSTNAME` -> external IPv6 VM.
   - Origin Rule: match `http.host eq "<hostname>"`, override destination port ke
     `GATRA_PORT`.
   - SSL mode origin HTTP (mis. Flexible) sesuai model script.
6. **Verifikasi**:
   - `curl -I https://<hostname>/health` (lewat Cloudflare) atau cek service di VM:
     `gcloud compute ssh ... --command='systemctl status gatraframework --no-pager'`.
   - Pastikan asset ter-load (CSS/JS) dan halaman utama merespons.

## Debug kegagalan umum

- **"No active gcloud account"**: jalankan `gcloud auth login` (dan set project
  bila perlu); ulangi.
- **Instance bukan RUNNING / tidak punya IPv6**: perbaiki VM dulu; script sengaja
  berhenti sebelum mengubah apa pun.
- **IAP SSH unavailable**: akun butuh peran IAP tunnel + OS Login/SSH yang sesuai;
  jangan bypass dengan membuka SSH publik kecuali diminta eksplisit.
- **Build gagal**: perbaiki error `bun run build` / `go build`; pastikan
  dependensi terpasang (`bun install`, `go mod download`).
- **Health check gagal di installer**: SSH ke VM, lihat:
  `sudo systemctl status gatraframework --no-pager` dan
  `sudo journalctl -u gatraframework.service -n 100 --no-pager`.
  Cek env di `/etc/gatraframework/gatraframework.env` dan permission data dir.
- **Cloudflare purge gagal**: release sudah terpasang; perbaiki `CF_API_TOKEN` /
  `CF_ZONE_ID` di `.env.cloudflare`, lalu purge manual atau jalankan ulang deploy.
- **502/522 lewat Cloudflare**: cek Origin Rule port == `GATRA_PORT`, AAAA ke
  IPv6 VM yang benar, firewall rule/tag ada, service aktif di port itu.

## Mengubah perilaku deploy (kode)

Jika user meminta mengubah mekanisme deploy:

- Jaga sifat idempotent/aman: validasi dulu, gagal cepat sebelum side effect
  destruktif, jangan sentuh service lain.
- Pastikan semua runtime yang perlu digunakan ada di `.env.prod`; key yang
  dihilangkan akan dikeluarkan dari environment service dan memakai default
  aplikasi.
- Jangan masukkan file environment ke bundle release. `.env.prod` hanya boleh
  dikirim sebagai staging terproteksi dan harus dihapus installer; jangan salin
  `.env.gcp` atau `.env.cloudflare` ke VM.
- Jika menambah config runtime baru, putuskan eksplisit: default aman, apakah
  dipertahankan installer, dan dokumentasikan di `deployment.md` + contoh env.
- Pastikan `static/js/chunks` (termasuk mermaid core chunk) tetap ikut bundle
  (script sudah memverifikasi ini).
- Update kedua file deployment di folder locale bila perilaku user-facing
  berubah. Jalankan quality gate yang relevan (`make lint`, `make test`) jika
  kode Go/TS berubah.

## Larangan

- Jangan mencetak/commit isi `.env.cloudflare`, token, atau `SESSION_SECRET`.
- Jangan menebak project/VM jika konfigurasi target tidak ada atau ambigu.
- Permintaan deploy langsung bersama target tunggal yang sudah dikonfigurasi
  merupakan konfirmasi target tersebut; jangan meminta konfirmasi berulang.
- Jangan melebarkan firewall ke `0.0.0.0/0`/`::/0` sebagai "fix cepat" tanpa
  instruksi eksplisit; default desain adalah Cloudflare-only.
- Jangan menghapus data `/var/lib/gatraframework` atau env di VM.
