---
name: feature-workflow
description: Mengorkestrasi perubahan mayor Gatra dari spec.md yang disetujui melalui empat agen dan review berulang sampai APPROVED atau eskalasi BLOCKED.
---

# Orkestrasi Workflow Fitur Mayor Gatra

Skill ini mengatur handoff antara `@planner`, `@orchestrator`, `@builder`, dan
`@reviewer` menggunakan pola Hub-and-Spoke. Skill ini tidak menggantikan
prosedur implementasi pada [feature skill](/home/dev/project/gatraframework/.opencode/skills/feature/SKILL.md)
atau kriteria review pada [review skill](/home/dev/project/gatraframework/.opencode/skills/review/SKILL.md).

## Kapan workflow ini berlaku

Workflow spec ini hanya untuk perubahan **mayor**. Gunakan triase pada
[specification skill](/home/dev/project/gatraframework/.opencode/skills/specification/SKILL.md):

- Perubahan mayor memerlukan spec yang disetujui sebelum eksekusi.
- Perubahan minor pada fitur yang sudah ada—misalnya bug fix terisolasi atau
  tweak UI/copy/layout berisiko rendah tanpa perubahan kontrak atau keputusan
  material—tidak memerlukan spec maupun workflow empat agen. Implementasikan
  langsung dari permintaan pengguna dengan konvensi dan tes yang relevan.
- Jika dampak atau keputusan material belum jelas, klarifikasi terlebih dahulu;
  jangan mengklasifikasikan berdasarkan banyaknya file/baris saja.

## Prinsip wajib

1. **Single Source of Truth untuk perubahan mayor** — tidak ada eksekusi task
   workflow mayor tanpa dokumen `spec.md` yang sudah disetujui manusia.
2. **Strict Separation of Concerns** — planner hanya merencanakan, orchestrator
   hanya mengatur dan melaporkan, builder hanya mengimplementasikan, reviewer
   hanya mengaudit.
3. **Context Hygiene** — builder dan reviewer dipanggil dengan konteks task yang
   bersih dan terfokus, bukan riwayat percakapan mentah.
4. **Orchestrator adalah satu-satunya hub** — builder dan reviewer tidak
   berkomunikasi langsung.
5. **Continuity** — status workflow yang dibutuhkan untuk melanjutkan pekerjaan
   harus tersedia di artefak persisten, bukan hanya di riwayat percakapan.

## Checkpoint dan resume

Orchestrator membuat atau memperbarui `handoff.md` di direktori yang sama
dengan `spec.md`, sehingga checkpoint tetap berada di edisi produk yang sama:
`docs/specs/<slug>/handoff.md` untuk spec open-source atau
`docs/requirements/<slug>/handoff.md` untuk spec komersial. Jangan memindahkan
spec atau checkpoint ke direktori edisi lain saat workflow berjalan. Berkas ini adalah checkpoint operasional sementara, bukan
pengganti spec, source code, atau bukti validasi. Jangan memasukkan seluruh
transkrip, kredensial, token, atau data sensitif ke dalamnya; jangan commit
berkas ini kecuali manusia secara eksplisit meminta dokumentasi handoff menjadi
bagian dari deliverable.

Buat checkpoint sebelum pergantian runtime/provider atau saat konteks mendekati
batas, dan perbarui setelah setiap task selesai, setelah hasil review, serta
sebelum berhenti atau meminta keputusan manusia. Jangan menunggu sampai konteks
habis. **Wajib:** agen/provider apa pun (Copilot, Antigravity, Codex, dan
lainnya) harus memverifikasi dan memperbarui `handoff.md` sebelum menyatakan
task selesai kepada pengguna. Jika runtime berhenti mendadak, checkpoint
terakhir hanya petunjuk awal; keadaan repo aktual tetap harus diperiksa.

Setiap checkpoint mencatat secara ringkas:

