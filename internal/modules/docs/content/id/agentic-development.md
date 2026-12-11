---
title: Pengembangan berbantuan agen
description: Cara instruksi repo, feature workflow, builder, dan reviewer mengoordinasikan pengembangan berbantuan agent di Gatra Framework.
section: Panduan
order: 3
---

**Agentic development** adalah cara bekerja ketika pengembang dibantu coding
agent yang dapat membaca codebase, merencanakan perubahan, mengedit kode, dan
menjalankan pemeriksaan. Agar hasilnya sesuai dengan karakter sebuah
repository, agent membutuhkan lebih dari sekadar prompt: ia perlu memahami
aturan proyek, langkah kerja, pola yang harus diikuti, dan kriteria selesai.

Gatra Framework sudah menyediakan fondasi itu. Ada entrypoint instruksi untuk beberapa
agent runtime, feature workflow skill untuk mengoordinasikan pekerjaan, feature
skill dan conventions sebagai prosedur implementasi, `feature-builder` untuk
menulis kode, serta review skill dan reviewer untuk memeriksa hasilnya.

> Panduan ini membantu coding agent yang bekerja pada source code Gatra Framework. Agen,
> skill, dan instruksi tersebut bukan bagian dari binary aplikasi dan tidak
> menjalankan tugas secara otonom di production.

## Peta panduan agent

```mermaid
flowchart TB
    Request["Permintaan perubahan"] --> Entry["Entrypoint instruksi repo"]
    Entry --> Workflow["Feature workflow<br/>koordinasi"]
    Workflow --> Skill["Feature skill<br/>implementasi"]
    Skill --> Conventions["Conventions<br/>pola teknis"]
    Conventions --> Examples["Contoh modul<br/>tasks dan auth"]
    Examples --> Builder["feature-builder<br/>implementasi"]
    Builder --> Checks["Tes dan quality gate"]
    Checks --> Reviewer["Reviewer<br/>tinjau diff terhadap spesifikasi"]
    Reviewer -->|Temuan| Coordinator["Koordinator<br/>teruskan laporan"]
    Coordinator -->|Feedback| Builder
    Reviewer -->|Lolos| Decision["Keputusan manusia"]
```

Pengembang menetapkan kebutuhan dan spesifikasi. Entrypoint membantu agent
mencari feature workflow skill sebagai instruksi koordinator; skill itu
menerapkan feature skill untuk prosedur implementasi, sedangkan conventions dan
modul contoh memberi detail teknis. `feature-builder` mengerjakan implementasi
dan pemeriksaan yang diwajibkan. Reviewer terpisah
membandingkan diff terbaru dengan checklist spek/plan, memberi ID pada tiap
temuan, lalu mengirim laporan terstruktur ke koordinator. Koordinator
meneruskan laporan ke builder; builder memperbaiki temuan yang valid, menguji
ulang, dan mengembalikan pemetaan status tiap ID. Reviewer memeriksa ulang
perbaikan dan regresi baru sampai semua kriteria dan pemeriksaan wajib lolos
(`PASS`), atau berhenti dengan `BLOCKED` untuk keputusan manusia. Pengecualian
hanya diterima jika disetujui pengembang.

## Komponen yang sudah tersedia

| Komponen | Lokasi | Peran |
|---|---|---|
| Instruksi umum repository | `AGENTS.md` | Mengarahkan agent ke prosedur fitur dan review yang menjadi sumber kebenaran |
| Instruksi GitHub Copilot | `.github/copilot-instructions.md` | Menghubungkan Copilot ke feature skill, conventions, dan review skill |
| Feature workflow skill | `.opencode/skills/feature-workflow/SKILL.md` | Mengoordinasikan Planner, Builder, Reviewer, handoff, dan loop sampai `PASS` atau `BLOCKED` |
| Feature skill | `.opencode/skills/feature/SKILL.md` | Menjelaskan langkah membangun fitur dari perencanaan hingga validasi |
| Feature conventions | `.opencode/skills/feature/CONVENTIONS.md` | Merangkum pola Go, React/TypeScript, i18n, SSR, SQLite, tes, dan quality gate |
| Agen feature-builder | `.opencode/agents/feature-builder.md` | Menetapkan peran dan deliverable untuk membangun fitur secara menyeluruh |
| Review skill | `.opencode/skills/review/SKILL.md` | Menetapkan prosedur review diff terhadap kebutuhan, temuan berbukti, dan validasi terarah |
| Agen reviewer | `.opencode/agents/reviewer.md` | Menetapkan peran reviewer read-only yang melaporkan temuan tanpa mengubah kode |
| Modul referensi | `internal/modules/tasks/` dan `internal/modules/auth/` | Menyediakan contoh implementasi CRUD, frontend, session, dan integrasi UI |

