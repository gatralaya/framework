# OTP Delivery Queue — Specification

**Status:** Ready for approval
**Klasifikasi:** Mayor (lintas modul `auth`, `jobs`, `mailer`, `whatsapp`; kontrak payload job; retry/idempotensi; implikasi keamanan)
**Owner/approver:** Human approver (nama belum ditentukan; hanya manusia yang boleh menandai `Approved`)
**Updated:** 2026-12-21
**Related evidence:** `internal/modules/auth/service.go`, `internal/modules/auth/mailer.go`, `internal/modules/auth/handler.go`, `internal/modules/auth/module.go`, `internal/modules/auth/metrics.go`, `internal/modules/whatsapp/service.go`, `internal/modules/jobs/{module.go,queue.go,repository.go}`, `internal/modules/mailer/{module.go,smtp.go}`, `internal/framework/core/config.go`, `internal/framework/collectionstore/global.go`, `.env.prod` (nilai non-sensitif saja)

## 1. Problem and context

Saat ini pengiriman OTP login berada di jalur request HTTP:

- Email: `requestOTPEmail` membuat kode dengan `crypto/rand`, menyimpan hash via `repo.CreateOTP`, lalu memanggil `sendOTPEmail` (SMTP langsung dari paket `auth`) secara sinkron (`internal/modules/auth/service.go:125-167`, `internal/modules/auth/mailer.go:43-134`). Kegagalan SMTP pada production menghapus OTP dan mengembalikan `ErrOTPSendFailed` (HTTP 500).
- WhatsApp: `requestOTPPhone` memanggil `AllowRateLimit` dan `CreateOTP` secara sinkron, lalu `go func(){ SendOTP(...) }()` fire-and-forget (`internal/modules/auth/service.go:565-594`). Job tidak persisten sehingga pengiriman hilang saat restart dan tidak ada retry/status.

Dampaknya: latensi request login bergantung pada SMTP/WhatsApp, pengiriman bisa hilang saat restart, dan operator tidak melihat status/attempt pengiriman.

Fakta kritis yang sudah diverifikasi: `jobs.Repository.RunMigrations` menjalankan `DROP TABLE IF EXISTS "jobs"` setiap kali `jobs.module.Register` dipanggil saat startup (`internal/modules/jobs/repository.go:21-29`, `internal/modules/jobs/module.go:66-75`), sementara nama koleksi `jobs` memang nama tabel SQLite yang dipakai queue (`internal/framework/collectionstore/global.go:7`, `collection.go:326`). **Tanpa perubahan ini, job yang antre hilang setiap restart**, sehingga tujuan utama tidak tercapai.

Keputusan manusia yang sudah final (tidak dibuka kembali):

- **D1 — Scope kirim saja.** Generasi kode (`crypto/rand`), hashing, dan penyimpanan OTP tetap sinkron di jalur request. `dev_code` tetap dikembalikan dari response pada mode dev (`GATRA_DEV=1`). Cooldown/rate-limit tetap di request path.
- **D2 — Fallback sinkron.** Saat `JOBS_ENABLED=false` atau `enqueue` gagal, kirim OTP secara sinkron seperti perilaku saat ini agar login tidak mati.

## 2. Goals and success measures

- Jika jobs aktif, request `/api/auth/otp/request` tidak melakukan I/O SMTP/WhatsApp; pengiriman dilakukan worker yang persisten.
- Kode OTP tetap tersedia untuk verifikasi segera setelah request karena dibuat/disimpan sinkron, bukan oleh worker.
- Job yang tertunda bertahan setelah restart proses dan dilanjutkan/dipulihkan oleh worker; status, attempt, dan error terakhir dapat diamati.
- Saat jobs nonaktif atau enqueue gagal, perilaku fallback sama dengan kondisi saat ini per kanal.
- Keberhasilan dibuktikan oleh tes yang memblokir SMTP/WhatsApp saat request, tes restart queue, tes fallback, serta `go test -race ./...`.

