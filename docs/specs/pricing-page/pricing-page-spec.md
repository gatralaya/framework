# Spec: Halaman Pricing Gatra Framework

Status: Draft (menunggu persetujuan human)

## 1. Ringkasan

Buat halaman pricing publik untuk Gatra Framework dengan layout khusus (bukan layout docs, bukan copy-paste landing) yang terinspirasi dari struktur halaman pricing ChatGPT (`https://chatgpt.com/pricing/`), tetapi isi/penawarannya disesuaikan dengan produk Gatra.

Sumber konten yang sudah ada di docs saat ini adalah dokumen lisensi:
- `internal/modules/docs/content/id/licensing-commercial-use.md`
- `internal/modules/docs/content/en/licensing-commercial-use.md`

Keputusan produk dari owner (untuk dirinci di spek ini):
- Ada opsi **Cloud**: **Free token** + **Pay as you go** (dan kemungkinan tier cloud lain jika ditetapkan).
- Ada opsi **Internal** (lisensi/self-hosted untuk penggunaan internal).
- Ada opsi komersial distribusi/SaaS lain yang sudah ada di docs (Resale/OEM, Commercial SaaS, Enterprise) — dikelompokkan sebagai paket self-hosted/commercial.

Catatan penting: detail harga/limit Cloud (jumlah free token, satuan PAYG, batas request/storage/user, SLA, wilayah, kebijakan data) **belum ada di docs**. Spek ini mendefinisikan struktur halaman dan slot kontennya; nilai final Cloud wajib dikonfirmasi owner sebelum implementasi konten final.

## 2. Tujuan

- Memberi calon pengguna/vendor halaman ringkas untuk memilih cara memakai Gatra: Cloud atau lisensi/self-hosted.
- Menyajikan paket Cloud (Free token + Pay as you go) dan paket lisensi/self-hosted dalam format pricing yang mudah dipindai (toggle kategori, kartu paket, tabel perbandingan, FAQ).
- Menjaga konsistensi dengan brand, bahasa (id/en), tema terang/gelap, dan pola halaman publik Gatra.

## 3. Non-goal

- Tidak membangun checkout/billing/payment flow nyata, metering token, atau dashboard usage.
- Tidak membuat login-gated pricing.
- Tidak mengubah makna hukum lisensi di `LICENSE`, `COMMERCIAL-LICENSE.md`, `CLA.md`.
- Tidak mengarang harga/limit Cloud; jika belum diputuskan, tampilkan sebagai "Hubungi kami"/"Segera hadir"/placeholder yang disetujui owner (lihat Open Questions).
- Tidak menambah klaim dukungan/SLA/fitur tambahan yang tidak ada sumbernya.

## 4. Sumber kebenaran konten

### 4.1 Paket lisensi/self-hosted (sudah ada di docs, wajib sinkron)

| Paket | Harga (sesuai docs) | Batas/catatan inti |
|---|---:|---|
| Community (AGPLv3) | Gratis / IDR 0 | Untuk yang menerima kewajiban AGPLv3; tidak ada cap organisasi/user dari usulan harga; boleh untuk layanan berbayar jika kewajiban AGPLv3 dipenuhi; source sesuai AGPLv3. |
| Commercial Internal (opsional) | IDR 18 juta/tahun (usulan) | 1 badan hukum, 1 produk, pegawai/anggota internal; tidak termasuk pelanggan luar/resale; source tertutup sesuai kontrak komersial; bukan biaya otomatis pemakaian Gatra; tidak termasuk support/SLA/implementasi/fitur tambahan. |
| Commercial Resale/OEM | Mulai IDR 36 juta/tahun (usulan) | 1 produk bermerek, maks 5 badan hukum pelanggan; distribusi white-label/sublicense harus tertulis di kontrak; tidak dihitung per end user. |
| Commercial SaaS | Mulai IDR 60 juta/tahun (usulan) | 1 produk hosted, maks 25 organisasi pelanggan/tenant; tidak termasuk on-premise install atau hak resale binary. |
| Enterprise | Mulai IDR 120 juta/tahun; custom quote (usulan) | Cakupan/batas/hak distribusi/dukungan ditentukan di kontrak. |

