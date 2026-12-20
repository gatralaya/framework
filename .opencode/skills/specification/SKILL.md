---
name: specification
description: Standar untuk menemukan kebutuhan, menulis, dan memvalidasi spesifikasi fitur yang jelas, terukur, dapat diuji, dan siap diimplementasikan.
---

# Standar Spesifikasi Fitur

Gunakan skill ini setiap kali `@planner` membuat atau mengubah spesifikasi
produk/fitur. Spesifikasi adalah kontrak antara pemilik kebutuhan, builder, dan
reviewer; bukan rencana implementasi yang menebak keputusan produk.

## Triase: spec mayor atau jalur minor

Sebelum menulis spec, klasifikasikan dampak permintaan. Ukuran perubahan bukan
jumlah baris atau file; utamakan dampak produk, risiko, dan kebutuhan keputusan.

- **Mayor — wajib spec:** menambah modul/halaman/CRUD atau alur/kapabilitas
  berarti; mengubah kontrak API/data, integrasi, auth/permission, arsitektur,
  keamanan, atau operasi berisiko; perubahan lintas modul atau beberapa tahap
  yang memiliki dependency nyata; atau memerlukan keputusan produk material
  dengan dampak berarti.
- **Minor — tanpa spec:** perbaikan terisolasi pada fitur yang sudah ada,
  seperti bug fix kecil atau penyesuaian UI/copy/layout, bila tujuan jelas,
  dampaknya rendah, tidak mengubah kontrak data/API/auth/permission/arsitektur,
  dan tidak menyisakan keputusan material. Perubahan beberapa file yang
  berdekatan dalam satu fitur tetap dapat minor.
- **Borderline:** jika scope atau dampak belum jelas, klarifikasi keputusan yang
  material. Jangan membuat spec hanya karena permintaan memakai kata
  “implement” atau “extend”; bila perubahan tetap terisolasi dan berisiko
  rendah setelah klarifikasi, gunakan jalur minor. Label “minor” dari pengguna
  menjadi petunjuk, tetapi tidak menghapus kebutuhan spec jika dampak objektif
  perubahan ternyata mayor.

Untuk permintaan minor, jangan membuat spec, meminta approval spec, atau
memulai workflow planner-orchestrator-builder-reviewer. Sampaikan klasifikasi
dan alasan secara singkat. Jika pengguna meminta implementasi, lanjutkan melalui
jalur implementasi biasa tanpa spec atau handoff perencanaan tambahan. Tetap
ikuti konvensi kode dan validasi terfokus yang relevan.

## Prinsip

1. **Mulai dari masalah dan hasil pengguna.** Jelaskan siapa yang mengalami
   masalah, kondisi saat ini, dampaknya, dan hasil yang ingin dicapai sebelum
   menetapkan solusi.
2. **Berbasis bukti.** Periksa permintaan, perilaku/kode yang sudah ada,
   dokumen sumber, dan batas repo yang relevan. Bedakan fakta terverifikasi,
   asumsi, rekomendasi, dan keputusan yang sudah disetujui. Cantumkan referensi
   repo untuk fakta penting agar builder dapat memeriksanya.
3. **Standar industri diverifikasi, bukan diasumsikan.** Untuk domain dan risiko
   yang relevan, identifikasi standar, regulasi, atau panduan industri yang
   benar-benar berlaku. Verifikasi edisi/status terkini melalui sumber resmi
   atau sumber primer; jangan mengandalkan ingatan model atau menyebut sesuatu
   “terbaru” tanpa pemeriksaan. Catat organisasi/penerbit, identitas dan versi
   atau edisi, status, tanggal pemeriksaan/publikasi bila tersedia, serta tautan
   sumber. Hubungkan hanya persyaratan yang relevan ke `FR-*`, `NFR-*`, atau
   `AC-*`; jangan menyalin standar panjang lebar atau menambahkan standar yang
   tidak berdampak pada scope. Bedakan standar wajib/regulasi dari rekomendasi
   dan panduan, tandai draft sebagai draft, dan jangan mengklaim kepatuhan tanpa
   bukti validasi. Jika standar terbaru berbenturan dengan batas repo,
   kompatibilitas, atau keputusan produk, jelaskan trade-off dan minta keputusan
   pemilik kebutuhan alih-alih mengubah scope diam-diam.
4. **Pemilik kebutuhan memegang keputusan.** Jangan mengarang keputusan yang
   memengaruhi perilaku, hak akses, data, biaya, kompatibilitas, atau UX secara
   material. Ajukan pertanyaan terarah ketika jawabannya mengubah scope atau
   kontrak; catat keputusan dan siapa yang menyetujuinya.
