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

Untuk permintaan minor, planner tidak membuat folder/dokumen spec, tidak
meminta approval spec, dan tidak memulai workflow planner-orchestrator-builder-
reviewer. Sampaikan klasifikasi dan alasannya secara singkat, lalu biarkan
implementasi dilanjutkan langsung dari permintaan pengguna. Jalur minor tetap
harus mengikuti konvensi kode, tes terfokus, dan review yang memang relevan.

## Prinsip

1. **Mulai dari masalah dan hasil pengguna.** Jelaskan siapa yang mengalami
   masalah, kondisi saat ini, dampaknya, dan hasil yang ingin dicapai sebelum
   menetapkan solusi.
2. **Berbasis bukti.** Periksa permintaan, perilaku/kode yang sudah ada,
   dokumen sumber, dan batas repo yang relevan. Bedakan fakta terverifikasi,
   asumsi, rekomendasi, dan keputusan yang sudah disetujui. Cantumkan referensi
   repo untuk fakta penting agar builder dapat memeriksanya.
3. **Pemilik kebutuhan memegang keputusan.** Jangan mengarang keputusan yang
   memengaruhi perilaku, hak akses, data, biaya, kompatibilitas, atau UX secara
   material. Ajukan pertanyaan terarah ketika jawabannya mengubah scope atau
   kontrak; catat keputusan dan siapa yang menyetujuinya.
4. **Normatif dan tidak ambigu.** Gunakan kata “harus” untuk kewajiban. Nyatakan
   aktor, kondisi awal, pemicu, hasil yang terlihat, serta perilaku gagal/tepi
   jika relevan. Hindari “sesuai kebutuhan”, “berjalan normal”, atau syarat yang
   memerlukan interpretasi builder.
5. **Terukur dan dapat ditelusuri.** Beri ID stabil pada requirement (`FR-01`,
   `NFR-01`), acceptance criteria (`AC-01`), dan task (`T1`). Hubungkan setiap
   requirement ke acceptance criteria dan task/validasi yang membuktikannya.
   Jangan membuat matriks formal terpisah jika referensi ID di bagian sudah
   cukup.
6. **Proporsional.** Terapkan bagian yang relevan terhadap dampak fitur. Untuk
   kualitas atau risiko yang tidak berubah, tulis “tidak berubah/tidak berlaku”
   dengan alasan singkat; jangan menambah proses enterprise yang tidak memberi
   nilai.
7. **Scope terkunci.** Tulis non-goal dan batas eksplisit. Perubahan terhadap
   keputusan yang telah disetujui memerlukan keputusan manusia baru dan revisi
   spec sebelum implementasi.

## Prosedur discovery

1. Ringkas tujuan, pengguna/aktor, dan konteks penggunaan dari permintaan
   manusia.
2. Telusuri repo dan dokumen yang paling relevan untuk memetakan perilaku
   sekarang, integrasi, pola yang harus dipertahankan, serta duplikasi atau
   konflik spesifikasi. Jangan mengklaim telah memeriksa sesuatu yang belum
   dibaca.
3. Catat fakta dan sumbernya; pisahkan asumsi yang dapat diterima dari
   pertanyaan terbuka.
4. Klarifikasi keputusan material sebelum menetapkan requirement, termasuk
   perilaku normal dan edge case, permission, scope data, perubahan API/data,
   backward compatibility, dan rollout bila terdampak.
5. Jika beberapa opsi sama-sama masuk akal, jelaskan trade-off singkat dan minta
   keputusan manusia. Rekomendasi boleh diberikan, tetapi jangan menandainya
   sebagai keputusan yang disetujui.
6. Susun spec, lakukan checklist kesiapan di bawah, lalu serahkan untuk approval
   manusia.

## Struktur spesifikasi

Gunakan urutan ini. Bagian boleh digabung untuk pekerjaan kecil, tetapi jangan
menghilangkan informasi yang diperlukan untuk mengimplementasikan dan menguji
perilaku.

1. **Metadata** — judul, status (`Draft`, `Ready for approval`, atau
   `Approved`), pemilik/approver, tanggal pembaruan, dan referensi terkait.
2. **Masalah dan konteks** — pengguna terdampak, kondisi sekarang dengan bukti,
   serta alasan perubahan.
3. **Tujuan dan ukuran keberhasilan** — hasil produk yang diharapkan dan metrik
   atau indikator yang dapat diamati. Jangan mengarang target angka; tandai
   target yang menunggu keputusan.
4. **Scope dan non-goals** — apa yang termasuk, tidak termasuk, serta batas
   produk/teknis yang eksplisit.
5. **Aktor dan alur pengguna** — aktor, prasyarat, alur utama, alternatif, dan
   hasil yang terlihat. Gabungkan dengan requirement bila fitur sederhana.
