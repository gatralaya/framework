---
name: review
description: Meninjau perubahan kode Gatra terhadap spesifikasi, mencari bug yang dapat ditindaklanjuti, dan melaporkan validasi tanpa mengubah kode.
---

# Review Perubahan Kode Gatra

Gunakan skill ini untuk meninjau implementasi atau diff kode di Gatra Framework.
Tujuannya menemukan masalah yang berdampak pada kebenaran, keamanan, kompatibilitas,
atau perilaku yang diminta—bukan mengulang implementasi atau memberi komentar gaya.

Skill ini merupakan prosedur untuk reviewer, bukan pengganti
`.opencode/skills/feature/SKILL.md` yang memandu pembangunan fitur. Untuk review
keamanan khusus, ikuti prosedur security review yang berlaku; skill ini tidak
menggantikan pemeriksaan tersebut.

## Prosedur

1. **Tetapkan ruang lingkup dan kriteria penerimaan**
   - Gunakan permintaan pengguna, spek, dan plan yang sudah disetujui sebagai
     checklist penerimaan. Jangan menilai implementasi terhadap ide yang belum
     disetujui.
   - Identifikasi diff yang diminta untuk ditinjau (perubahan worktree, commit,
     atau PR). Jangan memasukkan perubahan lain ke ruang lingkup.
   - Jika spesifikasi tidak lengkap, jangan mengarang persyaratan. Tinjau
     perilaku yang dapat dibuktikan dari permintaan dan tandai batasannya.
2. **Pahami perubahan dan konteks terdekat**
   - Baca diff dan file terkait secukupnya untuk memahami alur, kontrak, serta
     pola modul yang sudah ada.
   - Periksa call site, validasi, error handling, otorisasi, state/data yang
     terdampak, i18n, dan tes bila relevan.
   - Jangan melakukan pencarian luas yang tidak diperlukan untuk membuktikan
     atau menyangkal potensi masalah.
3. **Cari masalah yang berdampak**
   - Utamakan bug konkret, regresi, ketidakcocokan dengan spesifikasi, celah
     validasi/otorisasi, kegagalan penanganan error, atau kasus tepi yang luput.
   - Pastikan setiap temuan benar-benar disebabkan oleh perubahan yang ditinjau.
     Jangan laporkan dugaan tanpa bukti atau masalah yang sudah ada sebelumnya.
   - Abaikan preferensi gaya, saran refaktor, dan nitpick yang tidak menyebabkan
     perilaku salah.
   - Untuk perubahan database atau konkurensi, verifikasi paling sedikit:
     atomisitas dan idempotensi operasi lintas request, batas retry/backoff,
     pembukaan/eviction/penutupan handle, pembukaan tenant in-flight,
     lease pada operasi aktif, backpressure, dan isolasi antar tenant.
   - Untuk review sharding, resolver, pool, atau shutdown, pastikan tidak ada
     satu jalur yang dapat menutup atau menghancurkan resource yang masih dipakai.
     Context timeout tidak boleh otomatis menjadi penutupan paksa resource
     berlease kecuali kontrak penutupan paksa memang disetujui secara eksplisit.
   - Untuk review metrik dan performa, jangan mengubah hasil smoke benchmark
     menjadi klaim kapasitas produksi. Klaim kapasitas memerlukan host, storage,
     versi runtime/driver, dataset, profil beban, konkurensi, durasi,
     p95/p99, error rate, `SQLITE_BUSY`, dan batas resource yang disepakati.
4. **Validasi secara terarah**
   - Jalankan tes atau pemeriksaan terkecil yang relevan bila tersedia dan aman.
     Jangan mengubah kode selama review.
   - Untuk perubahan lifecycle/konkurensi, utamakan tes yang memicu keadaan
     in-flight dan resource berlease, bukan hanya tes deterministik normal.
   - Jika pemeriksaan gagal, laporkan hasil dan apakah kegagalan tampak terkait
     dengan diff. Jangan menyatakan pemeriksaan lulus bila tidak dijalankan.