## 3. Scope and non-goals

### In scope

- Enqueue job pengiriman OTP email dan WhatsApp dari jalur request.
- Handler/worker pengiriman tanpa generasi kode; payload dan dedupe key per permintaan OTP.
- Retry, batas attempt, status terminal, dan pemulihan job setelah restart.
- Migrasi jobs yang tidak menghancurkan data antrean.
- Aturan kerahasiaan payload (log, error, response, akses, retensi).
- Counter observability baru tanpa mengubah counter yang ada.

### Out of scope (non-goal)

- Memindahkan generasi/hash/penyimpanan kode ke worker.
- Mengubah rate limiting apa pun, termasuk celah source/IP WhatsApp yang sudah ada (jalur auth mengirim `source=""` sehingga limit source tidak aktif).
- Mengubah copy/UI login, kontrak endpoint `/api/auth/otp/request` dan `/api/auth/otp/verify`, atau alur verifikasi.
- Menambah endpoint publik untuk melihat status job (status dibaca dari metadata jobs/counter yang sudah ada).
- Deploy ke lingkungan mana pun; perubahan konfigurasi produksi tidak menjadi bagian spek ini.

## 4. Actors and workflows

**Aktor:** pengguna yang meminta login; `auth.Service` di jalur request; queue jobs dan worker; modul `whatsapp` (delivery + penyimpanan OTP); modul `mailer` (hanya sebagai perbandingan pola enqueue); operator yang melihat status/counter.

**Alur email (jobs aktif):**

1. Request masuk, cooldown/validasi masih di jalur request.
2. `newOTPCode()` → hash → `CreateOTP(email, hash, now, expiry, cooldown)` sinkron.
3. Enqueue job `auth.otp.send` (nama rekomendasi, lihat D3) berisi tujuan dan kode plaintext, `lang`, `expires_at`, dan ID permintaan.
4. Response langsung dikembalikan; `dev_code` tetap disertakan bila `GATRA_DEV=1`.
5. Worker merender template i18n `auth.otp.*` dan mengirim; status job berubah `pending → running → done/dead`.

**Alur WhatsApp (jobs aktif):** sama, tetapi langkah 2 memakai `whatsapp.NormalizePhone`, `AllowRateLimit(phone, "")`, `whatsapp.DefaultService.CreateOTP(phone)` (sinkron), lalu enqueue job pengiriman; `SendOTP` tidak lagi dipanggil dari goroutine di jalur request.

**Alur fallback:** bila `JOBS_ENABLED=false` atau `Enqueue` mengembalikan error, jalur request memanggil pengirim sinkron yang sudah ada. Untuk email, `auth.sendOTPEmail` dipakai (bukan `mailer.Send`, karena `mailer.smtpMailer.Send` menolak SMTP langsung saat `!JobsEnabled`, `internal/modules/mailer/smtp.go:22-25`). Untuk WhatsApp, `SendOTP` dipanggil sinkron dengan perilaku kegagalan yang sama seperti saat ini (dicatat di log, request tetap sukses).

**Alur restart:** job `pending` tetap di SQLite; job `running` basi dipulihkan ke `pending` oleh mekanisme `recoverRunning` (`internal/modules/jobs/queue.go:335+`) tanpa kehilangan payload.

## 5. Requirements

### FR-01 [Must] Batas sinkron tetap di request

`RequestOTP` harus melakukan validasi, cooldown/rate-limit, pembuatan kode, hashing, dan penyimpanan OTP secara sinkron sebelum merespons. Handler worker hanya boleh mengirim kode yang sudah dibuat; worker dilarang membuat kode baru atau menulis record OTP baru. (Turunan D1.)

### FR-02 [Must] Enqueue saat jobs aktif

Jika `JOBS_ENABLED=true` dan `Enqueue` berhasil, request harus kembali tanpa menunggu SMTP atau WhatsApp. Pada mode dev, response tetap menyertakan `dev_code` dari kode yang dibuat sinkron, terlepas dari hasil enqueue.

