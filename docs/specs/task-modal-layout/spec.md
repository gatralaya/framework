# Task Create and Edit Modal Layout — Specification

**Status:** Approved
**Approved:** 2026-12-12
**Owner/approver:** Human approver
**Updated:** 2026-12-12
**Related implementation evidence:** `internal/modules/tasks/view/components/TaskCreateModal.tsx`, `internal/modules/tasks/view/components/TaskCard.tsx`, `internal/components/markdown-composer/index.tsx`, `internal/components/modal/index.tsx`, `internal/modules/tasks/view/App.tsx`

## 1. Problem and context

Pengguna membuat atau mengedit task di modal yang saat ini menggunakan lebar “wide” (`sm:max-w-2xl`) dan tinggi maksimum bergantung pada viewport serta konten. Pada layar dengan banyak field dan Task Guide di panel kanan, modal dapat terasa terlalu sempit dan tidak memanfaatkan ketinggian layar yang tersedia. Perubahan ini hanya menyesuaikan layout task create/edit; validasi, data, dan aksi penyimpanan tidak berubah.

## 2. Scope and non-goals

**Dalam scope:**
- Modal pembuatan task top-level yang dibuka dari Board/List melalui `TaskCreateModal`.
- Modal pengeditan task top-level yang dibuka dari task card melalui `TaskCard`.
- Ukuran desktop dan mobile dari dua modal tersebut.

**Di luar scope:**
- Modal edit subtask, modal task lainnya, modal global, atau komponen modal yang dipakai di luar Tasks.
- Field, validasi, data/API, assignment, arsip, status, subtask, komentar, lokasi guide, dan perilaku submit/cancel.
- Tidak ada perubahan pada panel utama atau panel kanan.

## 3. Requirements

### FR-01 [Must] Full-height create/edit modal
Pada desktop, modal pembuatan dan pengeditan task top-level harus memiliki tinggi `calc(100dvh - 3rem)` sehingga berada sejajar dengan margin layar atas/bawah sebesar 1.5rem. Pada viewport mobile, modal harus tetap menggunakan perilaku sheet bottom yang sudah ada dengan tinggi maksimum 90dvh dan harus mengisi 90dvh, bukan hanya tinggi konten.

### FR-02 [Must] Main-panel-aligned width
Pada desktop, modal pembuatan dan pengeditan task top-level harus memiliki lebar dan posisi horizontal yang sama dengan kolom panel tengah/`main` Tasks yang sedang aktif. Lebarnya harus dihitung dari layout responsif aktual, bukan dari lebar viewport penuh atau lebar panel kiri/kanan: panel navigasi kiri dan Task Guide kanan tidak boleh termasuk dalam ukuran maupun posisi modal.

Saat sidebar diperluas atau diciutkan, modal harus mengikuti perubahan lebar dan posisi panel tengah setelah state layout tersebut diterapkan. Pada viewport mobile atau breakpoint yang menyembunyikan sidebar serta panel guide, modal harus mengikuti panel tengah yang tersisa.

Lebar maksimum 80rem (`max-w-7xl`) hanya boleh dipakai sebagai batas atas bila batas tersebut tidak mengurangi kecocokan dengan panel tengah. Jika panel tengah aktual lebih kecil dari 80rem, modal harus tetap sama dengan panel tengah; tidak boleh dibatasi oleh 80rem menjadi lebih besar. Jika panel tengah aktual lebih besar dari 80rem, batas atas tidak boleh dipakai sebagai alasan untuk membuat modal lebih sempit dari panel tengah.

### FR-03 [Must] Preserve existing modal behavior
Perubahan FR-01/FR-02 hanya boleh mengubah ukuran viewport modal. Isi, title, close/cancel action, sticky footer, scrolling internal, form fields, status, assignment, dan penyimpanan pada create/edit task harus tetap bekerja seperti sebelumnya.

### NFR-01 [Must] Responsive compatibility
Perubahan tidak boleh memotong header, form, atau footer; konten modal yang melebihi viewport harus tetap dapat diakses melalui scrolling internal. Mobile tidak boleh mengalami overflow horizontal.

### NFR-02 [No change] Accessibility and i18n
Semantics dialog, nama aksesibel, Escape/backdrop behavior, dan wording lokalized tidak berubah.

## 4. Data and technical constraints

- Tidak ada API, event, schema, persistence, atau data contract yang berubah.
- Lebar dan posisi referensi adalah kolom panel tengah (`section`/`main`) pada `AppShell`, bukan `contentClassName="max-w-7xl"` di dalam `main`, viewport penuh, atau gabungan sidebar/panel guide.
- Layout panel tengah berubah pada breakpoint mobile dan saat sidebar diperluas/diciutkan.
- Lebar 80rem adalah optional upper cap; tidak boleh mengubah ukuran atau posisi aktual yang ditentukan oleh panel tengah.
- Implementasi harus membatasi layout baru pada modal create/edit task top-level sehingga modal lain, termasuk modal edit subtask, tidak berubah.

## 5. Decisions, assumptions, risks, and open questions

