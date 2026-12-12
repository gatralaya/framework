# Tasks Search

**Status:** Approved
**Approved:** 2026-12-12

## Overview and principles

Tambahkan pencarian teks pada halaman SPA Tasks untuk tampilan **Board**, **List**, dan **Archive**. Pencarian hanya menyaring data yang sudah dimuat pada tampilan aktif; tidak mengganti endpoint atau proses penyimpanan.

Prinsip:

- Pencarian bersifat klien-side dan langsung diperbarui saat pengguna mengetik.
- Matching hanya mempertimbangkan judul dan detail task, dengan perbandingan case-insensitive.
- Dataset pencarian dibatasi konteks tampilan: Board/List membaca task aktif pada workspace aktif, sedangkan Archive membaca task terarsip pada workspace aktif.
- Struktur tampilan tetap dapat dikenali ketika tidak ada hasil.
- Query pencarian dapat dibagikan dan dapat dipulihkan melalui refresh serta Back/Forward.
- Ucapan UI, nama kontrol, dan manual wajib tersedia melalui i18n Indonesia/Inggris.

## Scope and non-goals

**Dalam scope:**

- Kontrol pencarian yang sama pada toolbar Tasks untuk Board, List, dan Archive.
- Filtering client-side tanpa request pencarian baru.
- Sinkronisasi query pencarian dengan parameter URL.
- Perilaku empty results dan aksi membersihkan pencarian.
- Pembaruan manual Bahasa Indonesia dan Inggris.
- Unit/component tests serta quality gate yang relevan.

**Di luar scope:**

- Pencarian komentar, assignee, tanggal, status, nama grup, atau data pengguna lain.
- Operator pencarian lanjutan, stemming, fuzzy search, highlight, atau pencarian penuh lintas server.
- Pagination/filter server baru, perubahan persistence, indeks pencarian, atau endpoint API baru.
- Mengubah urutan, operasi edit/create/delete, retensi arsip, assignment, atau workspace.
- Penggantian `view`/`workspace` sebagai mekanisme routing.

## Approved decisions

1. Pencarian mencocokkan substring pada **title** dan **details** task.
2. Pencarian tidak membedakan huruf besar/kecil dan tidak bergantung pada locale (case-insensitive).
3. Filtering dilakukan segera pada setiap perubahan input, tanpa tombol submit atau debounce.
4. Board dan List hanya menyaring task aktif; Archive hanya menyaring task terarsip.
5. Saat pencarian menghasilkan nol match:
   - Board tetap menampilkan seluruh kolom/status beserta header dan jumlah hasil yang sesuai.
   - List tetap menampilkan seluruh header/group status dan semua grup tetap terlihat; saat pencarian tidak kosong, grup yang memiliki hasil dibuka otomatis agar hasil dapat dilihat.
   - Sebelum pencarian aktif, catat state collapse/expanded setiap grup List. Saat pencarian diubah menjadi kosong atau dibersihkan, kembalikan state tersebut persis ke kondisi sebelum pencarian.
   - Sementara pencarian aktif, grup tanpa match tidak perlu dibuka hanya untuk menampilkan empty state, dan interaksi collapse/expanded pengguna tidak mengubah state yang dicatat untuk pemulihan setelah pencarian dibersihkan.
   - Jika pencarian menghasilkan nol match di seluruh List, semua header tetap terlihat; no-match state terlokalisasi ditampilkan tanpa menghapus struktur group.
   - Archive tetap menampilkan toolbar/retensi yang sudah ada dan menampilkan empty state pencarian yang terpisah dari state “tidak ada task terarsip”.
6. Input pencarian selalu menampilkan perilaku clear yang jelas: tombol clear muncul saat query tidak kosong dan mengembalikan semua task yang sesuai dengan konteks tampilan.
7. Query disinkronkan ke URL melalui parameter `q` dengan perilaku kanonis: trim whitespace di awal dan akhir. Bila hasil trim kosong, hapus parameter `q` dan tampilkan data tanpa filter. Bila hasil trim tidak kosong, simpan nilai trim sebagai `q` pada URL.
8. Perubahan teks pencarian disinkronkan dengan `replaceState`, bukan `pushState`, sehingga satu rangkaian typing tidak membuat satu entri Back/Forward per keystroke.
9. Perpindahan view/workspace dan entry navigasi lain yang sudah semestinya membuat history tetap menggunakan pola navigasi yang ada; entry tersebut memuat state `q` kanonis yang berlaku pada entry itu. Back/Forward dapat memulihkan pasangan query/view/workspace dari entry navigasi tersebut.
10. Workspace dan view tetap menjadi pembatas hasil; pencarian tidak berpindah workspace atau view dan tidak menghapus task.