### FR-03 [Must] Fallback sinkron saat jobs tidak tersedia

Jika `JOBS_ENABLED=false` atau `Enqueue` gagal, sistem harus mengirim secara sinkron memakai pengirim yang sudah ada, dengan semantik kegagalan per kanal yang tidak berubah: email gagal → OTP dihapus dan `ErrOTPSendFailed` (HTTP 500); WhatsApp gagal → dicatat di log dan request tetap 200. (Turunan D2; lihat juga NFR-02.)

### FR-04 [Must] WhatsApp tidak lagi fire-and-forget

Jalur WhatsApp harus mengganti goroutine `go SendOTP(...)` dengan job persisten. `AllowRateLimit` dan `CreateOTP` tetap dipanggil sinkron di request, dan kontrak `ErrOTPTooFrequent` (429 + `Retry-After`) tidak berubah.

### FR-05 [Must] Payload dan template pengiriman

Payload job harus memuat paling sedikit: `request_id` (ULID unik per permintaan), `channel` (`email`/`whatsapp`), `to`, `code`, `expires_at`, dan `lang` untuk email. Email harus dirender dari `framework.T(lang, "auth.otp.email_subject")` dan `auth.otp.email_body`; teks WhatsApp tetap memakai copy yang ada. Payload harus tetap di bawah batas `maxPayloadBytes` (64 KiB, `internal/modules/jobs/module.go:13`).

### FR-06 [Must] Idempotensi per permintaan OTP

Setiap enqueue harus memakai `DedupeKey` unik per permintaan OTP berbasis `request_id`, bukan berbasis nomor/email saja, dan tidak boleh memakai awalan `schedule:` (awalan itu mencegah dedupe key dihapus saat job `dead`, `internal/modules/jobs/queue.go:324-331`). Retry worker harus memakai job yang sama; dua enqueue dengan kunci sama tidak boleh menghasilkan dua pengiriman.

### FR-07 [Must] Retry, status, dan batas waktu

Job harus memakai `JOBS_MAX_RETRIES` dan `JOBS_BACKOFF` yang sudah ada (default 3 attempt dan 5s, `internal/framework/core/config.go:81-82`). Status `pending/running/done/dead`, `attempts`, dan `last_error` harus tersimpan di metadata jobs. Jika retry habis, status menjadi `dead`; OTP tetap valid sampai TTL dan tidak dihapus oleh worker. Worker harus melewati pengiriman bila `expires_at` sudah lewat dan mencatat ini sebagai `skipped`, bukan mengirim kode kedaluwarsa.

### FR-08 [Must] Antrean persisten setelah restart

Migrasi jobs tidak boleh menghapus tabel `jobs` yang berisi antrean yang masih berjalan. Job `pending`/`running` harus tetap ada dengan ID dan payload yang sama setelah proses dimulai ulang, lalu diproses atau dipulihkan oleh worker.

### FR-09 [Must] Kerahasiaan payload OTP

Kode OTP plaintext boleh hanya berada di variabel request, payload job, pesan keluar, dan field `dev_code` pada mode dev. Kode dilarang muncul di log aplikasi, `last_error`, error/response HTTP, atau metric label. Akses baca payload job dibatasi pada handler worker dan pembersih retensi; tidak boleh ada endpoint yang mengekspos payload. Payload yang memuat kode harus dihapus/dianonimisasi selambat-lambatnya saat OTP kedaluwarsa (`OTP_TTL`, default 5 menit). Enkripsi payload menjadi keputusan approval terpisah (D5).

### FR-10 [Must] Verifikasi sebelum job selesai

Karena kode sudah tersimpan sinkron, pengguna harus dapat memverifikasi OTP sebelum worker menyelesaikan pengiriman; alur verifikasi tidak boleh menunggu status job `done`.

### FR-11 [Must] Observability tanpa regresi

