---
title: Benchmark k6
description: Cara menjalankan benchmark k6 untuk Gatra Framework dan hasil baseline lokal per endpoint.
section: Panduan
order: 8
---

## Tujuan

Halaman ini mendokumentasikan cara mengukur performa dasar Gatra Framework dengan
[k6](https://k6.io/) pada endpoint publik. Ini **bukan** angka SLO produksi;
hasil sangat dipengaruhi mesin, data, konfigurasi, dan jaringan.

## Prasyarat

- Binary Gatra Framework sudah dibangun (`go build -o /tmp/gatra-bench ./cmd/gatra`).
- `k6` terpasang (`k6 version`).
- Jalankan server pada port/DB terpisah agar tidak mengganggu data lokal.

## Menjalankan server untuk benchmark

Contoh menjalankan binary secara lokal (production mode, DB sementara):

```bash
mkdir -p /tmp/gatra-bench-data
PORT=13100 APP_ENV=production BASE_URL=http://127.0.0.1:13100 \
  DATABASE_URL=/tmp/gatra-bench-data/app.db SESSION_SECRET=bench-secret \
  /tmp/gatra-bench
```

Pastikan sehat:

```bash
curl -i http://127.0.0.1:13100/health
```

## Skrip k6

Repo menyertakan skrip smoke/load: `scripts/k6/smoke.js`.

Karena tipe respons berbeda (JSON vs HTML, dan ada redirect), benchmark yang
bermakna sebaiknya **dipisah per endpoint** (jangan dicampur), agar angka
latensi/throughput tidak saling menutupi.

Target yang diukur:

| Endpoint | Jenis respons | Status | Ukuran body (contoh) |
|---|---|---:|---:|
| `GET /health` | JSON (`application/json`) | 200 | 15 B |
| `GET /` | HTML landing (`text/html; charset=utf-8`) | 200 | 37.8 KB |
| `GET /docs` | Redirect ke halaman default docs | 302 | 41 B |
| `GET /docs/id/introduction` | HTML docs SSR (`text/html; charset=utf-8`) | 200 | 12.2 KB |
| `GET /api/docs/id/introduction` | JSON docs API (`application/json`) | 200 | 6.6 KB |

Jalankan satu endpoint per run. Skrip default menguji `/health`, memakai 20 VU
selama 15 detik, dan tidak memberi jeda antar-request:

```bash
BASE_URL=http://127.0.0.1:13100 TARGET=/health k6 run scripts/k6/smoke.js
```

Ganti `TARGET` dengan `/`, `/docs`, `/docs/id/introduction`, atau
`/api/docs/id/introduction` untuk menguji endpoint lain. `VUS` dan `DURATION`
bisa dioverride lewat environment, misalnya `VUS=50 DURATION=30s`. Skrip tidak
memakai `sleep`, sehingga tidak membatasi laju request dari sisi klien.

## Baseline lokal per endpoint tanpa jeda klien

Benchmark dijalankan secara lokal pada 2026-12-06 (Linux, Intel Core i5-12600H
16 CPU, `k6 v1.6.1`, binary Go 1.27.1 dari `go build ./cmd/gatra`,
`APP_ENV=production`, SQLite DB sementara). Pengukuran ini historis; pada saat
run, URL tanpa locale `/docs/introduction` dan `/api/docs/introduction`
digunakan. URL tersebut tetap menjadi endpoint kompatibilitas dan redirect atau
melayani dokumen sesuai locale default saat ini. Konfigurasi per run: **20 VU
konstan, 15 detik, tanpa jeda**, satu endpoint per run. k6 dan server berjalan
di mesin yang sama.

| Endpoint | Req | Req/s | Gagal | Avg | p95 | Max |
|---|---:|---:|---:|---:|---:|---:|
| `GET /health` | 658,862 | 43,920 | 0.00% | 0.39ms | 0.92ms | 5.86ms |
| `GET /` | 164,372 | 9,934 | 0.00% | 1.87ms | 3.54ms | 1.54s |
| `GET /docs` | 550,585 | 36,704 | 0.00% | 0.47ms | 1.09ms | 8.10ms |
| `GET /docs/id/introduction` (historis: `/docs/introduction`) | 290,350 | 17,608 | 0.00% | 1.01ms | 2.20ms | 1.49s |
| `GET /api/docs/id/introduction` (historis: `/api/docs/introduction`) | 454,106 | 30,271 | 0.00% | 0.56ms | 1.41ms | 10.59ms |

## Analisis dan tafsiran

### Perbedaan throughput antar-endpoint

- `/health` mencapai **43.920 req/s** dengan p95 **0,92 ms**. Endpoint ini hanya
  mengembalikan JSON kecil, sehingga menjadi jalur paling ringan dalam pengujian.
- `/docs` mencapai **36.704 req/s** dengan p95 **1,09 ms**, tetapi angka ini
  hanya mengukur respons redirect 302. Redirect tidak diikuti oleh skrip, jadi
  angka tersebut bukan throughput halaman docs yang dituju.
- `/api/docs/id/introduction` mencapai **30.271 req/s** dengan p95 **1,41 ms**
  pada pengukuran historis melalui `/api/docs/introduction`.
  Respons JSON lebih besar dari `/health`, dan throughput-nya lebih rendah,
  tetapi tetap lebih tinggi daripada halaman HTML.
- Halaman HTML SSR lebih berat: `/docs/id/introduction` mencapai **17.608 req/s**
  pada pengukuran historis melalui `/docs/introduction`
  (p95 **2,20 ms**), sedangkan landing `/` mencapai **9.934 req/s**
  (p95 **3,54 ms**). Body landing yang lebih besar turut meningkatkan data yang
  harus dibuat dan dikirim per request.

Pola ini konsisten dengan biaya kerja dan ukuran respons yang berbeda, tetapi
angka ini tidak mengisolasi biaya rendering, serialisasi, atau transfer satu
per satu. Karena k6 dan server berjalan di mesin yang sama, throughput halaman
besar juga dipengaruhi kemampuan mesin menangani dan memindahkan data.

### Latensi, error, dan lonjakan

Semua endpoint mengembalikan status yang diharapkan dengan **0% request gagal**
pada run ini. Untuk melihat pengalaman mayoritas request, p95 lebih berguna
daripada nilai max: p95 berada di kisaran **0,92–3,54 ms**. Namun max pada
landing (**1,54 s**) dan halaman docs (**1,49 s**) menunjukkan lonjakan
tail-latency yang perlu diperhatikan. Data benchmark ini saja tidak cukup untuk
menentukan apakah lonjakan berasal dari aplikasi, runtime, sistem operasi,
atau persaingan resource dengan k6.

### Batas kesimpulan

Angka req/s adalah throughput yang tercapai dengan **20 VU tanpa think-time**,
bukan kapasitas maksimum server atau prediksi trafik produksi. Ini model
closed-loop: setiap VU mengirim request berikutnya setelah respons sebelumnya
selesai, sehingga laju request ikut turun bila respons melambat. Selain itu,
k6 dan server berbagi CPU, run hanya 15 detik, dan endpoint diuji satu per satu.

Hasil ini menunjukkan bahwa pada kondisi lokal tersebut semua endpoint
menjawab tanpa error dan dengan p95 rendah, tetapi belum membuktikan kapasitas
di bawah beban kedatangan tetap atau campuran trafik nyata. Untuk menetapkan
kapasitas, jalankan k6 dari mesin terpisah, naikkan laju kedatangan atau VU
bertahap, lakukan run lebih lama/berulang, dan pantau CPU, memori, serta
latensi p95/p99. Investigasi lonjakan max juga memerlukan pengukuran/profiling
server saat benchmark.

