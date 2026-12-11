---
title: Contoh penggunaan di modul
description: Pola lengkap memakai job, scheduler, dan mailer di dalam satu modul Gatra Framework.
section: Fitur
order: 6
---

## Ringkasan

Halaman ini menunjukkan pola end-to-end untuk modul fiktif `orders`:

1. daftarkan handler job dan schedule saat modul dimuat;
2. enqueue job dari handler HTTP;
3. jalankan pekerjaan berat di handler job;
4. kirim email dari handler job atau service.

Semua pendaftaran dilakukan di `Register`, sebelum worker dijalankan. Setelah
aplikasi `Start`, modul `jobs` dan `scheduler` baru hidup jika konfigurasi dan
prasyaratnya terpenuhi.

Struktur modul contoh:

```text
internal/modules/orders/
├── module.go
├── handler.go
├── service.go
└── repository.go
```

## 1. Daftarkan handler dan schedule

`module.go`:

```go
func init() {
    framework.RegisterModuleNamed("orders", Register)
}

func Register(a *framework.App) {
    repo := NewRepository(a.DB().DB)
    if err := repo.RunMigrations(); err != nil {
        panic("orders migrations: " + err.Error())
    }

    service := NewService(repo)
    handler := NewHandler(service)

    // Handler job: tidak membuat goroutine saat didaftarkan.
    jobs.RegisterHandler("orders.export", service.ExportJob)
    jobs.RegisterHandler("orders.notify_paid", service.NotifyPaidJob)

    // Schedule: hanya memasukkan job, tidak mengeksekusi pekerjaan.
    scheduler.RegisterSchedule(scheduler.Schedule{
        Name:    "orders.daily_export",
        Every:   24 * time.Hour,
        JobName: "orders.export",
        Payload: func() []byte { return []byte(`{"scope":"daily"}`) },
        Enabled: func() bool { return a.Config().Env == "production" },
    })

    a.RegisterMount(framework.Group{
        Prefix: "",
        Routes: routes(handler),
    })
}
```

Daftarkan schedule saat `Register`. Menambah schedule setelah aplikasi berjalan
tidak menyalakan ticker yang sebelumnya `disabled`.

## 2. Enqueue job dari handler HTTP

`handler.go`:

```go
type exportRequest struct {
    UserID string `json:"user_id"`
    Scope  string `json:"scope"`
}

func (h *Handler) requestExport(w http.ResponseWriter, r *http.Request) {
    userID, ok := framework.CurrentUser(r)
    if !ok {
        framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
        return
    }

    payload, err := json.Marshal(exportRequest{UserID: userID, Scope: "monthly"})
    if err != nil {
        framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.invalid_body"))
        return
    }

    job, err := jobs.Enqueue(r.Context(), jobs.EnqueueRequest{
        Name:      "orders.export",
        Payload:   payload,
        DedupeKey: "orders:export:" + userID + ":" + time.Now().UTC().Format("2006-01"),
    })
    if err != nil {
        framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.orders_failed"))
        return
    }

    framework.JSON(w, http.StatusAccepted, map[string]string{"job_id": job.ID})
}
```

Tambahkan key `err.orders_failed` ke `locales/id.json` dan `locales/en.json`.

Kembalikan `202 Accepted` beserta `job_id` agar klien dapat memantau pekerjaan
tanpa menunggu proses selesai.

## 3. Jalankan pekerjaan di handler job

`service.go`:

```go
func (s *Service) ExportJob(ctx context.Context, payload []byte) error {
    var req exportRequest
    if err := json.Unmarshal(payload, &req); err != nil {
        return err
    }
    if err := ctx.Err(); err != nil {
        return err
    }

    // Pekerjaan berat: query data, buat file, atau panggil API eksternal.
    return s.repository.WriteMonthlyExport(ctx, req.UserID, req.Scope)
}
```

Aturan penting untuk handler:

- hormati `ctx` agar timeout dan shutdown tetap bekerja;
- kembalikan error agar job di-retry sesuai kebijakan backoff;
- buat handler idempotent karena job yang sama dapat dijalankan ulang;
- batasi payload di bawah 64 KB dan simpan referensi ID untuk data besar.

## 4. Kirim email dari job

```go
type paidEvent struct {
    Email  string `json:"email"`
    OrderID string `json:"order_id"`
}

func (s *Service) NotifyPaidJob(ctx context.Context, payload []byte) error {
    var event paidEvent
    if err := json.Unmarshal(payload, &event); err != nil {
        return err
    }

    return mailer.Send(ctx, mailer.Email{
        To:      event.Email,
        Subject: "Pembayaran diterima",
        Text:    "Pesanan " + event.OrderID + " sudah dibayar.",
    })
}
```

Enqueue job tersebut setelah pembayaran berhasil:

```go
payload, _ := json.Marshal(paidEvent{Email: email, OrderID: orderID})
_, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{
    Name:    "orders.notify_paid",
    Payload: payload,
})
```

Jika `MAILER_PROVIDER=smtp`, `mailer.Send` memasukkan job `mail.send` dan worker
`jobs` yang mengirim. Jika mailer nonaktif, provider `noop` mengembalikan `nil`
tanpa benar-benar mengirim email. Jangan menganggap email terkirim tanpa
memeriksa konfigurasi.

## 5. Aktifkan dan verifikasi

```env
JOBS_ENABLED=true
SCHEDULER_ENABLED=true
MAILER_ENABLED=true
MAILER_PROVIDER=log
```

- `JOBS_ENABLED=false`: `Enqueue` tetap menulis baris ke tabel `jobs`, tetapi
  tidak ada worker yang mengeksekusinya.
- Scheduler hanya aktif jika modul `jobs` berstatus `started`.
- `MAILER_ENABLED=false`: pengiriman menjadi `noop`, bukan error.
- Periksa `GET /internal/health/modules` untuk melihat state modul.
- Korelasikan eksekusi lewat `job_id` pada log `job.start`, `job.done`, dan
  `job.failed`.

## Checklist modul

- [ ] Modul di-import lewat blank import di `internal/framework/builtins/modules.go`.
- [ ] Handler job didaftarkan di `Register`, bukan di tengah request.
- [ ] Schedule didaftarkan di `Register` dengan nama yang stabil.
- [ ] Payload kecil, tervalidasi, dan tidak berisi data sensitif yang tidak perlu.
- [ ] Handler menghormati `ctx` dan aman dijalankan ulang.
- [ ] `DedupeKey` dipakai untuk aksi pengguna yang tidak boleh ganda.
- [ ] Email diverifikasi lewat provider yang aktif, bukan diasumsikan terkirim.

## Referensi nyata

Modul `tasks` memakai pola yang sama: handler `tasks.maintenance` dan schedule
`tasks.daily_maintenance` didaftarkan di
`internal/modules/tasks/module.go`. Gunakan modul tersebut sebagai template
saat menambahkan pekerjaan latar belakang ke modul sendiri.

Lihat juga [Job](job), [Scheduler](scheduler), dan [Mailer](mailer) untuk
detail perilaku dan konfigurasi masing-masing.