Catatan wajib yang harus tampil (ringkas):
- Status harga lisensi: draf/usulan untuk ditinjau pemilik proyek; bukan penawaran mengikat.
- Hak/harga komersial dikonfirmasi lewat perjanjian tertulis.
- Community AGPLv3 tidak otomatis membuat bisnis wajib bayar; biaya komersial hanya jika memilih lisensi komersial.

### 4.2 Paket Cloud (baru, konten final TBD oleh owner)

| Paket | Harga/limit | Catatan |
|---|---|---|
| Cloud Free | Free token (jumlah TBD) | Cocok untuk coba Gatra Cloud. Batas token/fitur/masa berlaku TBD. Tidak ada klaim "unlimited" tanpa definisi. |
| Cloud Pay as You Go | Pay as you go (satuan harga TBD) | Bayar sesuai pemakaian token/resource. Satuan, minimum, pajak, dan metode bayar TBD. |
| Cloud Internal/Team (opsional, jika ada) | TBD | Hanya tampil jika owner menyediakan detail. |

Sampai detail Cloud disetujui, implementasi boleh memakai copy placeholder yang jelas bertanda "detail menyusul/hubungi kami" dan CTA kontak; tidak boleh menampilkan angka palsu.

## 5. Referensi UX (adaptasi, bukan salin)

Struktur ChatGPT pricing yang dijadikan referensi:
- Hero judul + subjudul singkat.
- Toggle kategori paket.
- Kartu paket dengan nama, deskripsi, harga, CTA, bullet value.
- Tabel "Compare features across plans".
- FAQ.
- Fine print.

Adaptasi untuk Gatra:
- Toggle kategori utama: **Cloud** dan **Self-hosted** (default: Cloud, sesuai keputusan owner).
- Grup Cloud menampilkan: `Free` (free token) dan `Pay as you go`.
- Grup Self-hosted menampilkan: `Community (AGPLv3)`, `Commercial Internal`, `Commercial Resale/OEM`, `Commercial SaaS`, `Enterprise`.
- CTA relevan: `Mulai gratis`/`Coba Cloud` (atau mailto/contact placeholder sampai endpoint ada), `Hubungi sales` (`mailto:commercial@gatralaya.com`), `Baca lisensi/docs`.
- Visual mengikuti gaya Gatra (slate/sky/indigo, Inter, dark mode), bukan visual ChatGPT.

## 6. Ruang lingkup implementasi

### 6.1 Route & handler

- Tambah halaman publik `GET /pricing` pada modul `internal/modules/index/`.
- Handler merender SSR template pricing (tanpa React hydration, seperti landing).
- Mendukung `?lang=id|en` menulis cookie `gatra_lang` lalu render ulang; default mengikuti `framework.Resolve(r)`.
- Metadata SEO: title, description, canonical (`/pricing`), OG image, twitter card, favicon/brand icon konsisten dengan landing.
- Tambah `/pricing` ke sitemap publik.
- Tidak ada endpoint API/JSON.

### 6.2 Layout khusus pricing

- Buat template khusus `internal/modules/index/view/pages/pricing.gohtml` (layout pricing khusus).
- Header konsisten dengan landing dan memuat link navigasi ke **Pricing** (keputusan owner: di header). Link aktif/terlihat jelas.
- Footer konsisten dengan landing dan memuat link Pricing.
- Komponen body:
  1. **Hero**: eyebrow "Pricing/Harga", judul, subjudul Gatra Cloud / self-hosted.
  2. **Draft/notice**: callout untuk status draf harga lisensi; callout terpisah/keterangan untuk Cloud "detail paket menyusul" bila nilai belum final.
  3. **Category toggle**: `Cloud` / `Self-hosted`. Aksesibel (`button`, `aria-pressed`/`aria-selected`, keyboard-focus). JS kecil progresif boleh dipakai; tanpa JS konten tetap dapat dipahami (kedua grup terlihat atau Cloud default terbuka secara SSR).
  4. **Plan cards**: kartu per paket.
  5. **Comparison table**: perbandingan per kategori (tabel Cloud dan tabel Self-hosted, atau satu tabel dengan kolom sesuai toggle). Harus tetap terbaca di mobile.
  6. **FAQ**: `<details>/<summary>`.
  7. **Bottom CTA**: kontak sales / baca docs lisensi.
  8. **Fine print**: ringkas, non-binding.

