---
name: mermaid-diagrams
description: Panduan menulis, mengubah, dan memvalidasi diagram Mermaid pada pasangan dokumentasi Indonesia-Inggris Gatra atau renderer Mermaid.
---

# Membuat Diagram Mermaid di Gatra

Ikuti skill ini saat menambahkan atau mengubah diagram Mermaid di dokumentasi
Gatra. Ikuti juga `.opencode/skills/docs-bilingual/SKILL.md`: setiap diagram
yang diubah harus tetap hadir pada kedua halaman locale dengan label yang
diterjemahkan dan struktur yang setara. Konten dokumentasi berada di
`internal/modules/docs/content/{id,en}/`; renderer dan gaya diagram berada di
`internal/modules/docs/view/App.tsx` serta
`static/css/app.css`.

## Alur kerja

1. Pastikan diagram membantu menjelaskan hubungan, alur, atau urutan yang sulit
   dipahami dari prosa saja. Untuk perbandingan padat, gunakan tabel.
2. Ubah diagram pada pasangan file dengan slug yang sama di `content/id/` dan
   `content/en/`. Terjemahkan label agar sesuai dengan bahasa halaman; pertahankan
   node, alur, dan makna yang setara.
3. Tulis diagram sebagai fenced code block `mermaid` di kedua halaman Markdown.
4. Rancang diagram agar ringkas dan terbaca pada lebar layar berbeda.
5. Buka kedua halaman untuk memeriksa hasil render pada tema terang dan gelap.

## Konvensi penulisan

- Gunakan `flowchart TD` sebagai pilihan awal untuk alur dan arsitektur. Gunakan
  `LR` hanya jika diagram kecil dan memang lebih mudah dipahami dari kiri ke
  kanan.
- Pertahankan satu gagasan utama per diagram. Jika diagram mulai padat, pecah
  menjadi beberapa diagram dan beri judul atau pengantar yang menjelaskan
  masing-masing.
- Gunakan ID node ASCII yang singkat dan label yang pendek, jelas, serta sesuai
  bahasa halaman. Bungkus label dengan tanda kutip jika berisi tanda baca atau
  karakter khusus.
- Susun alur dengan arah yang konsisten. Hindari edge yang saling menyilang,
  pengulangan node, dan subgraph yang tidak menambah makna.
- Sertakan prosa sebelum atau sesudah diagram untuk menjelaskan konteks dan
  kesimpulan; jangan jadikan diagram satu-satunya sumber informasi.

Contoh:

```mermaid
flowchart TD
    Browser["Browser"] --> Router["Router Go"]
    Router --> Handler["Handler"]
    Handler --> Service["Service"]
```

## Tema dan perilaku renderer

- Renderer docs memuat Mermaid secara dinamis hanya untuk halaman yang memiliki
  diagram, lalu memilih tema `neutral` atau `dark` mengikuti tema aplikasi.
- Tipografi diagram mengikuti teks prosa: renderer membaca `font-family` dan
  `font-size` dari `document.body` lalu meneruskannya ke `themeVariables`.
  Jangan menetapkan ukuran/font teks per diagram di konten. Teks diagram harus
  sama besar dengan teks halaman (prosa memakai `1rem`), jadi selalu
  bandingkan diagram dengan paragraf di sekitarnya, bukan dengan ukuran default
  Mermaid.
- Jangan menambahkan CDN, import Mermaid baru, SVG manual, loader sendiri, atau
  arahan tema `%%{init: ...}%%` di konten. Gunakan renderer yang sudah ada.
- Jangan menetapkan warna, stroke, shadow, atau drop-shadow pada node. Diagram
  harus tampil datar tanpa bayangan pada shape, cluster, edge, teks, maupun
  container. CSS aplikasi mengatur background dan border container, memberi
  border tipis pada shape, serta mematikan `filter` dan `box-shadow` secara
  eksplisit pada SVG Mermaid dan elemennya.
- Diagram berada di container yang dipusatkan dan dapat di-scroll horizontal.
  Utamakan tata letak kompak daripada mengandalkan scrolling untuk diagram yang
  terlalu lebar.
- Pertahankan `securityLevel: "strict"` pada renderer. Jangan menambahkan
  interaksi Mermaid seperti `click` untuk menggantinya.

## Validasi

Untuk perubahan konten:

1. Pastikan halaman ID dan EN memiliki slug, struktur, serta makna diagram yang
   berpasangan.
2. Jalankan `go test ./internal/modules/docs/... -count=1`.
3. Buka kedua halaman. Pastikan loader berganti menjadi diagram, elemen tidak
   bertumpuk, dan diagram tetap berada di tengah container.
4. Uji tema terang dan gelap; pastikan teks, shape, border diagram, dan
   background container tetap terbaca.
5. Periksa console browser untuk kegagalan render.

Jika mengubah renderer atau CSS, jalankan tes frontend docs:

```sh
bun run vitest run internal/modules/docs/view/App.test.tsx
bun run build
go test ./internal/modules/docs/...
```

Build frontend menghasilkan chunk Mermaid di `static/js/chunks/`. Jangan
menghapus chunk dari paket rilis: `scripts/deploy-gce.sh` membangun ulang aset,
memastikan chunk Mermaid tersedia, lalu menyertakan seluruh `static/` ke arsip
deploy.
