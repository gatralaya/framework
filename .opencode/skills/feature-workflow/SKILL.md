---
name: feature-workflow
description: Mengorkestrasi pekerjaan fitur Gatra dari spek/plan yang disetujui melalui implementasi dan review berulang sampai PASS atau BLOCKED.
---

# Orkestrasi Workflow Fitur Gatra

Skill ini mengatur **handoff** antara pengguna sebagai Planner, agent utama
sebagai koordinator, `feature-builder` sebagai Executor, dan `reviewer` sebagai
peninjau read-only. Skill ini tidak menggantikan prosedur implementasi pada
`.opencode/skills/feature/SKILL.md` atau kriteria review pada
`.opencode/skills/review/SKILL.md`.

## Tanggung jawab koordinator

Agent utama yang menerima permintaan adalah koordinator workflow. Ia memiliki
state workflow dan bertanggung jawab untuk:

- mengubah kebutuhan pengguna yang telah disetujui menjadi checklist penerimaan;
- membaca hasil Builder dan Reviewer;
- meneruskan spek/plan dan laporan secara eksplisit ke agent berikutnya;
- mengulang implementasi dan review sampai `PASS` atau `BLOCKED`;
- melaporkan keputusan akhir, tes, temuan yang tersisa, dan pengecualian kepada
  pengguna.

Jangan menganggap Builder dan Reviewer dapat saling melihat percakapan atau
mengetahui pekerjaan satu sama lain. Agent tidak otomatis menerima notifikasi
review. Gunakan mekanisme handoff runtime; bila sesi agent sebelumnya sudah
berakhir, mulai tindak lanjut dengan konteks, laporan, dan diff terbaru.

## Prosedur

1. **Tetapkan baseline**
   - Pengguna adalah Planner dan pemilik keputusan. Klarifikasi ambiguitas
     material sebelum implementasi; jangan mengarang atau mengubah spek/plan
     yang telah disetujui.
   - Buat checklist kriteria penerimaan dari permintaan dan spek/plan yang
     disetujui. Catat kriteria yang wajib diuji dan quality gate yang berlaku.
   - Untuk pekerjaan fitur, baca dan ikuti
     `.opencode/skills/feature/SKILL.md` dan `CONVENTIONS.md`. Terapkan juga
     skill manual modul bila diwajibkan.
2. **Tentukan mode eksekusi**
   - Untuk pekerjaan yang layak didelegasikan dan didukung runtime, tugaskan
     implementasi kepada `.opencode/agents/feature-builder.md`.
   - Untuk perubahan kecil atau runtime tanpa delegasi, koordinator dapat
     mengerjakan implementasi sendiri, tetapi harus tetap melakukan tahap review
     terpisah memakai review skill dan menyebutkan bahwa review tidak dilakukan
     oleh agent independen.
   - Jangan mengklaim review independen jika implementer memeriksa kodenya
     sendiri.
3. **Kirim tugas implementasi**
   - Berikan Builder permintaan, checklist spek/plan yang sama, batas scope,
     panduan repo, dan kebutuhan validasi.
   - Minta Builder melaporkan diff/file yang berubah, hasil pemeriksaan, serta
     blocker. Setelah implementasi selesai, teruskan diff terbaru, checklist,
     dan hasil tes kepada Reviewer.
4. **Review dan teruskan feedback**
   - Tugaskan Reviewer secara read-only mengikuti
     `.opencode/agents/reviewer.md` dan `.opencode/skills/review/SKILL.md`.
   - Reviewer mengembalikan `PASS`, `CHANGES_REQUESTED`, atau `BLOCKED`, dengan
     checklist, hasil tes, dan temuan ber-ID stabil (`R1`, `R2`, ...).
   - Jika `CHANGES_REQUESTED`, teruskan laporan lengkap tanpa mengubah maksudnya
     ke Builder. Sertakan spek/plan dan diff terbaru agar Builder tahu review
     telah terjadi serta apa yang harus ditindaklanjuti.
5. **Tindak lanjut Builder**
   - Minta Builder merespons setiap ID sebagai `FIXED` atau `DISPUTED`, menyebut
     perubahan, bukti/tes regresi, dan hasil pemeriksaan yang dijalankan.
   - Builder tidak boleh mengabaikan temuan. Temuan yang diperselisihkan atau
     perubahan yang melampaui spek harus kembali ke Reviewer dan, bila perlu,
     pengguna untuk keputusan.
6. **Ulangi terhadap diff terbaru**
   - Setelah tindak lanjut, kirim diff terbaru, semua ID temuan sebelumnya,
     jawaban Builder, checklist, dan hasil tes terbaru kepada Reviewer.
   - Minta Reviewer memverifikasi tiap temuan (`FIXED`, `OPEN`, `DISPUTED`),
     mencari regresi atau temuan baru, dan menjalankan tes review yang relevan.
   - Ulangi handoff Reviewer → koordinator → Builder → koordinator → Reviewer.
     Jangan membatasi jumlah putaran secara arbitrer; jika tidak ada kemajuan,
     laporkan `BLOCKED` dan minta keputusan pengguna.
7. **Tentukan hasil akhir**
   - Nyatakan `PASS` hanya bila Reviewer memverifikasi checklist spek/plan,
     tidak ada temuan actionable terbuka yang belum disetujui pengguna, dan
     semua pemeriksaan wajib lulus. Cantumkan pengecualian yang secara eksplisit
     disetujui pengguna; jangan menyebutnya sebagai perbaikan.
   - Nyatakan `BLOCKED` bila spek/plan belum diputuskan, ada perselisihan atau
     blocker yang belum terselesaikan, pemeriksaan wajib tidak tersedia, atau
     tidak ada bukti cukup untuk mengonfirmasi kriteria.
   - Jangan mengklaim fitur lolos hanya karena Builder selesai atau tes Builder
     lulus. Pengguna tetap memegang keputusan menerima hasil.

## Format handoff

**Koordinator → Builder setelah review:**

```text
Status review: CHANGES_REQUESTED
Spek/plan: <tautan/path atau ringkasan kriteria yang disetujui>
Diff yang ditinjau: <commit, daftar file, atau deskripsi diff terbaru>
Laporan Reviewer:
<salin semua temuan ber-ID dan hasil validasi tanpa menghilangkan konteks>
Tindak lanjut: tanggapi setiap ID sebagai FIXED atau DISPUTED, jalankan tes,
dan laporkan file serta hasil pemeriksaan. Jangan mengubah spek/plan tanpa
persetujuan pengguna.
```

**Builder → koordinator setelah tindak lanjut:**

```text
R1: FIXED | DISPUTED
Perubahan/bukti: ...
Tes regresi: ...
Pemeriksaan: perintah — hasil
Diff terbaru: ...
```

Koordinator meneruskan respons Builder dan diff terbaru kepada Reviewer. Simpan
ID lama untuk temuan yang sama; temuan baru mendapat ID berikutnya.