### 6.3 Konten kartu minimum

Cloud:
- **Free**: label "Free", sublabel "Free token", deskripsi singkat, CTA (`Hubungi kami`/`Mulai` placeholder sesuai keputusan), bullet (token gratis TBD, cocok untuk evaluasi, tanpa kartu kredit TBD — hanya jika dikonfirmasi; kalau belum, jangan klaim).
- **Pay as you go**: label "Pay as you go", deskripsi, CTA kontak/waitlist, bullet (bayar sesuai pemakaian, skala naik, detail harga TBD).

Self-hosted (dari docs): Community, Commercial Internal, Resale/OEM, Commercial SaaS, Enterprise dengan harga/batas sesuai bagian 4.1.

CTA paket:
- Cloud Free / PAYG: `mailto:commercial@gatralaya.com?subject=Gatra%20Cloud` (placeholder sampai ada onboarding cloud).
- Community: `Baca quickstart` (`/docs/{lang}/quickstart`) + link lisensi.
- Commercial Internal/Resale/SaaS/Enterprise: `Hubungi sales` (`mailto:commercial@gatralaya.com`).

### 6.4 Comparison table

Minimal dua tabel atau dua set kolom:

Cloud table (kolom: Aspek, Free, Pay as you go):
- Harga
- Token included
- Biaya tambahan
- Cocok untuk
- Dukungan/SLA (TBD)

Self-hosted table (kolom: Aspek, Community, Commercial Internal, Resale/OEM, Commercial SaaS, Enterprise):
- Biaya lisensi
- Siapa yang boleh memakai
- Cakupan produk/organisasi/tenant
- Akses pelanggan luar/end user
- Kewajiban/source
- Dukungan/SLA/implementasi
- Harga

Nilai self-hosted harus sinkron dengan docs. Nilai Cloud yang belum final ditampilkan sebagai "TBD / Hubungi kami" secara konsisten (bukan angka asumsi).

### 6.5 FAQ minimum

Minimal 6 pertanyaan, bilingual:
1. Apakah ada Gatra Cloud? / Is there a Gatra Cloud?
2. Apa itu Free token dan Pay as you go? / What are Free tokens and Pay as you go?
3. Apakah Gatra self-hosted gratis? / Is self-hosted Gatra free?
4. Apakah bisnis wajib membayar IDR 18 juta? / Does a business have to pay IDR 18 million?
5. Kapan perlu Resale/OEM atau SaaS license? / When do I need Resale/OEM or a SaaS license?
6. Bagaimana cara meminta lisensi komersial atau akses Cloud? / How do I request a commercial license or Cloud access?

Jawaban harus jujur terhadap sumber: Cloud detail TBD/kontak sales; lisensi mengacu ke docs.

### 6.6 i18n

- Semua teks user-facing lewat key i18n di `locales/id.json` dan `locales/en.json`.
- Tidak ada hardcoded user-facing string di template/handler kecuali nilai teknis/URL.
- Key baru memakai prefix `pricing.*` dan `landing.nav.pricing` / `landing.footer.pricing`.

### 6.7 Navigasi / sitemap

- Tambahkan link `Pricing/Harga` di **header landing** (keputusan owner).
- Tambahkan link `Pricing/Harga` di footer landing dan footer pricing.
- Tambahkan `/pricing` ke `sitemap.xml` (keputusan owner).
- Jangan menambah item menu `/app`.

## 7. Perubahan file yang diharapkan

- `internal/modules/index/handler.go` — handler `Pricing`, data template, dukungan `?lang=`.
- `internal/modules/index/routes.go` — route `GET /pricing`.
- `internal/modules/index/view/pages/pricing.gohtml` — template/layout pricing khusus.
- `internal/modules/index/view/pages/landing.gohtml` — tambah link Pricing di header + footer.
- `internal/modules/index/sitemap`/handler sitemap terkait — tambah `/pricing`.
- `locales/id.json` — key `pricing.*` + nav/footer label.
- `locales/en.json` — key `pricing.*` + nav/footer label.
- `internal/modules/index/pricing_test.go` (atau landing_test.go) — render test SSR, i18n, toggle markup, paket utama, CTA, sitemap.

