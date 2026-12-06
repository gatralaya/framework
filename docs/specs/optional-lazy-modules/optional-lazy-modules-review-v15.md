# Review Implementasi: Modul Opsional & Lazy (Revisi 15)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v14.md`](./optional-lazy-modules-review-v14.md)
- **Cakupan:** perubahan terbaru pada `internal/framework/registry.go`, `internal/framework/registry_test.go`, dan `Start` modul `jobs`, `scheduler`, serta `mailer`.

## Ringkasan

Item duplikasi log yang ditunda sejak v12 sudah diselesaikan. Modul tidak lagi
menulis baris `reason=...` sendiri; alasan diteruskan ke registry melalui
`SetModuleStateWithReason`, sehingga satu transisi `disabled` menghasilkan tepat
satu baris log. Tes registry mengunci perilaku tersebut secara eksplisit. Tidak
ada temuan baru dan tidak ada blocker rilis.

## Status tindak lanjut

| Item | Status | Bukti |
|---|---|---|
| Duplikasi log `disabled` (v12/v13 #2, dicatat di v14) | Selesai | `SetModuleStateWithReason` meneruskan alasan ke `setModuleState`, yang hanya menulis satu baris `module=<nama> state=<state> reason=<alasan>` (`internal/framework/registry.go:182-207`). Modul jobs (`internal/modules/jobs/module.go:81,88`), scheduler (`internal/modules/scheduler/module.go:68,72,76,83`), dan mailer (`internal/modules/mailer/module.go:93`) memakai API ini. Tidak ada lagi `log.Printf` dengan `reason=` di kode produksi selain registry. |
| Kebersihan tes scheduler (v13 #1) | Tetap selesai | Helper `setSchedules` menyimpan dan memulihkan map global `schedules` via `t.Cleanup` (`internal/modules/scheduler/scheduler_test.go:362-374`); seluruh tes yang mengganti map memakai helper tersebut. |

## Catatan

- Tes baru `TestSetModuleStateWithReasonLogsSingleTransition` membandingkan output
  log secara utuh dengan satu baris yang diharapkan, sehingga regresi menjadi dua
  baris akan langsung gagal (`internal/framework/registry_test.go:204-236`).
- `SetModuleState` tanpa alasan tetap tersedia untuk transisi biasa seperti
  `started` dan `stopped`, dengan format log lama.
- Dokumentasi operasional tetap akurat: transisi dicatat sebagai
  `module=<nama> state=<state>`, dan state `disabled` menyertakan `reason=`
  dengan keenam token yang sama seperti implementasi
  (`internal/modules/docs/content/job-scheduler-mailer.md:238-241`,
  `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:253`).

## Verifikasi

- `make lint` → exit 0; 0 error, 9 warning `any` lama.
- `make test` → exit 0; seluruh paket Go lulus dengan `-race`, Vitest 11 file / 41 tes lulus.
- `go test -race ./internal/framework ./internal/modules/jobs ./internal/modules/scheduler ./internal/modules/mailer -count=1` → PASS.
- `go test -race ./internal/modules/scheduler -shuffle=on -count=10` → PASS.
- `go test -race ./internal/modules/jobs ./internal/modules/mailer -shuffle=on -count=3` → PASS.
- `git diff --check` → PASS.

## Prioritas

Tidak ada blocker rilis dan tidak ada item tindak lanjut yang tersisa. Temuan
fungsional, dokumentasi, kebersihan tes, dan duplikasi log `disabled` sudah
seluruhnya selesai.