Harus ada counter terpisah untuk: enqueue (`success`/`failure`/`disabled`/`deduped`), fallback sinkron (`success`/`failure`), dan worker (`success`/`retry`/`dead`/`skipped`), dengan dimensi kanal. Counter yang sudah ada (`gatra_auth_otp_requests_total`, `gatra_auth_otp_verifications_total`, dan histogram terkait di `internal/modules/auth/metrics.go`) tidak boleh diubah nama, label, atau maknanya.

### NFR-01 [Must] Latensi request lepas dari penyedia pengiriman

Dengan jobs aktif, request tidak boleh melakukan dial SMTP atau `SendMessage` WhatsApp; pengiriman terjadi di worker.

### NFR-02 [Must] Kontrak HTTP dan kontrol existing tidak berubah

Respons sukses `{ok:true}` plus `dev_code` saat dev, 400 untuk identifier invalid, 429 + `Retry-After` untuk cooldown, 429 untuk `ErrOTPLocked`, dan 500 untuk `ErrOTPSendFailed` pada email harus tetap seperti saat ini.

### NFR-03 [Should] Keselarasan panduan keamanan (bukan klaim kepatuhan)

Lihat bagian "Standar/panduan terverifikasi" di bawah. Spesifikasi ini mengambil prinsip pembatasan akses dan penghindaran secret di log/error; tidak menyatakan kepatuhan AAL/ASVS tanpa validasi terpisah.

### Standar/panduan terverifikasi (diperiksa 2026-12-21)

- NIST SP 800-63B, edisi revisi 4 (keluarga SP 800-63-4; halaman resmi bertanda 26 Agu 2025): https://pages.nist.gov/800-63-4/sp800-63b.html — Sec. 3.1.4.2 menyatakan secret verifier OTP SHALL dilindungi kuat dengan kontrol akses yang membatasi akses hanya pada komponen yang memerlukan. Relevan dengan FR-09. Model OTP Gatra (kode 6 digit dibuat server dan dikirim) bukan model seed TOTP, jadi tidak ada klaim kepatuhan.
- OWASP ASVS 5.0.0 (stable, published 2025-05-30): https://asvs.owasp.org/ — v5.0.0-16.2.5 (data sensitif seperti credential tidak boleh dicatat kecuali di-mask), v5.0.0-16.5.1 (error tidak boleh membocorkan secret), v5.0.0-16.5.2 (degradasi anggun saat resource eksternal gagal), sumber resmi: https://github.com/OWASP/ASVS/blob/v5.0.0/5.0/en/0x25-V16-Security-Logging-and-Error-Handling.md. Relevan dengan FR-09, FR-03, dan NFR-01. Tidak ada klaim kepatuhan tanpa asesmen ASVS.

## 6. Data, interfaces, and constraints

- **API:** kontrak endpoint tidak berubah; lihat NFR-02. Tidak ada endpoint status job baru.
- **Payload (rekomendasi skema, D3):** `{"request_id":"<ULID>","channel":"email|whatsapp","to":"...","code":"<6 digit>","expires_at":"<RFC3339>","lang":"id|en"}`.
- **Job metadata:** `name` = `auth.otp.send` (D3), `status` `pending|running|done|dead`, `attempts`, `max_attempts`, `dedupe_key` = `otp:<channel>:<request_id>`, `last_error` tanpa kode.
- **Konfigurasi yang dipakai ulang:** `JOBS_ENABLED`, `JOBS_MAX_WORKERS`, `JOBS_POLL_INTERVAL`, `JOBS_MAX_RETRIES`, `JOBS_BACKOFF`, `OTP_TTL`, `OTP_RESEND_COOLDOWN`, `GATRA_DEV`, `MAILER_*`. Baseline spek tidak menambah env var baru.
- **Batasan terverifikasi:** `mailer.smtpMailer.Send` menolak SMTP langsung bila `!JobsEnabled` (`internal/modules/mailer/smtp.go:22-25`); fallback email wajib memakai `auth.sendOTPEmail`. `jobs.Enqueue` membatasi payload 64 KiB dan `MaxAttempts` 1..11. Dedupe jobs berbasis pencarian metadata, bukan unique constraint DB, sehingga bersifat best-effort (lihat Risiko R2).
- **Konteks produksi lokal:** `.env.prod` sudah `JOBS_ENABLED=true`, `MAILER_ENABLED=true`, `MAILER_PROVIDER=smtp`, `MAILER_MAX_WORKERS=1`; tidak ada perubahan konfigurasi yang diwajibkan spek ini.