- waktu pembaruan, branch/commit, dan status spec yang disetujui;
- tujuan, requirement/acceptance criteria yang relevan, serta keputusan dan
  batas yang sudah disetujui;
- status setiap task, temuan reviewer yang masih terbuka, dan blocker;
- file/artefak yang berubah serta status worktree (staged, unstaged, untracked);
- perintah validasi yang dijalankan dan hasilnya;
- satu langkah berikutnya yang spesifik.

Saat melanjutkan, agen harus membaca `handoff.md` dan `spec.md`, lalu memeriksa
branch/commit, status worktree, diff, serta artefak yang disebutkan sebelum
mengubah apa pun. Repo dan spec aktual mengungguli ringkasan handoff jika
keduanya berbeda. Jangan mengulang task yang sudah terbukti selesai, menganggap
tes masih berlaku tanpa bukti yang sesuai, atau melewati review. Jika konteks
penting hilang atau ada konflik yang memengaruhi scope/keputusan, berhenti dan
minta klarifikasi manusia. Handoff hanya portabel bila runtime berikutnya dapat
mengakses worktree yang sama; jika worktree berbeda, branch/patch dan artefak
untracked harus dipindahkan juga.

Alur eksekusi task dan review:

```mermaid
flowchart TD
    Human["Human"] -->|1| Planner["@planner: spec"]
    Planner -->|2: spec disetujui| Orchestrator["@orchestrator: backlog"]
    Orchestrator -->|3| Checkpoint
    subgraph TaskLoop["Loop per task"]
        direction TD
        Checkpoint["Buat/perbarui handoff.md"] -->|4| Continue{"Masih ada revisi atau task?"}
        Continue -->|5: ya| Builder["@builder"]
        Builder -->|6| Reviewer["@reviewer"]
        Reviewer -->|7: simpan hasil review| Checkpoint
    end
    Continue -->|8: tidak, semua task APPROVED| Done(["Selesai: laporan akhir"])
```

Alur resume saat melanjutkan di runtime lain:

```mermaid
flowchart TD
    Runtime["Runtime baru"] -->|9| Handoff["Baca handoff.md"]
    Handoff -->|10| Spec["Baca spec.md"]
    Spec -->|11| Verify["Verifikasi branch, worktree, dan artefak"]
    Verify -->|12| Orchestrator["Lanjutkan melalui orchestrator"]
```

## Tanggung jawab empat agen

- `@planner` berperan sebagai co-designer dan spec writer. Ia berinteraksi
  dengan manusia, menulis `spec.md`, dan tidak menulis kode.
- `@orchestrator` membaca `spec.md`, membuat checklist dan Task Backlog
  `Task 1 .. Task N`, memelihara `handoff.md`, menjalankan handoff, membaca
  laporan, dan melaporkan hasil akhir. Ia tidak menulis atau memperbaiki kode
  dan tidak melakukan review sendiri.
- `@builder` mengimplementasikan payload task dari orchestrator dan mengembalikan
  artefak serta ringkasan perubahan. Ia tidak mengubah spek/arsitektur di luar
  kontrak dan tidak berkomunikasi langsung dengan reviewer.
- `@reviewer` memeriksa hasil terhadap acceptance criteria secara read-only dan
  mengembalikan `APPROVED` atau `FINDINGS`. Ia tidak memperbaiki kode atau
  menambah syarat di luar `spec.md`.

## Prosedur

### Fase 1: Planning

Fase ini hanya dijalankan setelah permintaan diklasifikasikan sebagai mayor.
Jika permintaannya minor, hentikan workflow ini dan lanjutkan implementasi
langsung tanpa membuat spec.

1. Delegasikan perencanaan kepada `@planner` dan wajibkan penerapan
   [specification skill](/home/dev/project/gatraframework/.opencode/skills/specification/SKILL.md).
2. Human tetap pemilik keputusan. Planner meninjau konteks repo yang relevan,
   membedakan fakta/asumsi/keputusan, dan mengklarifikasi ambiguitas material
   sebelum spec siap untuk approval.