Tidak ada perubahan schema DB, tidak ada dependency baru.

## 8. Acceptance criteria

1. `GET /pricing` mengembalikan 200 dengan HTML berisi hero pricing, toggle Cloud/Self-hosted, kartu paket, tabel perbandingan, dan FAQ.
2. `GET /pricing?lang=id` merender Bahasa Indonesia; `GET /pricing?lang=en` merender English; cookie `gatra_lang` diset.
3. Kategori Cloud menampilkan minimal paket **Free token** dan **Pay as you go**.
4. Kategori Self-hosted menampilkan 5 paket docs: Community, Commercial Internal, Commercial Resale/OEM, Commercial SaaS, Enterprise.
5. Harga/batas self-hosted sesuai docs (termasuk usulan/mulai/custom quote dan batas 1 produk/5 customer/25 tenant).
6. Halaman menampilkan status draf/non-binding untuk harga lisensi; detail Cloud yang belum final tidak ditampilkan sebagai angka palsu.
7. Ada CTA `mailto:commercial@gatralaya.com` untuk sales/cloud contact.
8. Ada link ke `/docs/{lang}/licensing-commercial-use` dan `/docs/{lang}/quickstart` yang relevan.
9. Link `Pricing` ada di header landing dan footer landing; `/pricing` ada di sitemap.
10. Tidak ada hardcoded user-facing string; key id/en lengkap.
11. Layout pricing adalah template khusus; halaman responsif dan mendukung dark mode.
12. Test render pricing lulus; `make lint` dan `make test` exit 0.

## 9. Rencana verifikasi

- `go test ./internal/modules/index/...`
- `make lint`
- `make test`
- Manual smoke: buka `/pricing`, `/pricing?lang=en`, toggle Cloud/Self-hosted, toggle tema, cek CTA mailto, cek link docs, cek sitemap, cek mobile width.

## 10. Keputusan yang sudah ditetapkan

1. Toggle kategori mencakup **Cloud** (Free token + Pay as you go) dan **Self-hosted/Internal + lisensi komersial**. (disetujui owner)
2. Link Pricing ditampilkan di **header** (dan footer). (disetujui owner)
3. `/pricing` masuk ke **sitemap.xml**. (disetujui owner)

## 11. Open questions (harus dikonfirmasi sebelum implementasi final konten Cloud)

1. Berapa jumlah **free token** Cloud dan periode resetnya (harian/bulanan/sekali)?
2. Berapa harga **Pay as you go** (per token/per request/per seat) dan minimum billing?
3. Apakah Cloud Free butuh kartu kredit? batas project/user/storage apa?
4. CTA Cloud arahkan ke mana: waitlist, signup, atau mailto sementara?
5. Apakah perlu paket Cloud tambahan (Team/Business/Internal cloud) selain Free + PAYG?
6. Apakah copy pricing Cloud boleh dipublikasikan sebelum harga final (dengan label "coming soon/TBD")?

## 12. Task Backlog (untuk orchestrator setelah spec disetujui)

1. **Task 1 — Route + handler + sitemap + nav hook**
   - Tambah handler pricing, route `GET /pricing`, sitemap entry, link Pricing di header/footer landing, test dasar route/render.
2. **Task 2 — Template pricing + i18n content**
   - Bangun `pricing.gohtml` layout khusus: hero, notice, toggle Cloud/Self-hosted, kartu Cloud (Free token + PAYG) + kartu self-hosted docs, comparison tables, FAQ, CTA, locale id/en.
3. **Task 3 — Polish + verification**
   - Responsive/dark-mode pass, aksesibilitas toggle/details, sinkronisasi copy dengan docs, test/lint/full test hijau.

Setiap task harus direview oleh reviewer terhadap acceptance criteria task terkait sebelum lanjut.
