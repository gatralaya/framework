---
title: Modul WhatsApp
description: Pairing perangkat WhatsApp, pengiriman OTP, bot sederhana, dan API kirim pesan terautentikasi.
section: Fitur
order: 3
---

## Ringkasan

`whatsapp` adalah modul bawaan di `internal/modules/whatsapp/` yang menyediakan
pairing perangkat WhatsApp, pengiriman OTP, bot perintah sederhana, dan API
kirim pesan terautentikasi.

- Halaman pairing: `/app` memakai rute `/api/whatsapp/*`.
- API kirim: `POST /{username}/api/whatsapp/send` (juga tersedia tanpa prefix
  username untuk klien sesi).
- Registrasi: `framework.RegisterModuleNamed("whatsapp", Register)`, diikuti
  blank import di `internal/framework/builtins/modules.go`.

## Autentikasi API kirim

Endpoint kirim memerlukan JWT pengguna yang valid. JWT dapat dikirim lewat
cookie sesi atau header `Authorization: Bearer <token>`. Identitas pengguna
diambil dari JWT, sehingga satu pengguna tidak dapat mengirim atas nama
pengguna lain.

Pengguna juga harus memiliki perangkat WhatsApp miliknya yang sudah paired dan
terhubung. Jika tidak ada perangkat yang siap, permintaan gagal dengan status
not-ready.

## Format pesan yang didukung

Field `type` menentukan format pesan. Field wajib dan opsional:

- `to` (wajib): nomor telepon penerima.
- `type` (wajib): `text`, `image`, `video`, `audio`, `document`, `sticker`,
  `location`, `contact`, atau `reaction`.
- `text`: isi teks atau caption.
- `media_url`: sumber media untuk format media.
- `file_name`, `mime_type`: metadata media.
- `location`: objek dengan `latitude` dan `longitude`, serta `name` dan
  `address` opsional.
- `contact`: objek dengan `display_name`, `phone`, dan/atau `vcard`.
- `reply_to`: ID pesan yang dikutip, dipakai untuk reaksi.

## Contoh permintaan

```json
{
  "to": "08123456789",
  "type": "text",
  "text": "Halo dari API"
}
```

Respons sukses:

```json
{
  "message_id": "...",
  "status": "sent",
  "to": "628123456789",
  "type": "text"
}
```

## Token API

Token pengguna dapat diambil dari pengaturan aplikasi pada tab WhatsApp:

- `GET /api/whatsapp/token` atau `GET /{username}/api/whatsapp/token`
  mengembalikan `{ "token": "...", "user_id": "..." }`.
- `POST /api/auth/token/regenerate` membuat token baru, menimpa token lama,
  memperbarui cookie sesi, dan mengembalikan `{ "token": "..." }`.

Token lama menjadi tidak valid setelah regenerate. Di UI, tombol "Salin token"
menyalin token, dan tombol "Regenerate token" membuat token baru.

## Pengiriman massal (blast)

UI pengaturan WhatsApp mendukung beberapa nomor sekaligus. Pisahkan nomor
dengan koma. Validasi nomor dilakukan sebelum pengiriman. Pengiriman dilakukan
serial melalui antrian perangkat (bukan paralel), sehingga jeda dan batas per
jam tetap berlaku. UI menampilkan progres, misalnya `0/10 pending`,
`1/10 terkirim`, hingga `10/10 sent`.

## Berkas dan media

Selain URL media, UI mendukung unggah berkas dari perangkat. Berkas dikonversi
menjadi data URL dan dikirim sebagai `media_url`. Endpoint juga menerima
`media_url` berupa data URL. Format yang tersedia: teks, gambar, video, dan
dokumen.

## Status error

- `401 Unauthorized`: JWT tidak ada, invalid, atau kedaluwarsa.
- `400 Bad Request`: penerima atau payload invalid.
- `429 Too Many Requests`: pembatasan laju pengiriman tercapai.
- `503 Service Unavailable`: perangkat WhatsApp belum paired atau belum
  terhubung.
- `500 Internal Server Error`: kegagalan pengiriman.

## Audit dan pembatasan laju

Setiap pengiriman API keluar dicatat pada tabel `message_log` dengan pengguna,
perangkat, penerima, format, dan hasilnya. Pengiriman mengikuti jeda dan batas
per jam yang berlaku pada perangkat WhatsApp.

## Terkait

- [Modul](modules) — struktur, registrasi, dan konvensi modul.
- [Modul Workspaces](workspaces-module) — batas data kolaboratif.