5. **Laporkan dan serahkan temuan**
   - Urutkan temuan dari yang paling berdampak dan beri ID stabil (`R1`, `R2`,
     ...). Pertahankan ID saat temuan yang sama ditinjau ulang.
   - Setiap temuan harus menunjuk lokasi spesifik, kriteria spek/plan yang
     dilanggar, kondisi pemicu, perilaku aktual, dan dampaknya. Tambahkan
     saran perbaikan hanya bila membantu; builder tetap menentukan
     implementasinya.
   - Kirim laporan ke koordinator/orchestrator, bukan mengedit kode. Koordinator
     meneruskan laporan lengkap ke feature-builder agar kedua agent bekerja
     dari kriteria dan temuan yang sama. Jangan mengandalkan komunikasi agent
     langsung kecuali runtime memang menyediakannya.
   - Status protokol baru adalah `APPROVED` atau `FINDINGS`. Untuk kompatibilitas
     format lama, `PASS` ekuivalen `APPROVED`, `CHANGES_REQUESTED` ekuivalen
     `FINDINGS`, dan `BLOCKED` berarti eskalasi ke manusia.
   - Jika tidak ada masalah yang terbukti, nyatakan `APPROVED`, checklist spek/plan
     yang terpenuhi, tes yang dijalankan, dan batas review yang tersisa.
6. **Tinjau ulang sampai keputusan akhir**
   - Saat menerima diff baru, periksa ulang setiap ID temuan sebelumnya dan
     statusnya: `FIXED`, `OPEN`, atau `DISPUTED`. Verifikasi perbaikan pada
     kode dan tes; klaim builder saja tidak cukup untuk menutup temuan.
   - Tinjau diff terbaru untuk regresi baru, lalu jalankan pemeriksaan relevan
     lagi. Temuan baru mendapat ID berikutnya.
   - Beri `APPROVED` hanya bila tidak ada temuan actionable terbuka, seluruh
     checklist spek/plan terverifikasi, dan semua pemeriksaan wajib lulus.
     Pengecualian hanya dapat diterima dengan keputusan eksplisit dari pengguna;
     catat sebagai risiko yang diterima, bukan temuan yang telah diperbaiki.
   - Jika temuan diperselisihkan, spesifikasi tidak cukup jelas, atau tidak ada
     kemajuan yang memungkinkan verifikasi, tandai `BLOCKED` dan minta keputusan
     manusia. Jangan menyatakan lolos atau mengulang tanpa batas tanpa
     menjelaskan blocker.

## Tingkat prioritas

- **P1 — Tinggi:** merusak alur inti atau menyebabkan dampak serius pada data,
  akses, atau ketersediaan dalam kondisi penggunaan yang wajar.
- **P2 — Sedang:** perilaku penting salah atau regresi yang memengaruhi sebagian
  pengguna/kondisi, dengan workaround terbatas.
- **P3 — Rendah:** bug berdampak terbatas yang tetap dapat direproduksi dan
  layak diperbaiki.

Gunakan prioritas hanya untuk temuan konkret. Jangan menurunkan prioritas agar
temuan spekulatif tampak layak dilaporkan.

## Format laporan

Laporan review awal:

```text
Review: APPROVED | FINDINGS | BLOCKED
Basis: spek/plan yang ditinjau
Checklist: [x] kriteria terverifikasi; [ ] kriteria belum terpenuhi
Temuan:
- R1 [P1]: Judul singkat yang menyebut dampaknya
  Lokasi: path/file.go:42
  Kriteria: butir spek/plan yang dilanggar
  Kondisi: keadaan yang memicu masalah
  Dampak: perilaku salah dan mengapa penting
  Saran: opsional
Validasi: perintah — hasil
Blocker: alasan atau "tidak ada"
Batas review: metrik, beban, atau bukti yang tidak tersedia dan relevan
```

Saat review ulang, laporkan status tiap ID lama (`FIXED`, `OPEN`, `DISPUTED`),
temuan baru, checklist, dan validasi terbaru. `APPROVED` berarti fitur memenuhi
kriteria dan pemeriksaan wajib; `FINDINGS` berarti ada ketidaksesuaian yang harus
diperbaiki; `BLOCKED` berarti perlu keputusan atau bukti
tambahan. Jangan menghilangkan temuan lama dari laporan sebelum statusnya
terverifikasi atau pengecualiannya diterima pengguna.
