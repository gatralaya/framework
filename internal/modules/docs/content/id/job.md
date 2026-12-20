---
title: Job
description: Antrean job persisten di SQLite untuk pekerjaan async dengan retry, timeout, dan dead-letter.
section: Fitur
order: 3
---

## Ringkasan

Modul `jobs` menyediakan antrean job persisten di SQLite dan worker in-process.
Modul ini opsional dan **aktif secara default** (`JOBS_ENABLED=true`):
atur `JOBS_ENABLED=false` untuk menonaktifkannya. Selama nonaktif,
Gatra Framework tidak menjalankan worker, tidak melakukan polling, dan tidak membuka
koneksi tambahan.

Gunakan `jobs` ketika pekerjaan:

- tidak harus selesai di dalam request HTTP,
- butuh retry otomatis atau jeda waktu sebelum dijalankan,
- perlu dilanjutkan setelah proses restart.

Untuk pekerjaan yang harus selesai sebelum response dikirim, panggil service
biasa secara langsung. Job queue bukan pengganti pemanggilan sinkron.

## Alur kerja

1. Daftarkan handler saat modul dimuat. Langkah ini tidak membuat goroutine.
2. Masukkan job dari handler HTTP, service, atau [scheduler](scheduler).
3. Worker mengambil job `pending` yang sudah jatuh tempo, menjalankannya, lalu
   menandainya `done`, menjadwalkan ulang, atau `dead`.

```go
// Didaftarkan saat modul dimuat; tidak ada worker yang dijalankan di sini.
jobs.RegisterHandler("report.generate", func(ctx context.Context, payload []byte) error {
    var req ReportRequest
    if err := json.Unmarshal(payload, &req); err != nil {
        return err
    }
    return generateReport(ctx, req)
})
```

```go
payload, _ := json.Marshal(ReportRequest{UserID: userID})
_, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{
    Name:      "report.generate",
    Payload:   payload,
    RunAt:     time.Now().Add(2 * time.Minute), // opsional: job tertunda
    DedupeKey: "report:" + userID,              // opsional: cegah duplikat
})
```

## Perilaku penting

| Aspek | Perilaku |
|---|---|
| Status job | `pending`, `running`, `done`, dan `dead` |
| Retry | Gagal sementara diulang dengan backoff eksponensial sampai `JOBS_MAX_RETRIES`, lalu menjadi `dead` |
| Timeout | Setiap handler menerima context dengan batas `JOBS_DEFAULT_TIMEOUT` |
| Idempotensi | `DedupeKey` mencegah job berkunci sama dibuat dua kali selama job belum selesai |
| Handler tidak dikenal | Job langsung menjadi `dead` dan tidak di-retry |
| Panic | Ditangkap dan diperlakukan sebagai kegagalan job; proses tetap hidup |
| Pemulihan | Job `running` yang basi dikembalikan ke `pending` saat worker dimulai |
| Payload | Maksimum 64 KB; simpan referensi ID untuk data besar |

Untuk job terjadwal, `DedupeKey` dipertahankan saat `dead` agar pemulihan atau
restart tidak mengirim job yang sama dalam jendela waktu yang sama.

## Konfigurasi

| Variabel | Default | Keterangan |
|---|---|---|
| `JOBS_ENABLED` | `true` | Menyalakan worker |
| `JOBS_MAX_WORKERS` | `1` | Jumlah worker (1–2) |
| `JOBS_POLL_INTERVAL` | `5s` | Jeda antar putaran polling (minimum 2s) |
| `JOBS_DEFAULT_TIMEOUT` | `30s` | Batas waktu eksekusi satu job |
| `JOBS_MAX_RETRIES` | `3` | Jumlah percobaan maksimum per job |
| `JOBS_BACKOFF` | `5s` | Backoff awal antar percobaan |

## Operasional

- Setiap transisi lifecycle modul dicatat sebagai satu baris
  `module=<nama> state=<state>`. Saat `jobs` berstatus `disabled`, log
  menyertakan `reason=`:
  - `jobs_disabled` — `JOBS_ENABLED=false`;
  - `no_handlers` — tidak ada handler terdaftar.
- Eksekusi job dicatat sebagai `job.start`, `job.done`, dan `job.failed`
  beserta `job_id` untuk korelasi log.
- Status modul dapat diperiksa melalui endpoint privat
  `GET /internal/health/modules`.
- [Scheduler](scheduler) hanya memasukkan job ke antrean ini; modul `jobs` harus
  berstatus `started` agar scheduler ikut aktif.
- [Mailer](mailer) memakai job `mail.send` saat provider SMTP dipakai.

## Contoh penggunaan

- Mengirim email atau notifikasi di luar request path.
- Menghasilkan laporan, ekspor CSV, atau PDF.
- Memanggil API pihak ketiga dengan retry otomatis.
- Menjalankan reminder atau follow-up yang ditunda (`RunAt` di masa depan).
- Membersihkan data lama secara berkala.
- Memproses operasi idempotent seperti "kirim invoice #123".

## Batasan

Antrean berjalan di proses yang sama dengan web server dan memakai SQLite yang
sama. Ini menjaga deployment tetap sederhana, tetapi bukan pengganti antrean
terdistribusi untuk beban yang sangat besar atau banyak node.