`AGENTS.md` dan instruksi Copilot sengaja tidak menyalin seluruh prosedur.
Keduanya menunjuk ke workflow, feature, conventions, dan review skill agar
prosedur utama tidak berkembang menjadi beberapa versi yang saling berbeda.
Pendekatan ini memusatkan aturan implementasi, koordinasi, dan review pada
dokumen sumbernya.

## Apa yang dicakup oleh feature skill?

Skill `feature` mengarahkan agent untuk memahami kebutuhan sebelum mulai
mengubah kode, memilih modul yang paling dekat sebagai contoh, lalu membangun
fitur mengikuti struktur Gatra Framework. Cakupannya meliputi:

- **Colocation dan registrasi modul:** menempatkan kode fitur di
  `internal/modules/<name>/`, mendaftarkan modul, dan menghubungkannya ke
  aplikasi.
- **Backend Go:** mengikuti lapisan yang diperlukan seperti repository,
  service, handler, dan routes tanpa menambah struktur yang tidak dibutuhkan.
- **Frontend dan SSR:** menempatkan React/TypeScript di dalam modul serta
  menjaga template `.gohtml` selaras dengan UI setelah hydration.
- **Bahasa antarmuka:** menambahkan teks ke locale Indonesia dan Inggris.
- **Validasi:** menulis serta menjalankan tes yang relevan, memeriksa tipe
  TypeScript, dan menuntaskan `make lint` serta `make test`.

Skill juga membantu agent mengenali keputusan desain yang perlu dipastikan,
misalnya bentuk route, akses publik atau privat, dan skema data. Tujuannya
bukan memaksa semua modul memiliki lapisan yang sama, melainkan membuat
keputusan tersebut mengikuti kebutuhan dan kebiasaan repository.

## Konvensi dan contoh sebagai konteks kerja

Conventions mengubah prinsip umum menjadi rujukan yang bisa langsung dipakai.
Agent dapat melihat bagaimana Gatra Framework mengelola sesi di modul `auth`, bagaimana
fitur CRUD disusun di `tasks`, bagaimana teks UI diterjemahkan, dan bagaimana
tes serta pemeriksaan kualitas dijalankan.

| Panduan | Contoh keputusan yang dibantu |
|---|---|
| Go dan SQLite | Kapan repository diperlukan, di mana validasi bisnis berada, dan bagaimana query mengikuti pola modul |
| React dan TypeScript | Di mana entrypoint dan komponen ditempatkan serta bagaimana memakai komponen bersama |
| i18n | Key teks UI ditambahkan ke locale Indonesia dan Inggris |
| SSR dan hydration | Kerangka server menjaga urutan dan geometri yang sama dengan UI hydrated |
| Tes dan quality gate | Perubahan diperiksa dengan tes terfokus, type-check, `make lint`, dan `make test` |

Dengan adanya contoh yang nyata, agent tidak perlu menebak pola hanya dari
deskripsi abstrak. Pengembang juga mendapat titik awal yang lebih konsisten
ketika meninjau hasilnya.

## Kapan memakai feature-builder?

`feature-builder` adalah definisi agen khusus untuk membangun fitur atau modul
baru dengan cakupan lengkap. Ia mengarahkan pekerjaan agar merujuk feature
skill dan conventions, menggunakan modul terdekat sebagai template, serta
melaporkan file, route, key i18n, dan tes yang telah dijalankan.