## Technical constraints

- Pertahankan parameter URL `view` dan `workspace` beserta canonical route Tasks yang sudah ada.
- Gunakan `TasksApp`/`TasksPage` sebagai titik orkestrasi SPA dan pola `pushState`, `replaceState`, serta `popstate` yang sudah berjalan.
- Sinkronkan state pencarian awal dari URL dan sinkronkan perubahan pencarian ke URL tanpa full-page reload. Canonical state query adalah trim: nilai whitespace-only atau kosong pada URL dianggap tidak ada pencarian dan `q` tidak boleh dipertahankan sebagai parameter kosong; nilai non-empty disimpan sebagai query trim.
- Gunakan `replaceState` untuk perubahan teks input `q`, sehingga typing tidak menambah entri history untuk setiap keystroke.
- Gunakan entry history yang ada/pola `pushState` untuk navigasi view/workspace; sertakan `q` saat entry tersebut dibentuk agar Back/Forward dapat memulihkan query pada state navigasi tersebut.
- Back/Forward harus memulihkan query, view, dan workspace secara konsisten dari entry history. Perubahan query melalui `replaceState` tidak boleh membentuk loop normalisasi atau menghilangkan parameter yang ada.
- `q` adalah parameter pencarian yang ditambahkan ke URL kanonis; pemilihan nama key ini adalah detail implementasi, bukan perubahan model route.
- Terapkan filtering pada data react yang sudah tersedia. Jangan menambah request API atau endpoint pencarian; jangan mengubah persistence/API.
- Untuk judul/detail yang bernilai `null` atau tidak valid di payload frontend, treat sebagai string kosong dan jangan membuat pencarian gagal.
- Reuse pola komponen dan i18n Tasks; jangan hardcode wording yang terlihat pengguna.
- Wording minimum yang wajib dilokalkan meliputi label pencarian, placeholder pencarian, tombol/aksi clear, pesan “no matching tasks”, dan status ringkas jumlah hasil bila ditambahkan.
- Gunakan manual bilingual Tasks untuk menjelaskan cara mencari dan mengosongkan pencarian pada Board, List, dan Archive.

## Task backlog with dependencies

Urutan eksekusi:

1. **Task 1 — State pencarian dan sinkronisasi URL**
   - Tambahkan state query pada Tasks SPA, baca `q` saat direct load/refresh, trim nilainya, dan sinkronkan query kanonis ke URL tanpa merusak `view`/`workspace`/hash.
   - Gunakan `replaceState` untuk setiap perubahan teks query agar typing tidak menambah entri Back/Forward per keystroke. Hapus `q` bila trim kosong; bila non-empty, simpan nilai trim dengan `replaceState`.
   - Pastikan perpindahan view/workspace membentuk history entry yang memuat `q` kanonis yang aktif pada entry tersebut; Back/Forward, direct load, dan clear query memulihkan state yang konsisten.
   - Dependency: tidak ada.

2. **Task 2 — Filtering Board, List, dan Archive**
   - Bangun helper filtering title/details yang case-insensitive dan immediate.
   - Kirim subset hasil ke masing-masing komponen, pertahankan seluruh kolom/header List/Board, dan bedakan empty state karena pencarian dari empty state dataset.
   - Pada pencarian List yang tidak kosong, catat state collapse/expanded sebelum pencarian, buka otomatis hanya grup dengan match, dan pulihkan state yang dicatat saat query dibersihkan.
   - Archive hanya menyaring `archivedItems`.
   - Dependency: Task 1.

3. **Task 3 — i18n, manual, dan aksesibilitas kontrol**
   - Tambahkan key id/en untuk label, placeholder, clear, dan empty results.
   - Sinkronkan kedua manual Tasks; pastikan kontrol memiliki nama aksesibel, focus yang aman, dan tombol clear dapat digunakan dengan keyboard.
   - Dependency: Task 1 dan Task 2.

4. **Task 4 — Tests dan quality gate**
   - Tambahkan tests terfokus untuk matching title/details, case-insensitive, view scope, no-match layout, clear, URL, refresh, dan Back/Forward.
   - Jalankan test komponen/SPA paling kecil lalu `bun run tsc --noEmit`, `make lint`, dan `make test` sesuai gate repo.
   - Dependency: Task 1–3.

## Acceptance criteria

