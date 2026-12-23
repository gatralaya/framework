---
title: Konsep kolokasi pada Gatra Framework
description: Cara Gatra Framework mengelompokkan seluruh kode satu fitur dalam satu folder modul.
section: Memulai
order: 4
---

## Cara lama: MVC / layered global

Bayangkan kamu diminta mengerjakan satu tugas sederhana: menambah field
`priority` (High / Medium / Low) di fitur `tasks`.

Pada struktur berbasis layer, file dikelompokkan berdasarkan jenis teknisnya.
Satu fitur `tasks` terpecah di 5-6 folder berbeda:

```text
app/
├── routes/
│   └── api.go                  <-- (1) Buka ini untuk cek endpoint tasks
├── controllers/
│   ├── auth_controller.go
│   ├── billing_controller.go
│   └── tasks_controller.go     <-- (2) Pindah folder ke sini
├── services/
│   ├── auth_service.go
│   ├── billing_service.go
│   └── tasks_service.go        <-- (3) Pindah folder lagi ke sini
├── repositories/
│   └── tasks_repo.go           <-- (4) Pindah lagi
├── models/
│   └── task.go                 <-- (5) Pindah lagi
└── frontend/
    └── pages/
        └── tasks/
            └── TaskForm.tsx    <-- (6) Lompat ke folder frontend
```

Saat aplikasi sudah punya 20 fitur, setiap folder di atas berisi 20 file. Untuk
satu perubahan kecil di `tasks`, kamu harus expand-collapse 6 folder berbeda dan
melewati puluhan file fitur lain yang tidak ada hubungannya.

## Cara kolokasi: Gatra Framework

File dikelompokkan berdasarkan fiturnya. Semua yang berhubungan dengan `tasks`
duduk bersebelahan di satu folder:

```text
internal/modules/tasks/
├── routes.go          <-- endpoint HTTP/JSON
├── handler.go         <-- terima request
├── service.go         <-- aturan bisnis
├── repository.go      <-- akses data
├── model.go           <-- bentuk data
├── pages.go           <-- SSR publik (kalau butuh SEO)
├── tasks_test.go      <-- unit test fitur tasks
└── view/
    └── TaskForm.tsx   <-- UI React (SPA)
```

Saat harus menambah field `priority`, kamu cukup membuka satu folder:
`internal/modules/tasks/`. Tidak perlu melompat keluar, tidak perlu mencari di
antara file `auth` atau `billing`.

## Analogi sederhana

- MVC / layered: seperti lemari arsip yang memisahkan kertas berdasarkan
  warnanya (semua nota di laci merah, semua kontrak di laci biru, semua desain
  di laci hijau). Saat mengurus Proyek A, kamu harus membuka laci merah, biru,
  dan hijau lalu memilahnya satu-satu.
- Kolokasi: seperti map khusus Proyek A (nota, kontrak, dan desain Proyek A
  semuanya ada di dalam satu map). Kalau Proyek A sudah tidak dipakai, tinggal
  buang satu map—beres.

## Di mana kode yang dipakai bersama?

Kode yang sifatnya fondasi (dipakai oleh banyak modul) tetap dipisah di luar
modul fitur:

- `internal/framework/` -> router, auth, database, config
- `internal/components/` -> tombol, modal, input React yang dipakai lintas fitur
- `cmd/gatra/` -> titik masuk aplikasi

Aturan sederhana: kalau cuma dipakai oleh `tasks`, taruh di `modules/tasks/`.
Kalau dipakai banyak fitur, baru naikkan ke folder global.