5. **Normatif dan tidak ambigu.** Gunakan kata “harus” untuk kewajiban. Nyatakan
   aktor, kondisi awal, pemicu, hasil yang terlihat, serta perilaku gagal/tepi
   jika relevan. Hindari “sesuai kebutuhan”, “berjalan normal”, atau syarat yang
   memerlukan interpretasi builder.
6. **Terukur dan dapat ditelusuri.** Beri ID stabil pada requirement (`FR-01`,
   `NFR-01`), acceptance criteria (`AC-01`), dan task (`T1`). Hubungkan setiap
   requirement ke acceptance criteria dan task/validasi yang membuktikannya.
   Jangan membuat matriks formal terpisah jika referensi ID di bagian sudah
   cukup.
7. **Proporsional dan ringkas.** Sertakan hanya detail yang memengaruhi scope,
   keputusan, implementasi, atau validasi. Jangan mengisi bagian dengan
   “tidak berubah/tidak berlaku”; hilangkan saja bila tidak relevan.
8. **Scope terkunci.** Tulis non-goal dan batas eksplisit. Perubahan terhadap
   keputusan yang telah disetujui memerlukan keputusan manusia baru dan revisi
   spec sebelum implementasi.

## Efisiensi konteks dan token

- Buat spec sesingkat mungkin, tetapi tetap mandiri dan dapat diuji. Hindari
  mengulang masalah, requirement, keputusan, atau kriteria di beberapa bagian.
- Gunakan konteks dan bukti yang sudah tersedia. Telusuri hanya file/sumber yang
  relevan; pilih pencarian dan cuplikan terarah daripada membaca atau merangkum
  area repo yang luas.
- Catat referensi sumber, bukan salinan panjang kode, dokumen, log, atau chat.
  Jangan mengulang discovery atau mendelegasikan pekerjaan bila tidak menambah
  bukti/keputusan yang diperlukan.
- Jangan membuat matriks traceability, tabel, atau subbagian terpisah jika
  tautan ringkas di requirement, kriteria, dan task sudah cukup.
- Jangan menulis spec untuk jalur minor. Untuk spec mayor, gabungkan bagian
  terkait dan hilangkan bagian opsional yang tidak berdampak; jangan membuat
  placeholder atau daftar “N/A”.

## Batas arsitektur UI manage Gatra

Untuk CRUD/manage UI yang memerlukan login, gunakan keputusan arsitektur yang
sudah disetujui di `docs/requirements/private-app-ui/spec.md`: App memiliki satu SPA,
shell, router, dan registry; halaman React serta client API tetap dimiliki
modul domain dan berkontribusi melalui `view/private-app.tsx`. URL halaman lama
dan API backend modul tetap dipertahankan. Spec fitur baru harus memperlakukan
ini sebagai batas repo, bukan membuka lagi pilihan shell atau SPA per modul.
Ubah batas tersebut hanya jika pengguna secara eksplisit meminta pengecualian
dan menyetujui revisi keputusan arsitektur.

## Prosedur discovery

1. Ambil tujuan dan konteks dari permintaan; periksa repo/dokumen hanya untuk
   fakta yang memengaruhi perilaku, batas, integrasi, atau validasi.
2. Pisahkan fakta (dengan referensi), asumsi, keputusan, dan pertanyaan terbuka.
   Jangan mengklaim telah memeriksa sumber yang belum dibaca.
3. Klarifikasi hanya keputusan yang material dan belum terjawab. Ringkas opsi
   serta trade-off; jangan menandai rekomendasi sebagai keputusan.
4. Susun spec ringkas, cek kesiapan, lalu minta approval manusia.

## Struktur spesifikasi

Untuk spec mayor, pastikan informasi berikut tersedia; gabungkan dalam beberapa
bagian yang jelas, bukan satu heading per butir:

1. **Metadata dan konteks** — judul, status, owner/approver, tanggal; masalah,
   pengguna terdampak, bukti, tujuan, ukuran keberhasilan, scope, dan non-goals.
2. **Kebutuhan dan batas** — aktor/alur serta requirement (`FR-*`); constraint
   data/API/integrasi/kompatibilitas dan quality attribute (`NFR-*`) hanya jika
   terdampak. Pisahkan keputusan, asumsi, risiko, dan pertanyaan terbuka bila ada.
3. **Kriteria dan pelaksanaan** — acceptance criteria (`AC-*`) yang dapat diuji,
   task koheren (`T1..Tn`) dan validasi. Nyatakan dependency, rollout, migrasi,
   monitoring, atau operasi hanya bila dibutuhkan.

Jangan mengarang target angka atau menetapkan solusi internal tanpa kebutuhan.
Spec belum siap approval bila masih ada pertanyaan terbuka yang mengubah scope
atau perilaku material.