3. Planner menulis kontrak `spec.md` yang proporsional dan dapat diuji, dengan
   requirement serta acceptance criteria yang tertelusur ke task backlog dan
   validation.
4. Status `Ready for approval` belum merupakan persetujuan. Hanya persetujuan
   eksplisit manusia yang mengubah spec menjadi `Approved`; spec Draft atau
   belum disetujui tidak boleh dieksekusi.
5. Planner menyerahkan path, status, ringkasan scope, requirement IDs,
   keputusan/open questions, dependency, serta validation utama kepada
   `@orchestrator`.

### Fase 2: Entrypoint dan dekomposisi

1. Human memanggil `@orchestrator` untuk mengeksekusi `spec.md`.
2. Orchestrator membaca spec dan menyusun daftar task berurutan
   `Task 1 .. Task N`.
3. Untuk feature Gatra, terapkan [feature skill](/home/dev/project/gatraframework/.opencode/skills/feature/SKILL.md),
   [conventions](/home/dev/project/gatraframework/.opencode/skills/feature/CONVENTIONS.md),
   dan manual modul yang diwajibkan.
4. Buat `handoff.md` dengan status awal, branch/commit, backlog, dan langkah
   berikutnya.
5. Mulai eksekusi hanya dari Task 1.

### Fase 3: Build dan review per task

1. Panggil `@builder` dengan payload terfokus:

```text
Task ID: <Nomor & Nama Task>
Spec Reference: <kutipan spesifikasi dan batas teknis terkait>
Current State: <ringkasan artefak/file terkini>
Findings to Fix: <temuan reviewer pada iterasi sebelumnya, jika ada>
Expected Output: <target artefak yang harus dihasilkan>
```

2. Builder mengembalikan artefak, diff/file berubah, ringkasan perubahan,
   hasil pemeriksaan, dan blocker.
3. Teruskan hasil terbaru builder dan acceptance criteria task kepada
   `@reviewer`:

```text
Task ID: <Nomor & Nama Task>
Target Artifact: <hasil kerja terbaru builder>
Acceptance Criteria: <daftar syarat kelulusan dari spec.md>
Audit Instruction: Periksa kesesuaian artefak terhadap seluruh kriteria.
Kembalikan APPROVED atau FINDINGS beserta lokasi dan alasan pelanggaran.
```

### Fase 4: Iterasi dan penyelesaian

- Jika hasil `APPROVED`, tandai task aktif `DONE`.
- Jika `FINDINGS` dan iterasi kurang dari 3, teruskan temuan lengkap ke builder
  sebagai payload revisi dan kembali ke fase build.
- Jika `FINDINGS` pada iterasi ke-3, hentikan siklus untuk task itu dan eskalasikan
  kendala serta artefak terkini ke human. Jangan lanjut ke task berikutnya.
- Setelah task mendapat `APPROVED`, lanjutkan pointer ke task berikutnya.
- Setelah seluruh task `APPROVED`, orchestrator menutup eksekusi dan melaporkan
  keputusan final, tes, temuan tersisa, dan pengecualian.
- Jangan menganggap builder lulus hanya karena tes builder lulus.

## Aturan eskalasi

- Gunakan `BLOCKED`/eskalasi human bila spec belum diputuskan, ada dispute,
  tiga iterasi gagal, atau pemeriksaan wajib tidak tersedia.
- Pengecualian hanya diterima melalui keputusan eksplisit human. Catat sebagai
  risiko yang diterima, bukan sebagai perbaikan.
- Jangan menghapus atau melewati temuan lama sebelum statusnya diverifikasi
  terhadap diff terbaru.

## Status kompatibel Gatra

- Status protokol baru: `APPROVED` atau `FINDINGS`.
- Untuk kontrak lama yang masih memakai status Gatra:
  `PASS -> APPROVED`, `CHANGES_REQUESTED -> FINDINGS`,
  `BLOCKED -> eskalasi/stop`.