Agen ini paling berguna ketika perubahan mencakup beberapa bagian—misalnya
backend, UI, route, bahasa, dan tes—sehingga semua bagian perlu direncanakan
dan diverifikasi sebagai satu fitur. Untuk perubahan kecil seperti memperbaiki
label atau satu kondisi UI, panduan tersebut tetap berguna sebagai referensi,
tetapi menjalankan alur delegasi penuh belum tentu diperlukan.

Setelah implementasi, skill review menyediakan prosedur untuk membandingkan
diff dengan spesifikasi, mencari bug yang dapat dibuktikan, menjalankan
pemeriksaan terarah, dan menyampaikan temuan kembali kepada pelaksana melalui
koordinator/orchestrator. `reviewer` adalah peran read-only yang terpisah dari
`feature-builder`; ia memberi ID stabil pada temuan dan memeriksa ulang diff
terbaru setelah builder mengirim tindak lanjut per ID. Siklus berlanjut sampai
`PASS` atau `BLOCKED`; tes builder saja tidak cukup untuk menyatakan review
lolos. Review umum ini tidak menggantikan security review khusus.

## Alur kerja yang disarankan

1. Sampaikan tujuan dan batas perubahan dengan jelas.
2. Biarkan agent membaca entrypoint instruksi repository yang sesuai dengan
   tool yang digunakan.
3. Untuk pekerjaan fitur, ikuti feature workflow untuk mengoordinasikan
   handoff; ikuti feature skill dan conventions untuk implementasi, serta
   gunakan modul `tasks` atau `auth` sebagai referensi sesuai kebutuhan.
4. Minta agent menunjukkan perubahan dan hasil tes secara eksplisit.
5. Untuk review terpisah, minta reviewer mengirim laporan ber-ID ke
   koordinator; teruskan seluruh laporan dan spek/plan yang sama ke builder.
6. Minta builder membalas setiap ID dengan perbaikan + tes atau bukti
   perselisihan. Minta reviewer memeriksa diff terbaru, menutup hanya temuan
   yang terverifikasi, dan mengulang siklus sampai `PASS` atau `BLOCKED`.
7. Terima hasil hanya setelah checklist spek/plan, temuan, serta quality gate
   ditinjau; pengecualian memerlukan persetujuan eksplisit pengembang.

Setiap agent runtime mungkin memuat instruksi dengan cara yang berbeda.
`AGENTS.md` dan instruksi Copilot menyediakan titik masuk di repository,
sementara skill dan definisi agent berada di `.opencode/`. Ketersediaan file
panduan tidak menjamin semua tool akan memuatnya otomatis; konfigurasi runtime
tetap berperan.

## Manfaat dan batasannya

| Manfaat | Batasan yang tetap perlu dipahami |
|---|---|
| Mengurangi prompt berulang tentang struktur Gatra Framework | Agent tetap dapat salah memahami kebutuhan atau melewatkan konteks |
| Menjaga implementasi fitur lebih dekat ke conventions | Konvensi adalah panduan; keberadaan dokumen tidak otomatis menegakkan aturan saat compile |
| Mengingatkan langkah tes dan quality gate serta menyediakan prosedur review yang terpisah | Perintah harus benar-benar dijalankan dan hasilnya diperiksa |
| Memudahkan agent menemukan modul rujukan | Contoh perlu diperbarui ketika pola repository berubah |
| Memungkinkan prosedur dipakai oleh beberapa coding agent melalui entrypoint | Dukungan dan cara memuat instruksi berbeda antar-tool |

Karena itu, setup agentic Gatra Framework sebaiknya dipahami sebagai **workflow bantuan
pengembangan yang sudah dipersiapkan**, bukan autopilot yang menggantikan
pengembang. Agent dapat mempercepat eksplorasi dan implementasi, sedangkan
pengembang tetap bertanggung jawab atas ruang lingkup, penilaian hasil, dan
keputusan untuk menggabungkan perubahan.
