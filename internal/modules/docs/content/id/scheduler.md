---
title: Scheduler
description: Penjadwal interval yang hanya memasukkan job ke antrean, tanpa ticker saat nonaktif.
section: Job, scheduler, dan mailer
order: 2
---

## Ringkasan

Modul `scheduler` memicu pekerjaan berdasarkan interval. Ia **tidak
mengeksekusi pekerjaan sendiri**; scheduler hanya memasukkan job ke antrean
[Job](job). Karena itu, scheduler selalu dipasangkan dengan modul `jobs` yang
aktif.

Scheduler dianggap aktif hanya jika seluruh prasyarat berikut terpenuhi:

- `SCHEDULER_ENABLED=true`;
- `JOBS_ENABLED=true`;
- modul `jobs` berstatus `started` (minimal satu handler terdaftar);
- minimal satu schedule terdaftar.

Jika salah satu tidak terpenuhi, scheduler tetap `disabled`, ticker tidak
dibuat, dan tabel schedule tidak di-query.

## Mendaftarkan schedule

```go
scheduler.RegisterSchedule(scheduler.Schedule{
    Name:    "reports.weekly_digest",
    Every:   7 * 24 * time.Hour,
    JobName: "report.generate",
    Payload: func() []byte { return []byte(`{"scope":"weekly"}`) },
    Enabled: func() bool { return true }, // gate opsional
})
```

| Field | Keterangan |
|---|---|
| `Name` | Identitas schedule; dipakai untuk menyimpan `last_run_at` |
| `Every` | Interval antar eksekusi; wajib lebih besar dari nol |
| `JobName` | Nama handler job yang akan dimasukkan ke antrean |
| `Payload` | Fungsi payload; dievaluasi saat job dimasukkan, bukan saat registrasi |
| `Enabled` | Gate opsional untuk menyalakan atau mematikan satu schedule |

## Perilaku

- Scheduler hanya mendukung interval (`Every`), belum ekspresi cron.
- `last_run_at` disimpan di tabel `schedules`, sehingga schedule tidak berjalan
  dua kali setelah restart.
- Setiap pemanggilan memakai `DedupeKey` berbasis nama schedule dan bucket
  interval, sehingga percobaan ulang tidak menggandakan job pada jendela yang
  sama.
- Beberapa worker membagi schedule secara deterministik berdasarkan hash nama,
  jadi satu schedule ditangani oleh satu worker.
- Panic di `Enabled` atau `Payload` ditangkap dan dicatat; schedule tersebut
  dilewati tanpa mematikan proses.
- `Payload` yang tidak diisi memakai `{}`.

## Konfigurasi

| Variabel | Default | Keterangan |
|---|---|---|
| `SCHEDULER_ENABLED` | `false` | Menyalakan ticker |
| `SCHEDULER_POLL_INTERVAL` | `30s` | Seberapa sering jadwal diperiksa (minimum 15s) |
| `SCHEDULER_MAX_WORKERS` | `1` | Jumlah goroutine pemeriksa (1–2) |

## Operasional

- Setiap transisi lifecycle modul dicatat sebagai satu baris
  `module=<nama> state=<state>`. Saat `scheduler` berstatus `disabled`, log
  menyertakan `reason=`:
  - `scheduler_disabled` — `SCHEDULER_ENABLED=false`;
  - `jobs_disabled` — `JOBS_ENABLED=false`;
  - `jobs_not_started` — modul `jobs` belum berstatus `started`;
  - `no_schedules` — tidak ada schedule terdaftar.
- Eksekusi yang dilewati atau gagal dicatat dengan nama schedule, misalnya
  `module=scheduler schedule=<nama> action=enqueue error=...`.
- Status modul dapat diperiksa melalui endpoint privat
  `GET /internal/health/modules`.
- Job yang dipicu scheduler tetap mengikuti retry, timeout, dan dead-letter
  milik [Job](job).
- Untuk pengiriman email berkala, daftarkan schedule yang memicu job
  [mailer](mailer).

## Contoh penggunaan

- Maintenance harian: menghapus data, sesi, atau job terminal yang lama.
- Sinkronisasi periodik dengan layanan eksternal.
- Rekap atau digest berkala.
- Pengingat langganan dan tagihan.
- Health check ringan yang memasukkan job alert saat ada masalah.
