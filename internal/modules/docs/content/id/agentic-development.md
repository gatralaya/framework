---
title: Pengembangan berbantuan agen
description: Cara instruksi repo, skill, konvensi, dan agen feature-builder membantu coding agent bekerja konsisten di Gatra.
section: Pengembangan berbasis agen
order: 1
---

**Agentic development** adalah cara bekerja ketika pengembang dibantu coding
agent yang dapat membaca codebase, merencanakan perubahan, mengedit kode, dan
menjalankan pemeriksaan. Agar hasilnya sesuai dengan karakter sebuah
repository, agent membutuhkan lebih dari sekadar prompt: ia perlu memahami
aturan proyek, langkah kerja, pola yang harus diikuti, dan kriteria selesai.

Gatra sudah menyediakan fondasi itu. Ada entrypoint instruksi untuk beberapa
agent runtime, feature skill sebagai prosedur utama, dokumen konvensi sebagai
rujukan teknis, dan definisi `feature-builder` untuk pekerjaan fitur yang
lebih besar.

> Panduan ini membantu coding agent yang bekerja pada source code Gatra. Agen,
> skill, dan instruksi tersebut bukan bagian dari binary aplikasi dan tidak
> menjalankan tugas secara otonom di production.

## Peta panduan agent

```mermaid
flowchart TB
    Request["Permintaan perubahan"] --> Entry["Entrypoint instruksi repo"]
    Entry --> Skill["Feature skill<br/>langkah kerja"]
    Skill --> Conventions["Conventions<br/>pola teknis"]
    Conventions --> Examples["Contoh modul<br/>tasks dan auth"]
    Examples --> Builder["feature-builder<br/>untuk pekerjaan yang sesuai"]
    Builder --> Checks["Tes dan quality gate"]
    Checks --> Review["Review dan keputusan manusia"]
```

Entrypoint membantu agent menemukan panduan yang benar. Skill menjelaskan
urutan pengerjaan, sedangkan conventions dan modul contoh memberi detail
implementasi. Bila cakupan tugas cukup besar, definisi `feature-builder`
memberi peran kerja yang lebih terarah. Perubahan tetap perlu diperiksa
pengembang sebelum diterima.

## Komponen yang sudah tersedia

| Komponen | Lokasi | Peran |
|---|---|---|
| Instruksi umum repository | `AGENTS.md` | Mengarahkan agent ke prosedur fitur yang menjadi sumber kebenaran |
| Instruksi GitHub Copilot | `.github/copilot-instructions.md` | Menghubungkan Copilot ke feature skill dan conventions yang sama |
| Feature skill | `.opencode/skills/feature/SKILL.md` | Menjelaskan langkah membangun fitur dari perencanaan hingga validasi |
| Feature conventions | `.opencode/skills/feature/CONVENTIONS.md` | Merangkum pola Go, React/TypeScript, i18n, SSR, SQLite, tes, dan quality gate |
| Agen feature-builder | `.opencode/agents/feature-builder.md` | Menetapkan peran dan deliverable untuk membangun fitur secara menyeluruh |
| Modul referensi | `internal/modules/tasks/` dan `internal/modules/auth/` | Menyediakan contoh implementasi CRUD, frontend, session, dan integrasi UI |

`AGENTS.md` dan instruksi Copilot sengaja tidak menyalin seluruh prosedur.
Keduanya menunjuk ke skill dan conventions agar panduan utama tidak berkembang
menjadi beberapa versi yang saling berbeda. Pendekatan ini membuat perubahan
pada proses fitur dapat dipusatkan di dokumen sumbernya.

## Apa yang dicakup oleh feature skill?

Skill `feature` mengarahkan agent untuk memahami kebutuhan sebelum mulai
mengubah kode, memilih modul yang paling dekat sebagai contoh, lalu membangun
fitur mengikuti struktur Gatra. Cakupannya meliputi:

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
Agent dapat melihat bagaimana Gatra mengelola sesi di modul `auth`, bagaimana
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

## Alur kerja yang disarankan

1. Sampaikan tujuan dan batas perubahan dengan jelas.
2. Biarkan agent membaca entrypoint instruksi repository yang sesuai dengan
   tool yang digunakan.
3. Untuk pekerjaan fitur, ikuti feature skill dan conventions; gunakan modul
   `tasks` atau `auth` sebagai referensi sesuai kebutuhan.
4. Minta agent menunjukkan perubahan dan hasil tes secara eksplisit.
5. Tinjau diff, keputusan desain, serta hasil quality gate sebelum menerima
   atau menggabungkan perubahan.

Setiap agent runtime mungkin memuat instruksi dengan cara yang berbeda.
`AGENTS.md` dan instruksi Copilot menyediakan titik masuk di repository,
sementara skill dan definisi agent berada di `.opencode/`. Ketersediaan file
panduan tidak menjamin semua tool akan memuatnya otomatis; konfigurasi runtime
tetap berperan.

## Manfaat dan batasannya

| Manfaat | Batasan yang tetap perlu dipahami |
|---|---|
| Mengurangi prompt berulang tentang struktur Gatra | Agent tetap dapat salah memahami kebutuhan atau melewatkan konteks |
| Menjaga implementasi fitur lebih dekat ke conventions | Konvensi adalah panduan; keberadaan dokumen tidak otomatis menegakkan aturan saat compile |
| Mengingatkan langkah tes dan quality gate | Perintah harus benar-benar dijalankan dan hasilnya diperiksa |
| Memudahkan agent menemukan modul rujukan | Contoh perlu diperbarui ketika pola repository berubah |
| Memungkinkan prosedur dipakai oleh beberapa coding agent melalui entrypoint | Dukungan dan cara memuat instruksi berbeda antar-tool |

Karena itu, setup agentic Gatra sebaiknya dipahami sebagai **workflow bantuan
pengembangan yang sudah dipersiapkan**, bukan autopilot yang menggantikan
pengembang. Agent dapat mempercepat eksplorasi dan implementasi, sedangkan
pengembang tetap bertanggung jawab atas ruang lingkup, penilaian hasil, dan
keputusan untuk menggabungkan perubahan.