6. **Functional requirements (`FR-*`)** — perilaku bernomor, termasuk state
   loading/empty/error, validasi, permission, dan edge case yang relevan.
7. **Quality attributes (`NFR-*`)** — pertimbangkan keamanan/privasi, aksesibilitas,
   performa, reliabilitas, observability, kompatibilitas, lokalisasi, dan
   operasional. Untuk aspek relevan, tulis persyaratan yang dapat diverifikasi;
   untuk aspek di luar dampak, nyatakan tidak berubah/tidak berlaku.
8. **Data dan kontrak teknis** — API, event, skema, ownership, retention,
   integrasi, dependency, serta batas kompatibilitas bila berubah. Pisahkan
   constraint yang wajib dari usulan solusi implementasi.
9. **Keputusan, asumsi, risiko, dan open questions** — bedakan keputusan yang
   disetujui (catat pemilik/tanggal bila tersedia), asumsi sementara, risiko
   beserta mitigasi, dan pertanyaan yang belum terjawab. Spec belum siap untuk
   approval bila pertanyaan terbuka mengubah scope atau perilaku material.
10. **Acceptance criteria (`AC-*`)** — kondisi yang terlihat dan dapat diuji,
    masing-masing merujuk requirement. Gunakan Given/When/Then untuk alur atau
    state kompleks; untuk perubahan sederhana, bullet observabel sudah cukup.
    Sertakan kasus negatif/edge yang penting dan hasil/error yang diharapkan.
11. **Task backlog (`T1..Tn`)** — unit kerja koheren dengan output dan validasi
    yang jelas; nyatakan dependency hanya jika benar-benar diperlukan. Hindari
    task yang hanya daftar file atau task terlalu besar untuk direview.
12. **Validation, rollout, dan operasi** — petakan test/check ke AC; sebutkan
    migrasi, rollout/rollback, monitoring, atau dukungan bila perubahan
    memerlukannya. Jangan mensyaratkan langkah operasional yang tidak relevan.

## Kualitas acceptance criteria dan backlog

- Kriteria harus falsifiable: reviewer dapat menentukan lulus/gagal dari
  perilaku atau bukti tertentu.
- Satu kriteria menguji satu hasil utama; sebutkan batas, nilai, state, atau
  respons yang diharapkan jika relevan.
- Kriteria tidak boleh menentukan detail implementasi internal kecuali detail
  tersebut adalah constraint yang disetujui.
- Prioritaskan requirement (`Must`, `Should`, `Could`, `Won't`) bila fitur dapat
  dipisah ke beberapa rilis. Prioritas adalah keputusan scope; jangan
  menurunkannya tanpa persetujuan manusia.
- Pastikan semua `FR-*` yang wajib memiliki satu atau lebih `AC-*`; setiap `AC-*`
  tercakup oleh task dan validasi.
- Backlog tidak boleh menghapus keputusan/open question yang belum selesai.
  Jangan mulai implementasi atas bagian yang masih menunggu persetujuan.
- Perubahan besar sebaiknya mencakup validasi integrasi/E2E dan rencana rollout;
  perubahan kecil cukup dengan test terfokus yang membuktikan kriterianya.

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
- [ ] Fakta penting memiliki sumber; asumsi dan keputusan dipisahkan.
- [ ] Scope/non-goals serta dampak akses, data, API, dan kompatibilitas jelas.
- [ ] Risiko dan quality attributes relevan dipertimbangkan secara proporsional.
- [ ] Semua requirement dapat dipahami tanpa riwayat chat mentah.
- [ ] Acceptance criteria dapat diuji dan mencakup kondisi gagal/edge yang penting.
- [ ] Requirement, acceptance criteria, backlog, dan validasi saling tertelusur.
- [ ] Dependency backlog benar dan tidak ada keputusan material yang disamarkan
  sebagai asumsi.
- [ ] Status, pemilik approval, open questions, dan tanggal pembaruan akurat.
- [ ] Tidak ada kontradiksi antarbagian atau klaim yang belum didukung bukti.

## Skeleton untuk spec baru

Gunakan sebagai titik awal, lalu hapus/gabung bagian yang tidak relevan dengan
alasan yang jelas. Jangan mengisi placeholder dengan asumsi yang belum disetujui.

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

- Ikuti lokasi yang ditentukan manusia atau konvensi spec yang sudah ada. Jika
  tidak ditentukan, gunakan `docs/specs/<slug>/spec.md`.
- Berikan `@orchestrator` path spec, status, ringkasan scope, requirement IDs,
  keputusan/open questions, dependency utama, dan hasil checklist.
- Jangan menulis kode atau memulai implementasi. Jangan pernah mengubah status
  menjadi `Approved` atas nama manusia.