## 7. Decisions, assumptions, risks, and open questions

**Keputusan manusia (final):** D1 scope kirim-saja + `dev_code` + cooldown/rate-limit tetap di request; D2 fallback sinkron saat jobs nonaktif/enqueue gagal.

**Rekomendasi planner (baseline spek; harus dikonfirmasi approver saat approval):**

- **D3 — Handler:** daftarkan handler baru `auth.otp.send` di modul `auth`, bukan reuse `mail.send`. Trade-off: `mail.send` sudah ada dan memakai `jobs.Enqueue` (`internal/modules/mailer/module.go:65-82`), tetapi payload `mailer.Email` memaksa subjek/body i18n dirakit di request path dan tidak mencakup WhatsApp; handler baru menjaga template `auth.otp.*` di worker dan menyatukan dua kanal dengan satu payload. Rekomendasi: handler baru, dengan tetap menghormati konfigurasi mailer pada kanal email.
- **D4 — Dedupe key:** `otp:<channel>:<request_id>` dengan ULID baru per permintaan, tanpa awalan `schedule:`.
- **D5 — Enkripsi payload:** tidak diwajibkan pada versi ini karena kode berumur pendek (TTL), payload hanya dibaca worker/pembersih, dan akses file DB sudah menjadi batas kepercayaan. Jika approver menilai tabel jobs dapat dibaca pihak lebih luas, enkripsi payload harus menjadi FR baru dan spec direvisi.

**Risiko:**

- R1: migrasi jobs saat ini destruktif (FR-08); tanpa perbaikan, goal restart gagal dan tes AC-10 akan gagal.
- R2: dedupe jobs bukan unique constraint; enqueue konkuren dengan kunci sama dapat membuat dua baris. Mitigasi: kunci per request + cooldown; residual risk tetap ada.
- R3: retry dengan backoff eksponensial dapat melebihi `OTP_TTL`; FR-07 mewajibkan worker melewati pengiriman setelah `expires_at`.
- R4: kode plaintext di SQLite; FR-09 membatasi log/akses/retensi, tetapi backup file DB tetap memuat kode sampai terhapus (residual risk).

**Open questions untuk approver (memiliki rekomendasi default sehingga tidak memblokir backlog):** OQ-1 = setujui D3? OQ-2 = setujui D5 (tanpa enkripsi pada versi ini)? Nama metrik final mengikuti pola `gatra_auth_otp_delivery_*` dan dapat disesuaikan selama dimensi FR-11 terpenuhi.

## 8. Acceptance criteria

### AC-01 (covers FR-01, NFR-01): email tidak menghubungi SMTP di request

Dengan `JOBS_ENABLED=true` dan SMTP stub yang mencatat setiap dial dan bisa diblokir: ketika `POST /api/auth/otp/request` dengan identifier mengandung `@` mengembalikan 200, jumlah dial SMTP pada saat response adalah 0, dan satu job `auth.otp.send` berstatus `pending` ada untuk `to` tersebut. Hash OTP di `auth_otps` sudah ada sebelum job dibuat.

### AC-02 (covers FR-01, FR-02): dev_code tetap tersedia

Dengan `GATRA_DEV=1` dan jobs aktif: setelah request email maupun WhatsApp, response memuat `dev_code` berupa 6 digit, hash kode tersebut sudah tersimpan sinkron, dan handler worker tidak membuat record OTP baru (jumlah record OTP sebelum worker berjalan sama dengan setelahnya).

### AC-03 (covers FR-02, NFR-01): WhatsApp tidak dikirim di request

