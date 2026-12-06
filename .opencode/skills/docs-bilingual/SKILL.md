---
name: docs-bilingual
description: Menulis, mengubah, menerjemahkan, atau menghapus halaman dokumentasi Gatra dengan pasangan Bahasa Indonesia dan Inggris yang konsisten.
---

# Dokumentasi Bilingual Gatra

Gunakan skill ini untuk setiap perubahan konten di
`internal/modules/docs/content/`. Dokumentasi dipublikasikan dalam Bahasa
Indonesia dan Inggris; setiap halaman wajib memiliki pasangan di kedua locale.

## Aturan pasangan

- Untuk setiap `content/id/<slug>.md`, pertahankan
  `content/en/<slug>.md` dengan basename yang sama, dan sebaliknya. Jangan
  menambahkan, mengubah, menerjemahkan, atau menghapus hanya satu sisi pasangan.
- Kedua halaman harus menyampaikan fakta, contoh, dan struktur yang setara.
  Terjemahkan judul, deskripsi, prosa, label diagram, serta komentar contoh kode;
  pertahankan identifier, perintah, nama API, dan sintaks yang harus tetap sama.
- Terjemahkan `title` dan `description`. `section` boleh berbeda bahasa tetapi
  harus mewakili kategori yang sama; pertahankan nilai `order` agar navigasi
  kedua locale memiliki urutan yang sama.
- Pertahankan slug dan tautan internal relatif yang sama agar tautan tetap berada
  di locale aktif. Untuk URL eksplisit, gunakan `/docs/{lang}/{slug}` atau
  `/api/docs/{lang}/{slug}`; jangan menambahkan tautan locale-less sebagai pola
  baru. URL lama hanya dipertahankan bila sedang menjelaskan kompatibilitas.
- Jika satu perubahan belum dapat diterjemahkan dengan akurat, jangan
  memublikasikan perubahan satu sisi. Selesaikan kedua halaman dalam perubahan
  yang sama.

## Alur kerja

1. Temukan halaman pasangan pada `content/id/` dan `content/en/`; untuk halaman
   baru, pilih satu slug yang sama untuk keduanya.
2. Terapkan perubahan ke kedua halaman. Pertahankan struktur teknis dan contoh
   yang sama, lalu lokalkan prose, frontmatter, label Mermaid, serta komentar
   kode.
3. Jika halaman memuat diagram Mermaid, ikuti juga
   `.opencode/skills/mermaid-diagrams/SKILL.md`.
4. Jalankan `go test ./internal/modules/docs/... -count=1`. Pastikan semua slug
   berpasangan dan urutan katalog tetap sama; loader dan tes katalog akan
   menolak pasangan yang hilang atau urutan yang berbeda.
5. Untuk perubahan renderer atau UI dokumentasi, jalankan tes frontend docs dan
   `bun run build` sebagaimana dijelaskan oleh skill Mermaid.

## Batas perubahan

Edit hanya halaman yang diperlukan beserta pasangan locale-nya. Jangan
mengubah kontrak API, perilaku renderer, atau isi teknis yang tidak terkait
dengan perubahan dokumentasi.
