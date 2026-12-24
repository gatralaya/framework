---
title: Roadmap Gatra Framework
description: Arah pengembangan Gatra Framework berdasarkan perbandingan dengan alat lain dan rencana gatra-project.
section: Panduan
order: 20
---

## Ruang lingkup

Halaman ini merangkum arah pengembangan Gatra Framework. Dasar perbandingan ada di
halaman [Perbandingan](comparison); rencana kerja detail ada pada spesifikasi
`gatra-project` di repositori. Setiap fase disusun berdasarkan nilai bagi
pengguna dan kesesuaian dengan model self-hosted dan modular monolith.

Roadmap ini adalah rencana, bukan janji. Prioritas dapat berubah sesuai
kebutuhan pengguna.

## Yang sudah ada saat ini

- **Auth:** login tanpa kata sandi via OTP email, sesi cookie, operator platform.
- **Workspaces:** workspace personal/bersama, anggota, peran, undangan, transfer
  kepemilikan.
- **Tasks:** papan Kanban, daftar, arsip, backlog, grup status kustom (maks 12),
  assignment, komentar/reply, lampiran, retensi arsip, pekerjaan latar
  belakang.
- **Sprints:** manajemen sprint, Gantt/timeline, burndown/burnup, velocity,
  completion.
- **Insights:** metrik sprint, aging WIP, beban kerja pengiriman.
- **Messages:** pesan antar pengguna dengan tanda terbaca.
- **Mailer:** SMTP, log, dan noop.
- **Jobs + Scheduler:** antrean job dan penjadwalan interval.
- **Docs:** dokumentasi bilingual.
- **WhatsApp:** POC OTP dan bot sederhana.

## Fase 1 — Perkuat inti Tasks (pendek, 1–2 rilis)

- Tambah issue key (mis. `GAT-123`) dan counter atomik per workspace.
- Tambah issue type (`task`, `story`, `bug`, `epic`) dan priority.
- Tambah labels dan relasi task-label.
- Tambah filter terstruktur (type, priority, label, sprint, tanggal jatuh
  tempo) dan pencarian teks.
- Tambah tampilan Kalender pada modul Tasks.
- Tambah metadata issue, labels, dan filter di UI.

## Fase 2 — Aktivitas, notifikasi, dan workflow (menengah, 2–4 rilis)

- Activity log append-only untuk mutasi task dan komentar.
- UI riwayat activity (UI komentar sudah ada).
- Notifikasi via outbox/job (assignment, mention, komentar/reply, status)
  dengan preferensi pengguna.
- Aturan transisi workflow (status dengan transisi/validator per role dan
  issue type).
- Watchers (ikut/berhenti mengikuti issue, penerima notifikasi).

## Fase 3 — Hierarki, laporan, dan kapabilitas lanjutan (panjang, 4+ rilis)

- Hierarki dan relasi antar-issue (Epic/Story, blocks, is blocked by, relates
  to).
- Roadmap dan timeline per workspace (epic dan target tanggal).
- Operasi bulk dan impor/ekspor (ter-scope workspace, laporan record gagal).
- Template issue per workspace.
- Integrasi Git dan CI (rujukan commit/branch/PR ke issue).
- Evaluasi query language khusus (di atas filter tersimpan).

## Fase 4 — Developer experience dan enterprise (panjang, 4+ rilis)

- CLI untuk scaffolding modul dan migrasi.
- Dokumentasi API yang lebih lengkap dan SDK.
- SSO (SAML/OIDC) dan SCIM untuk provisioning pengguna.
- Audit log dan kontrol izin lanjutan.
- Portofolio dan tujuan (goals) lintas workspace.
- Dashboard lisensi dan billing untuk pelanggan komersial.
- Automation rules (trigger/action terbatas, idempotent, audit trail).

## Yang tidak perlu dikejar

- Chat/rapat video real-time dan AI bawaan: biaya tinggi dan di luar fokus.
  Lebih baik disediakan sebagai integrasi opsional.
- Penagihan per pengguna: pertahankan model flat/AGPLv3 sebagai pembeda.

## Peluang positioning

Manfaatkan EOL Jira Data Center (28 Maret 2029) dan penutupan penjualan baru
(30 Maret 2026): tawarkan jalur migrasi self-host yang mudah dan biaya yang
prediktif.

## Terkait

- [Perbandingan](comparison) — indeks semua perbandingan.
- [Lisensi dan penggunaan komersial](licensing-commercial-use) — model lisensi
  dan harga.
- [Modul Tasks](tasks-module) — fitur tugas saat ini.
- [Modul Workspaces](workspaces-module) — batas data dan kolaborasi.
- [Modul](modules) — struktur, registrasi, dan konvensi modul.