Dengan jobs aktif dan `whatsapp.DefaultService.SendOTP` di-stub: setelah request phone, stub `SendOTP` belum dipanggil pada saat response, `AllowRateLimit` dan `CreateOTP` sudah dipanggil, dan tepat satu job `channel=whatsapp` terenqueue.

### AC-04 (covers FR-03, NFR-02): fallback saat jobs disabled

Dengan `JOBS_ENABLED=false`: request email tidak membuat job, `sendOTPEmail` dipanggil sebelum response, dan respons serta penyimpanan/hapus OTP mengikuti perilaku lama (200 sukses; 500 + `ErrOTPSendFailed` + OTP terhapus bila SMTP gagal).

### AC-05 (covers FR-03): fallback saat enqueue gagal

Dengan jobs aktif tetapi `Enqueue` di-stub mengembalikan error: pengirim sinkron dipanggil dan counter fallback bertambah. Untuk email, kegagalan SMTP menghasilkan 500 dan OTP terhapus; untuk WhatsApp, kegagalan `SendOTP` hanya dicatat dan response tetap 200. Satu permintaan tidak menghasilkan job sama sekali ketika enqueue gagal.

### AC-06 (covers FR-04): kooldown WhatsApp tidak berubah

Dengan `AllowRateLimit` di-stub menolak: request phone mengembalikan 429, header `Retry-After` tidak kurang dari 0, tidak ada job dibuat, dan tidak ada `CreateOTP` yang dipanggil.

### AC-07 (covers FR-05): template i18n dipertahankan

Untuk `lang=en` dan `lang=id`, worker email menghasilkan subject dan body yang sama dengan `framework.T(lang, "auth.otp.email_subject")` dan `auth.otp.email_body` setelah placeholder `{code}` diganti kode dari payload. Teks WhatsApp mengandung kode dari payload dan copy lama.

### AC-08 (covers FR-06): dedupe dan retry tidak mengirim dua kali

Dua kali `Enqueue` dengan `DedupeKey` yang sama mengembalikan ID job yang sama; handler pengiriman dipanggil tepat satu kali. Saat handler gagal dan queue retry, ID job tidak berubah dan tidak ada job baru dibuat. Kunci tidak diawali `schedule:`.

### AC-09 (covers FR-07): retry habis dan expiry

Dengan `MaxAttempts=2` dan handler selalu error: job bertransisi `pending → running → pending → dead`, `last_error` terisi tanpa kode, OTP masih diverifikasi sukses sampai TTL, dan worker tidak menghapus OTP. Job dengan `expires_at` di masa lalu ditandai `skipped`, `SendOTP`/SMTP tidak dipanggil, dan counter `skipped` bertambah.

### AC-10 (covers FR-08): job bertahan setelah restart

Setelah satu job `pending` dibuat, proses/module dijalankan ulang dengan database yang sama: job dengan ID dan payload identik masih ada, tidak ada `DROP TABLE jobs` saat startup, dan worker memprosesnya sampai `done`. Job `running` basi dipulihkan ke `pending` sesuai `recoverRunning`.

### AC-11 (covers FR-09): tidak ada kode di log/error/response

Untuk skenario sukses, fallback gagal, retry, dan `dead`, tangkapan output log serta `last_error` dan response error tidak mengandung nilai 6 digit kode; pengecualian hanya field `dev_code` pada mode dev. Tes dapat mencari string kode yang sama persis dengan kode yang dibuat.

### AC-12 (covers FR-09): retensi payload

Dengan `OTP_TTL` diset singkat dalam tes: setelah OTP kedaluwarsa dan job berstatus terminal, payload job tidak lagi memuat kode plaintext dalam waktu tidak lebih dari `OTP_TTL` sejak pembuatan.

### AC-13 (covers FR-10): verifikasi sebelum job selesai