## Kualitas acceptance criteria dan backlog

- Kriteria harus falsifiable: reviewer dapat menentukan lulus/gagal dari
  perilaku atau bukti tertentu.
- Satu kriteria menguji satu hasil utama; sebutkan batas, nilai, state, atau
  respons yang diharapkan jika relevan.
- Kriteria tidak boleh menentukan detail implementasi internal kecuali detail
  tersebut adalah constraint yang disetujui.
- Gunakan prioritas (`Must`, `Should`, `Could`, `Won't`) hanya bila scope memang
  dibagi ke beberapa rilis; jangan mengubah prioritas tanpa persetujuan.
- Pastikan semua `FR-*` yang wajib memiliki satu atau lebih `AC-*`; setiap `AC-*`
  tercakup oleh task dan validasi.
- Backlog tidak boleh menyamarkan keputusan terbuka sebagai asumsi. Jangan mulai
  implementasi atas bagian yang menunggu persetujuan.
- Untuk perubahan besar, tentukan validasi integrasi/E2E dan rollout yang perlu;
  cakupan lain cukup divalidasi secara terfokus.

## Approval dan status

- `Draft`: discovery atau penulisan masih berlangsung.
- `Ready for approval`: spec lengkap untuk diputuskan manusia; tidak berarti
  sudah disetujui.
- `Approved`: hanya setelah manusia memberi persetujuan eksplisit. Catat tanggal
  approval dan keputusan/scope yang disetujui.
- Jangan menafsirkan diam, permintaan revisi, atau persetujuan satu detail
  sebagai approval seluruh spec.
- Jika persetujuan mengubah scope atau requirement, revisi spec dan minta
  approval atas versi terbaru sebelum eksekusi.

## Checklist sebelum handoff

- [ ] Masalah, aktor, kondisi sekarang, dan hasil yang diinginkan jelas.
- [ ] Fakta penting bersumber; scope, keputusan, asumsi, dan pertanyaan terbuka jelas.
- [ ] Standar/panduan yang relevan diverifikasi dari sumber resmi, versinya
      dicatat, dan persyaratan yang diterapkan tertaut ke requirement/kriteria;
      klaim kepatuhan didukung validasi.
- [ ] Requirement dan acceptance criteria dapat dipahami mandiri, diuji, serta
  saling tertelusur ke task/validasi.
- [ ] Risiko, dependency, status approval, dan operasi yang relevan tercakup.
- [ ] Spec ringkas, konsisten, tanpa klaim yang belum didukung bukti.

## Skeleton untuk spec baru

Gunakan sebagai titik awal; gabungkan atau hapus bagian yang tidak relevan.
Jangan mengisi placeholder dengan asumsi yang belum disetujui.

```markdown
# <Nama Fitur> — Specification

**Status:** Draft
**Owner/approver:** <nama/peran>
**Updated:** <YYYY-MM-DD>
**Related:** <spec, issue, source document>

## 1. Problem and context
## 2. Goals and success measures
## 3. Scope and non-goals
## 4. Actors and workflows
## 5. Requirements
### FR-01 [Must] <observable behavior>
### NFR-01 [if applicable] <measurable quality constraint>
## 6. Data, interfaces, and constraints
## 7. Decisions, assumptions, risks, and open questions
## 8. Acceptance criteria
### AC-01 (covers FR-01): Given ... When ... Then ...
## 9. Task backlog
| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | ... | — | AC-01 |
## 10. Validation, rollout, and operations
```

## Lokasi dan handoff

- Simpan spec dan artefak workflow pada direktori edisi yang sesuai. `docs/specs/`
  adalah source of truth untuk fitur open-source; `docs/requirements/` adalah
  source of truth untuk fitur komersial. Jika pengguna menentukan edisi, ikuti
  itu. Jika tidak, gunakan lokasi fitur sejenis dan kepemilikan modul yang
  terverifikasi (`internal/modules/` untuk open-source, `internal/private/`
  untuk komersial); klarifikasi bila edisinya tetap ambigu.
- Untuk spec baru, gunakan `docs/specs/<slug>/spec.md` bagi fitur open-source
  dan `docs/requirements/<slug>/spec.md` bagi fitur komersial. Ikuti lokasi yang
  ditentukan manusia bila ada.
- Handoff ke `@orchestrator` cukup memuat path, status, scope, requirement IDs,
  keputusan/pertanyaan terbuka, dependency utama, dan hasil checklist.
- Untuk spec mayor, jangan mulai implementasi sebelum approval eksplisit.
  Jangan pernah mengubah status menjadi `Approved` atas nama manusia.
