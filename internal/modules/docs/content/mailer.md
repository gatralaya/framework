---
title: Mailer
description: Antarmuka pengiriman email dengan provider noop, log, dan SMTP yang dikirim lewat antrean job.
section: Job, scheduler, dan mailer
order: 3
---

## Ringkasan

Modul `mailer` menyatukan cara mengirim email lewat satu antarmuka. Panggil
`mailer.Send` dari kode aplikasi; jangan memakai `net/smtp` langsung. Modul ini
opsional dan **nonaktif secara default**.

Saat `MAILER_ENABLED=false`, provider aktif adalah `noop`: `Send` mengembalikan
`nil` tanpa membuka koneksi jaringan.

## Mengirim email

```go
err := mailer.Send(ctx, mailer.Email{
    To:      "user@example.com",
    Subject: "Laporan mingguan",
    Text:    "Laporan Anda sudah siap.",
    HTML:    "<p>Laporan Anda sudah siap.</p>",
})
```

## Provider

| Provider | Perilaku |
|---|---|
| `noop` | Tidak melakukan apa pun; dipakai saat mailer nonaktif |
| `log` | Menulis ringkasan ke log, cocok untuk pengembangan |
| `smtp` | Mengirim lewat SMTP melalui antrean job |

Provider dipilih lewat `MAILER_PROVIDER`. Nilai yang tidak dikenal jatuh ke
`noop`.

## SMTP lewat antrean job

Jika `MAILER_PROVIDER=smtp`, `mailer.Send` memasukkan job `mail.send`; worker
[Job](job) yang melakukan koneksi dan pengiriman. Ini disengaja agar request
HTTP tidak tertahan oleh koneksi SMTP.

Konsekuensinya:

- `JOBS_ENABLED` harus `true`; jika tidak, pengiriman SMTP ditolak dengan error.
- Retry, timeout, dan dead-letter mengikuti konfigurasi [Job](job).
- Pengiriman dibatasi oleh `MAILER_MAX_WORKERS` dan `MAILER_RATE_PER_MIN`.
- Kegagalan sementara dapat di-retry; kegagalan permanen berakhir sebagai job
  `dead`.

## Konfigurasi

| Variabel | Default | Keterangan |
|---|---|---|
| `MAILER_ENABLED` | `false` | Menyalakan mailer |
| `MAILER_PROVIDER` | `log` | `log` atau `smtp` |
| `MAILER_FROM` | `noreply@example.local` | Alamat pengirim |
| `MAILER_SMTP_HOST` | kosong | Host SMTP |
| `MAILER_SMTP_PORT` | `587` | Port SMTP |
| `MAILER_SMTP_USER` | kosong | Username SMTP |
| `MAILER_SMTP_PASS` | kosong | Password SMTP |
| `MAILER_SMTP_TLS_REQUIRED` | `true` | Wajibkan STARTTLS/SMTP TLS; set `false` hanya untuk relay lokal seperti MailHog |
| `MAILER_MAX_WORKERS` | `1` | Batas pengiriman SMTP bersamaan (1–2) |
| `MAILER_RATE_PER_MIN` | `30` | Batas email per menit |

## Keamanan dan TLS

- Koneksi memakai timeout 10 detik dan menghormati deadline context.
- Port `465` memakai TLS implisit; port lain memakai STARTTLS jika tersedia.
- TLS minimum adalah versi 1.2.
- Secara default STARTTLS wajib. Set `MAILER_SMTP_TLS_REQUIRED=false` hanya
  untuk relay lokal yang sengaja tidak memakai TLS.
- Alamat pengirim, alamat penerima, dan subject ditolak jika mengandung karakter
  header (`\r` atau `\n`) untuk mencegah header injection.
- `MAILER_FROM` harus berupa alamat email yang valid.

## Operasional

- Setiap transisi lifecycle modul dicatat sebagai satu baris
  `module=<nama> state=<state>`. Saat `mailer` berstatus `disabled`, log
  menyertakan `reason=mailer_disabled` (`MAILER_ENABLED=false`).
- Provider `log` mencatat `mail.log subject=<subject>` tanpa isi pesan.
- Pengiriman SMTP terlihat sebagai job `mail.send`; korelasinya memakai
  `job_id` pada log [Job](job).
- Status modul dapat diperiksa melalui endpoint privat
  `GET /internal/health/modules`.
- Untuk email berkala, daftarkan [scheduler](scheduler) yang memicu job
  `mail.send` atau handler aplikasi yang memanggil `mailer.Send`.

## Contoh penggunaan

- Verifikasi akun, reset password, dan konfirmasi perubahan email.
- Notifikasi task, komentar, atau perubahan status.
- Welcome email dan onboarding.
- Invoice, receipt, atau bukti pembayaran.
- Alert admin saat job `dead` atau health check gagal.
- Digest mingguan dan laporan otomatis.

## Batasan

Satu pesan memiliki satu penerima (`To`); belum ada CC, BCC, atau lampiran.
Untuk kebutuhan tersebut, kirim beberapa pesan atau gunakan layanan email
khusus. Pengiriman berjalan di proses yang sama dengan web server, sehingga
bukan pengganti layanan email terdistribusi untuk volume sangat besar.