Dengan worker sengaja ditahan sebelum mengirim: kode yang dibuat/dikembalikan (atau dibaca dari store dalam tes non-dev) berhasil diverifikasi melalui `/api/auth/otp/verify` dan menghasilkan sesi, meskipun status job masih `pending`/`running`.

### AC-14 (covers FR-11, NFR-02): counter dan kontrak existing

Counter enqueue, fallback, dan worker bertambah sesuai outcome pada AC-01, AC-05, AC-08, dan AC-09 dengan label kanal. Nilai/label `gatra_auth_otp_requests_total` dan `gatra_auth_otp_verifications_total` serta histogram terkait tidak berubah dari implementasi saat ini. Status 400/429/500 pada AC-04, AC-06, dan AC-13 sesuai kontrak lama.

### AC-15 (covers seluruh FR/NFR): validasi lengkap

`go test -race ./...` lulus; tes terfokus `internal/modules/jobs`, `internal/modules/auth`, `internal/modules/whatsapp`, dan `internal/modules/mailer` lulus; tes fallback `JOBS_ENABLED=false` dan tes restart queue lulus; tidak ada file aplikasi di luar cakupan spek yang diubah sebagai syarat lulus.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Migrasi jobs non-destruktif + pemulihan `running` saat startup | — | AC-10 |
| T2 | Skema payload, registrasi handler `auth.otp.send`, render i18n email, skip `expires_at` | — (dapat paralel T1) | AC-07, AC-09 |
| T3 | Enqueue dari `RequestOTP` untuk email dan WhatsApp, `dev_code` tetap returned | T1, T2 | AC-01, AC-02, AC-03 |
| T4 | Fallback sinkron saat `!JobsEnabled`/enqueue error memakai `auth.sendOTPEmail` dan `SendOTP` | T3 | AC-04, AC-05 |
| T5 | Dedupe key per request, wiring retry/terminal status, `last_error` aman | T2, T3 | AC-08, AC-09 |
| T6 | Hardening kerahasiaan: tanpa kode di log/error, pembatasan akses payload, retensi ≤ `OTP_TTL` | T3, T5 | AC-11, AC-12 |
| T7 | Counter enqueue/fallback/worker + dimensi kanal; pastikan counter lama utuh | T3, T4, T5 | AC-14 |
| T8 | Regresi kontrak HTTP/cooldown, verifikasi sebelum job selesai, validasi penuh | T4, T5, T6, T7 | AC-06, AC-13, AC-15 |

## 10. Validation, rollout, and operations

**Validasi wajib:** `go test -race ./...`; `go test ./internal/modules/jobs ./internal/modules/auth ./internal/modules/whatsapp ./internal/modules/mailer`; tes integrasi restart queue; tes fallback dengan `JOBS_ENABLED=false`; pemindaian log untuk memastikan tidak ada kode plaintext. AC-01 sampai AC-15 harus dapat dijalankan ulang oleh reviewer tanpa konfigurasi rahasia.

**Rollout (bukan deploy):** T1 dan T2 aman dikirim lebih dulu karena belum mengubah jalur request. Setelah T3 aktif, `.env.prod` sudah `JOBS_ENABLED=true` sehingga tidak perlu perubahan config; lakukan canary/observasi staging lebih dulu. Rollback dengan `JOBS_ENABLED=false` mengembalikan jalur fallback sinkron; job yang masih antre tidak hilang karena T1, dan akan diproses saat jobs diaktifkan kembali.

**Monitoring:** pantau counter fallback (idealnya 0 saat sehat), `worker dead/skipped`, retry rate, laju 500 pada request OTP, dan latensi SMTP di worker. Jika fallback naik, periksa ketersediaan SQLite/queue sebelum mengubah config.

**Checklist prahandoff:** masalah/aktor/kondisi awal jelas; fakta bersumber dengan referensi repo; keputusan manusia, rekomendasi, dan open question dipisah; panduan keamanan diverifikasi dari sumber resmi tanpa klaim kepatuhan; setiap FR/NFR memiliki AC dan task/validasi; risiko, dependency, dan status approval tercakup.