- Pengguna dapat mengetik di kontrol pencarian pada Board, List, atau Archive dan hasil diperbarui segera.
- Pencarian case-insensitive mencocokkan task jika query substring ada pada title atau details.
- Query di-trim. Bila trim kosong atau whitespace-only, parameter `q` dihapus dan semua task konteks ditampilkan tanpa filter.
- Bila trim tidak kosong, nilai trim disimpan sebagai parameter `q` pada URL.
- Perubahan teks query memperbarui URL dengan `replaceState`; mengetik berurutan tidak menambah entri Back/Forward.
- Direct load dan refresh memulihkan query pencarian kanonis serta view/workspace. URL dengan `q` whitespace-only atau kosong dinormalisasi dengan menghapus `q`.
- Navigasi view/workspace yang membentuk entry history memuat query aktif pada entry tersebut; Back/Forward memulihkan query beserta view/workspace dari entry navigasi dan tidak melakukan full-page reload.
- Board/List/Archive mempertahankan parameter `view`/`workspace` yang sudah ada saat query berubah.
- Board hanya menyaring task aktif dan tetap menampilkan semua kolom beserta header status; kolom tanpa hasil tetap terlihat.
- List hanya menyaring task aktif dan tetap menampilkan semua header/status; pencarian aktif tidak menyembunyikan seluruh grup meskipun semua task tidak cocok.
- Saat pencarian List tidak kosong, grup dengan match dibuka otomatis; query yang dibersihkan mengembalikan collapse/expanded state yang tercatat sebelum pencarian aktif.
- Interaksi collapse/expanded selama pencarian aktif tidak mengubah state yang akan dipulihkan setelah pencarian dibersihkan.
- Archive hanya menyaring task terarsip dan tidak menampilkan task aktif.
- Jika dataset benar-benar kosong di Board/List/Archive, empty state yang sudah ada tetap benar dan tidak salah sebagai hasil pencarian kosong.
- Jika dataset berisi task tetapi tidak ada match:
  - pesan no-match terlokalisasi ditampilkan pada area Board/List/Archive yang tepat;
  - struktur kolom/header tetap terlihat;
  - tidak ada task palsu atau task di luar workspace/view yang muncul.
- Jika query trim kosong atau whitespace-only, semua task pada konteks tampil normal dan parameter `q` selalu dihapus dari URL.
- Tombol clear menghapus query, mengembalikan semua task konteks, dan memperbarui URL; aksi dapat dijalankan dengan keyboard.
- Tidak ada perubahan pada persistence/API, model task, status, arsip, assignment, atau workspace.
- Wording pencarian dan empty state muncul melalui locale id/en; manual kedua bahasa dijelaskan sama dan tidak menyatakan perilaku yang belum ada.
- Tidak ada regression pada tab, workspace, loading/error states, atau existing CRUD actions.

## Validation and quality gate

**Validation minimal:**

- Test helper/filter: match title, match details, case-insensitive, whitespace, dan no-match.
- Test komponen Board/List: hasil tersaring, seluruh kolom/header tetap tampil, dan collapsed state tidak menghilangkan header saat pencarian aktif.
- Test khusus List: grup dengan match dibuka otomatis saat pencarian aktif; state pre-search setiap grup dipulihkan saat query dibersihkan; interaksi collapsed/expanded selama pencarian tidak mengganti snapshot pre-search.
- Test Archive: hanya hasil terarsip yang tampil serta pembedaan antara archive-empty dan search-no-match.
- Test routing SPA: initial `q`, trim untuk input awal/perubahan, `q` whitespace-only atau kosong yang dinormalisasi dengan penghapusan parameter, perubahan input dengan `replaceState`, clear, view/workspace preservation, refresh, dan popstate/Back/Forward.
- Test history: rangkaian typing tidak menambah entri history; perubahan view/workspace membentuk entry yang menyimpan `q`, dan Back/Forward memulihkan `q` serta parameter view/workspace dari entry tersebut.
- Test i18n/manual bila pola test repo tersedia.

**Quality gate sebelum spek dapat dieksekusi:**

- Spek harus disetujui manusia dan status diubah dari **Draft** menjadi status yang disepakati.
- Perubahan `.ts/.tsx` menjalankan `bun run tsc --noEmit`.
- Jalankan test Tasks/component terkecil yang mencakup behavior pencarian.
- Jalankan `make lint`.
- Jalankan `make test`.

Tidak ada approval manusia yang diberikan oleh dokumen draft ini. Draft tidak boleh dieksekusi sampai disetujui.