- **Keputusan:** Scope yang disetujui untuk spesifikasi ini mencakup create task top-level dan edit task top-level.
- **Keputusan revisi:** Lebar modal harus mencocokkan panel tengah utama secara responsif, tidak dihitung dari viewport penuh dan tidak termasuk sidebar kiri atau Task Guide kanan.
- **Ambiguitas batas:** “Edit task modal” ditafsirkan sebagai modal yang dibuka dari task card. Modal edit subtask adalah non-goal dan tidak ditetapkan sebagai scope pada permintaan ini, sehingga tidak boleh ikut berubah secara implisit.
- **Assumption:** Pada desktop, “full-height relative to screen” berarti tinggi 100dvh dikurangi margin 3rem yang sudah menjadi pola modal desktop repo; pada mobile, berarti sheet bottom setinggi 90dvh.
- **Assumption:** Pada desktop, “panel tengah utama” adalah kolom `<section>` yang berisi header dan `<main>` Tasks, sedangkan panel inner berbatas `max-w-7xl` adalah konten di dalam panel dan tidak menjadi acuan lebar modal.
- **Risk:** Shared `MarkdownComposerModal` dapat memperluas perubahan ke modal lain; mitigasinya adalah sizing khusus yang opt-in untuk dua modal top-level, bukan mengubah default shared modal.
- Tidak ada open question yang mengubah scope material.

## 6. Acceptance criteria

### AC-01 (covers FR-01)
Given pengguna membuka modal create task pada desktop, When modal ditampilkan, Then area dialog memiliki tinggi tepat `100dvh - 3rem` (1.5rem margin atas dan bawah) meskipun form lebih pendek dari viewport.

### AC-02 (covers FR-01)
Given pengguna membuka modal edit task top-level pada desktop, When modal ditampilkan, Then area dialog memiliki tinggi tepat `100dvh - 3rem`, dan header/footer tetap terlihat sementara konten berlebih dapat digulir secara internal.

### AC-03 (covers FR-01)
Given pengguna membuka create atau edit task top-level pada viewport mobile, When modal ditampilkan sebagai bottom sheet, Then sheet mengisi 90dvh, bukan hanya tinggi konten, dan tidak menyembunyikan footer/cancel/save.

### AC-04 (covers FR-02)
Given pengguna membuka create atau edit task top-level pada desktop dengan sidebar dan Task Guide terlihat, When modal ditampilkan, Then batas kiri-kanan dan lebar modal sama dengan kolom panel tengah Tasks; sidebar kiri dan Task Guide kanan tidak masuk ke bounding box modal.

### AC-05 (covers FR-02)
Given sidebar diperluas, When pengguna membuka modal, Then modal mengikuti lebar dan posisi panel tengah pada state sidebar yang diperluas. Given pengguna lalu menciutkan sidebar, When modal dibuka ulang atau layout diperbarui, Then modal mengikuti lebar dan posisi panel tengah yang melebar dan tidak menyisakan kolom guide; tidak ada ukuran tetap 42rem atau 80rem yang mengungguli panel aktual.

### AC-06 (covers FR-02)
Given viewport berada pada breakpoint mobile, When pengguna membuka create atau edit task top-level, Then modal mengikuti panel tengah yang tersisa pada viewport dan tidak mengambil lebar dari sidebar atau panel guide yang tersembunyi.

### AC-07 (covers FR-03, NFR-01)
Given modal create/edit sudah terbuka, When pengguna menambah/edit field, submit, cancel, atau menutup dialog, Then hasil dan error yang ada sebelumnya tetap berlaku; hanya ukuran/dialog layout yang berubah.

### AC-08 (covers NFR-01)
Given konten modal melebihi ruang viewport, When pengguna menggulir, Then header dan footer tidak tumpang tindih; konten dapat diakses melalui scrolling internal dan tidak ada overflow horizontal mobile.

### AC-09 (covers scope and non-goals)
Given modal edit subtask atau modal berbasis shared modal di luar dua modal top-level, When modal dibuka, Then ukurannya tetap sama seperti sebelum perubahan; width/height baru tidak diterapkan secara global.

## 7. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Terapkan layout tinggi dan lebar khusus untuk modal create dan edit task top-level, mengikuti panel tengah responsif secara opt-in sehingga modal lain tidak berubah. Pertahankan semua interaksi dan konten yang ada. | — | AC-01–AC-09 |

## 8. Validation, rollout, and operations

- Tambahkan/tinjau component tests pada TaskCreateModal dan TaskCard untuk memverifikasi bahwa dialog create/edit menerima ukuran layout yang ditetapkan.
- Tambahkan test negatif untuk memastikan modal lain/subtask tidak menerima ukuran task-top-level baru.
- Validasi manual pada desktop dengan sidebar expanded/collapsed, breakpoint mobile, dan panel guide terlihat untuk membandingkan `getBoundingClientRect()` modal terhadap panel tengah; verifikasi tinggi, internal scrolling, dan footer.
- Tidak ada migrasi, feature flag, rollout bertahap, atau perubahan observability/operasional.
