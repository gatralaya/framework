# Workspace Billing Credits — Specification

**Status:** Approved
**Owner/approver:** Human approver
**Updated:** 2026-12-14
**Related repositories:** https://github.com/gatralaya/metrics,
https://github.com/gatralaya/admin
**Submodule paths:** `internal/modules/billing/`, `internal/modules/usage/`,
`internal/modules/admin/`
**Related architecture:** `docs/specs/gatra-project/gatra-project-detail.md`, `internal/framework/metrics/`

Kedua repository external tersedia tetapi kosong saat diperiksa pada
2026-12-14; package dan struktur awal submodule perlu dibuat saat implementasi.

## 1. Problem and context

Gatra menyediakan workspace personal dan workspace bersama. Data kanonis
workspace dan membership berada di tenant database pemilik workspace. Anggota
yang menerima undangan memakai workspace tersebut melalui API dengan identitas
masing-masing; request mereka tetap diarahkan ke tenant kanonis workspace.

Produk membutuhkan billing berbasis usage token. Setiap akun menerima grant
awal 100.000 token (nilai default dapat dikonfigurasi admin). Setiap request API
yang terotorisasi pada workspace memakai satu token dari saldo akun owner
workspace saat ini, siapa pun pemanggilnya. Saldo adalah milik akun dan
digunakan bersama oleh seluruh workspace akun tersebut.

Artinya, request owner pada workspace miliknya sendiri mengurangi saldo
akunnya. Jika akun yang sama mengakses workspace milik akun lain sebagai member,
saldo yang berkurang adalah saldo owner workspace tersebut, bukan saldo akun
member.

Saat ini metrik internal framework di `internal/framework/metrics/` adalah
registry in-process Prometheus, bukan ledger billing durable. Belum ada saldo,
debit atomik, pencegahan request saat saldo habis, atau breakdown usage
workspace untuk owner.

Pemilik produk menginginkan modul external dari repository `metrics`, dipasang
sebagai Git submodule di `internal/modules/usage/`. Modul menyediakan halaman
**Usage** untuk menampilkan saldo akun dan total token yang telah digunakan
oleh tiap workspace milik owner. Modul external dari repository `admin`, di
`internal/modules/admin/`, menyediakan UI operator untuk mengatur grant default
dan memberi grant manual melalui layanan billing Usage.

## 2. Goals and success measures

- Akun mendapatkan grant awal satu kali sebesar default 100.000 token yang
  dapat dikonfigurasi admin.
- Setiap request workspace terotorisasi mendebit tepat satu token dari saldo
  akun owner workspace yang berlaku saat request diproses.
- Saldo tidak boleh negatif; request workspace baru ditolak saat saldo habis.
- Owner dapat melihat saldo akun bersama dan total token terpakai per workspace
  melalui menu **Usage**.
- Operator platform dapat mengatur grant default dan memberi grant manual
  melalui UI pada modul **Admin**.
- Request member menambah usage workspace dan mendebit saldo owner, bukan saldo
  akun member.
- Request ke workspace milik sendiri mendebit saldo akun pemanggil; request ke
  workspace milik orang lain mendebit saldo owner workspace itu.

Ukuran keberhasilan:

- Debit saldo dan pencatatan charge terjadi tepat satu kali secara atomik untuk
  setiap request eligible yang diterima.
- Request yang ditolak sebelum autentikasi/membership valid atau karena saldo
  habis tidak mendebit saldo.
- Request setelah ownership transfer mendebit owner baru.
- Pengguna selain owner tidak dapat membaca saldo dan breakdown workspace
  tersebut.

Belum ada target numerik overhead atau SLA pembaruan breakdown asynchronous;
validasi mengukur dan melaporkan hasil tanpa mengklaim target produksi.

## 3. Scope and non-goals

### In scope

- Integrasi repository `https://github.com/gatralaya/metrics` sebagai Git
  submodule di `internal/modules/usage/`.
- Integrasi repository `https://github.com/gatralaya/admin` sebagai Git
  submodule di `internal/modules/admin/`, untuk UI operator grant billing.
- Pemberian grant awal default 100.000 token untuk akun baru dan grant satu kali
  kepada akun yang telah ada saat rollout.
- Saldo account-level yang dibagi di seluruh workspace yang saat ini dimiliki
  akun tersebut.
- Debit satu token dan catatan charge durable yang atomik sebelum handler
  bisnis dijalankan.
- Pemblokiran API workspace saat saldo owner habis.
- Breakdown lifetime token/request per workspace yang diagregasi asynchronous
  dari charge events durable.
- UI operator pada modul Admin untuk konfigurasi grant default dan grant manual.
- Pendaftaran modul, halaman privat/menu **Usage**, dan endpoint privat untuk
  saldo serta breakdown.
- Pemrosesan request owner dan seluruh member sebagai satu total workspace;
  debit diarahkan ke owner kanonis saat request dimulai.
- Localization UI menggunakan katalog bersama `locales/id.json` dan
  `locales/en.json`; key Usage memakai prefix `usage.*` dan key Admin memakai
  prefix `admin.*`.

### Out of scope

- Payment gateway, invoice, pembelian/top-up otomatis, refund otomatis, dan
  paket langganan.
- Tarif berbeda per route/operasi; semua request eligible memakai satu token.
- Breakdown per member, route, HTTP method, status code, IP, user agent, atau
  request payload.
- Grafik harian/bulanan atau histori request yang dapat dilihat pengguna.
- Menghitung page view, static assets, login/auth flow, health checks, endpoint
  metrics internal, atau request API yang tidak memiliki workspace scope.
- Menghitung request yang ditolak sebelum autentikasi dan membership workspace
  berhasil diverifikasi, atau request yang ditolak karena saldo habis.
- Jaminan sinkronisasi Git atau agregasi lintas proses/server. Durability yang
  dimaksud berlaku pada database SQLite persisten dalam satu deployment.

## 4. Actors and workflows

### Aktor

- **Akun:** memiliki saldo usage token bersama untuk seluruh workspace yang
  saat ini dimilikinya.
- **Owner workspace:** dapat mengakses halaman Usage untuk melihat saldo akun
  dan total penggunaan workspace yang dimilikinya saat ini; charge dibebankan
  ke saldo akun owner saat itu.
- **Member workspace:** memakai API workspace; request validnya mengurangi
  saldo owner workspace, bukan saldo member.
- **Pengelola platform:** satu-satunya pihak yang dapat mengakses UI **Admin**
  untuk mengatur grant default dan memberi grant saldo manual. Status sebagai
  owner/member workspace tidak memberikan akses Admin.
- **Usage module:** memberikan grant, melakukan debit atomik, menyimpan charge
  event durable, memproses breakdown asynchronous, dan menyajikan data owner.
- **Admin module:** menyajikan UI operator dan meneruskan perubahan grant ke
  layanan Usage; modul ini tidak menulis langsung ke tabel billing.
- **Workspace API handler:** menetapkan workspace scope hanya setelah
  autentikasi dan pemeriksaan membership kanonis berhasil.

### Alur pendaftaran dan grant

1. Pada pendaftaran akun berhasil, platform memberikan grant awal sebesar
   konfigurasi default, yaitu 100.000 token bila tidak dikustomisasi.
2. Grant hanya diterapkan satu kali per akun; retry pendaftaran/provisioning
   tidak boleh memberikan grant kedua.
3. Saat rollout, akun lama menerima grant awal satu kali dengan nilai default
   yang berlaku pada saat migrasi.
4. Operator dapat memberi grant tambahan manual dengan nilai dan alasan
   operasional melalui Admin; Usage mencatat hasil grant secara durable dan
   idempotent.

### Alur request workspace

1. User mengirim request ke API workspace.
2. Handler memvalidasi session serta role/member terhadap workspace kanonis dan
   menentukan akun owner saat ini.
3. Sebelum handler bisnis dijalankan, satu transaksi atomik memeriksa saldo
   owner, mengurangi satu token, dan menyimpan charge event untuk workspace.
4. Jika saldo nol, request ditolak tanpa menjalankan handler bisnis dan tanpa
   debit.
5. Jika debit/ledger transaksi gagal, transaksi rollback dan request ditolak;
   API tidak boleh melayani request tanpa charge yang durable.
6. Setelah transaksi berhasil, handler bisnis berjalan. Respons 2xx, 4xx, atau
   5xx setelah titik charge tidak mengembalikan token secara otomatis.
7. Consumer asynchronous membaca charge events durable dan memperbarui
   breakdown workspace secara idempotent. Event tertunda diproses kembali
   setelah restart.

### Alur melihat usage

1. Pengguna membuka menu **Usage**.
2. Halaman menampilkan saldo tersisa akun dan workspace yang role kanonis
   pengguna saat ini adalah owner.
3. Untuk setiap workspace, halaman menampilkan jumlah token/request lifetime
   yang telah diagregasi. Breakdown dapat tertunda sementara charge event
   menunggu diproses; saldo tersisa sudah mencerminkan charge yang commit.
4. Identitas member pemanggil tidak ditampilkan atau disimpan di charge event.

## 5. Requirements

### API requirements

### FR-01 [Must] Grant awal akun secara idempotent

Setiap akun baru yang berhasil didaftarkan harus menerima satu grant awal
token. Nilai default adalah 100.000 dan dapat diubah admin melalui konfigurasi
platform sebelum akun dibuat.

Grant harus idempotent per akun. Retry registrasi/provisioning atau restart
tidak boleh menggandakan grant.

### FR-02 [Must] Grant awal satu kali untuk akun yang sudah ada

Saat fitur billing pertama kali diaktifkan, setiap akun yang sudah ada harus
menerima satu grant awal sesuai nilai default yang berlaku pada rollout.
Migrasi harus idempotent sehingga dapat dijalankan ulang tanpa memberi grant
ganda.

Perubahan nilai default setelah grant diberikan hanya memengaruhi grant baru;
saldo akun yang sudah ada tidak berubah otomatis.

### FR-03 [Must] Satu saldo bersama per akun owner

Saldo berada pada akun, bukan per workspace. Semua workspace yang saat ini
dimiliki akun memakai saldo yang sama.

Untuk setiap request, akun yang didebit adalah owner kanonis workspace yang
diakses saat request diotorisasi. Karena itu:

- Jika pemanggil adalah owner workspace, saldo akun pemanggil berkurang.
- Jika pemanggil adalah member workspace milik akun lain, saldo owner workspace
  tersebut berkurang, bukan saldo member.
- Jika akun yang sama memiliki workspace A dan menjadi member workspace B milik
  akun lain, request ke A mengurangi saldo akunnya sendiri; request ke B
  mengurangi saldo owner B.

Saldo account-level tersebut digunakan bersama seluruh workspace yang dimiliki
akun itu.

### FR-04 [Must] Debit atomik satu token per request eligible

Setiap HTTP API request yang mencapai tahap setelah session valid dan
membership/ownership workspace kanonis terverifikasi harus mendebit tepat satu
token sebelum handler bisnis dijalankan.

Debit saldo dan pencatatan charge event durable harus berada dalam satu
transaksi. Transaksi hanya boleh berhasil bila saldo tersedia sekurangnya satu
token. Saldo tidak boleh menjadi negatif, termasuk pada request paralel.

### FR-05 [Must] Biaya request tidak dikembalikan otomatis

Setiap request yang sudah didebit tetap ditagih walaupun handler bisnis
kemudian merespons 4xx atau 5xx. Request yang ditolak sebelum autentikasi dan
membership valid tidak ditagih. Request yang ditolak karena saldo habis juga
tidak ditagih.

Retry dari client adalah HTTP request baru dan dikenai satu token baru; satu
request yang sama tidak boleh didebit dua kali oleh middleware/hook internal.

### FR-06 [Must] Pemblokiran saat saldo habis dan billing failure

Jika saldo akun owner nol, request workspace harus ditolak sebelum handler
bisnis dijalankan dengan response `402 Payment Required` dan pesan terlokalisasi.

Jika transaksi debit atau pencatatan durable gagal, transaksi harus rollback,
request bisnis tidak boleh dijalankan, dan API harus mengembalikan error
server yang dapat diamati. Sistem tidak boleh fail-open untuk billing debit.

Kegagalan consumer breakdown setelah debit durable tidak boleh menggagalkan
request bisnis; event harus tetap menunggu retry dan diproses idempotent.

### FR-07 [Must] Scope request yang ditagih

Charge berlaku untuk semua API yang beroperasi pada workspace setelah
autentikasi dan membership valid, termasuk API tasks, sprints, workspaces, dan
modul workspace-scoped lainnya.

Halaman HTML, static assets, API non-workspace, login/auth, health,
`/internal/metrics`, API Usage/read-only, request tidak terautentikasi, request
workspace tidak valid, serta request yang ditolak karena saldo habis tidak
dikenai charge.

Workspace ID dari body/query/header/path bukan bukti akses. API harus
memverifikasi membership kanonis sebelum debit.

### FR-08 [Must] Charge mengikuti owner kanonis terkini

Charge diarahkan ke akun yang memiliki role owner kanonis saat request
workspace diotorisasi. Setelah ownership transfer, request berikutnya
dibebankan ke owner baru; charge dan saldo historis owner sebelumnya tidak
dipindahkan atau dikembalikan.

### FR-09 [Must] Breakdown lifetime per workspace

Setiap charge event durable harus berisi workspace scope agar sistem dapat
mengagregasi jumlah request/token terpakai per workspace. Breakdown adalah
kumulatif sejak billing aktif, dapat tertunda sampai consumer memproses event,
dan tidak berlaku surut.

Request owner dan seluruh member yang sah menambah breakdown workspace yang
sama. Identitas member tidak ditampilkan atau disimpan pada charge event.

### FR-10 [Must] Owner-only Usage API

Endpoint Usage hanya dapat diakses akun yang saat ini memiliki setidaknya satu
workspace dengan role kanonis `owner`. Akun tersebut hanya dapat membaca saldo
akunnya sendiri dan breakdown workspace yang saat ini dimilikinya. Role `member`
saja maupun tidak memiliki akses workspace tidak memberi akses ke endpoint
Usage.

### FR-12 [Must] API konfigurasi grant dan grant manual

API Admin billing menyediakan pembacaan dan perubahan nilai grant default,
pembacaan saldo akun berdasarkan account ID, serta grant manual ke akun.
Perubahan nilai default berlaku untuk grant berikutnya dan tidak mengubah saldo
yang telah diberikan.

Grant manual menerima account identifier, jumlah positif, alasan, dan operation
ID idempotent. Operator ID diambil dari identitas terautentikasi, bukan dari
input klien, dan dicatat untuk audit. Retry dengan operation ID serta payload
yang sama tidak menggandakan saldo; penggunaan ulang ID dengan payload berbeda
ditolak. Semua mutasi melalui layanan Usage agar ledger dan saldo berubah
atomik.

### FR-13 [Must] Otorisasi operasi admin

Endpoint Admin billing hanya dapat digunakan pengelola platform yang
terautentikasi dan berwenang. Otorisasi ini terpisah dari role owner/member
workspace; menjadi owner atau member tidak memberikan akses Admin. User yang
bukan pengelola platform tidak boleh membaca konfigurasi/saldo admin maupun
melakukan mutasi grant.

### FR-14 [Should] Cleanup saat workspace dihapus

Saat workspace dihapus, breakdown dan charge events tertunda untuk workspace
tersebut harus dibersihkan tanpa menghapus saldo atau total konsumsi akun.
Event tertunda tidak boleh menghidupkan kembali breakdown workspace yang
telah dihapus.

### UI requirements

### FR-11 [Must] Usage UI untuk pemilik workspace

Modul Usage menyediakan halaman privat di menu **Usage** untuk akun yang
memiliki setidaknya satu workspace dengan role kanonis `owner`. Halaman
menampilkan saldo tersisa akun dan lifetime token/request terpakai untuk setiap
workspace yang saat ini dimiliki, termasuk loading, error, empty, dan saldo
habis states. Halaman tidak menjadi sumber otorisasi; API tetap memvalidasi
role owner.

### FR-15 [Must] Admin UI untuk pengelola platform

Submodule `internal/modules/admin/` menyediakan halaman billing Admin bagi
pengelola platform, dengan form untuk membaca/mengubah grant default serta
mencari saldo berdasarkan account ID dan mengirim grant manual. UI menampilkan
validasi, hasil operasi, dan error state. Menyembunyikan halaman/menu dari user
biasa bukan pengganti otorisasi server-side.

### NFR-01 [Must] Data minimization

Charge event harus menyimpan account owner ID, workspace ID, event ID internal,
charged unit, dan waktu yang diperlukan untuk billing/aggregation. Jangan
menyimpan requester/member ID, email, route, method, response status, IP, user
agent, header, atau request body.

Grant awal dan grant manual harus memiliki identifier operasi untuk idempotence.
Grant manual juga menyimpan identifier operator platform untuk audit; identitas
ini bukan identitas requester workspace.

### NFR-02 [Must] Billing integrity and durability

Perubahan saldo dan charge event harus atomic/durable. Setelah commit, restart
tidak boleh menghilangkan charge atau mengembalikan token.
Update breakdown dari charge event harus idempotent dan recoverable setelah
restart.

### NFR-03 [Must] Bounded asynchronous work

Consumer breakdown harus memakai concurrency dan ukuran batch terbatas. Modul
tidak boleh membuat satu goroutine atau pekerjaan in-memory yang tidak durable
untuk setiap request.

### NFR-04 [Must] Localization

Semua wording yang terlihat di Usage page, Admin UI, dan response saldo habis
harus berasal dari katalog global `locales/id.json` dan `locales/en.json`.

### NFR-05 [Should] Performance observability

Tes integrasi harus mengukur durasi transaksi debit dan consumer lag pada beban
tes yang dicatat. Tidak ada SLA numerik yang dijanjikan pada rilis pertama.

## 6. API specification and composition

### 6.1 Module and service composition

Billing backend berada di submodule `internal/modules/usage/`
(`https://github.com/gatralaya/metrics`) sebagai bagian dari Go module host
`github.com/gatralaya/framework`. Backend ini memiliki HTTP handlers, billing
service, repository/control-DB schema, request charging boundary, dan worker
aggregate. Tidak ada `go.mod` nested.

Submodule `internal/modules/admin/` (`https://github.com/gatralaya/admin`)
menyediakan Admin UI saja. Endpoint Admin billing tetap dimiliki dan
diimplementasikan oleh Usage backend. Admin UI mengakses endpoint itu melalui
HTTP pada origin yang sama; Admin tidak mengimpor repository Usage untuk
mengubah state dan tidak mengakses database secara langsung.

```text
Workspace API request
  -> session authentication
  -> canonical workspace membership/ownership validation
  -> Usage billing service: atomic debit + durable charge event
  -> existing business handler
  -> async aggregate worker

Owner Usage API
  -> session + canonical owner check
  -> Usage service/repository
  -> control DB + canonical workspace metadata

Platform Admin API
  -> platform-manager authentication/authorization
  -> Usage billing service
  -> control DB

Usage UI / Admin UI
  -> same-origin JSON APIs above
```

`Register` mendaftarkan schema dan routes saja; worker dijalankan dan
dihentikan mengikuti lifecycle modul. Modul privat `billing`, `usage`, dan
`admin` dimasukkan ke builtins oleh `scripts/generate-module-imports.sh`
berdasarkan keberadaan source `module.go` di setiap submodule. Script dijalankan
otomatis sebelum `make dev`, `make test`, `make build`, `make lint`, dan
`make e2e`. File import hasil generate diabaikan Git. Jika source private tidak
ada, modul itu memang tidak dimasukkan agar checkout publik dapat build tanpa
kredensial. Dalam mode ini workspace API berjalan tanpa billing dan endpoint/
UI Usage serta Admin tidak tersedia; ini adalah perilaku Community yang
disengaja, bukan fallback untuk build yang meminta semua modul privat. Jika
`admin` atau `usage` tersedia tetapi dependency `billing` tidak ada, generator
harus gagal dengan error yang jelas, bukan membuat build yang tidak lengkap.
Source submodule yang tersedia tetap harus menggunakan commit yang dipin.

### 6.2 HTTP route inventory

| Method | Route | Owner | Access rule | Billing |
|---|---|---|---|---|
| `GET` | `/{username}/api/usage` | Usage backend | Session harus cocok dengan username path; akun harus owner dari setidaknya satu workspace. Data hanya saldo akun sendiri dan workspace yang dimiliki. | Tidak ditagih |
| `GET` | `/api/admin/billing/initial-grant` | Usage backend | Pengelola platform saja | Tidak ditagih |
| `PUT` | `/api/admin/billing/initial-grant` | Usage backend | Pengelola platform saja | Tidak ditagih |
| `GET` | `/api/admin/billing/accounts/{account_id}` | Usage backend | Pengelola platform saja | Tidak ditagih |
| `POST` | `/api/admin/billing/accounts/{account_id}/grants` | Usage backend | Pengelola platform saja | Tidak ditagih |
| `GET`, `POST`, `PATCH`, `DELETE` | `/{username}/api/{workspace-module}/{workspace-scoped-resource...}` | Modul workspace yang sudah ada | Session valid, workspace kanonis valid, dan membership/ownership sudah lolos | Satu token per request yang eligible |

`/{username}/api/{workspace-module}/...` mencakup endpoint workspace-scoped
seperti tasks, sprints, dan workspaces, bukan endpoint auth, Usage, admin,
health, atau internal metrics. HTTP method dan path tidak mengubah tarif satu
token per request. Request yang tidak lolos autentikasi/membership atau ditolak
karena saldo nol tidak didebit. Daftar route bisnis tetap dimiliki modul
masing-masing; setiap handler yang menerima workspace scope harus memakai satu
charging boundary yang sama.

Halaman UI bukan endpoint JSON dan dirinci pada bagian UI. Migrasi grant satu
kali untuk akun existing adalah operasi deployment idempotent, bukan route
publik.

### 6.3 API behavior and payload contracts

`GET /{username}/api/usage` mengembalikan:

```json
{
  "balance": {
    "remaining_tokens": 90000,
    "total_granted": 100000,
    "total_charged": 10000
  },
  "workspaces": [
    {
      "id": "workspace-id",
      "name": "Workspace",
      "total_requests": 120,
      "total_tokens": 120,
      "updated_at": "2026-12-14T03:00:00Z"
    }
  ]
}
```

`workspaces` hanya berisi workspace yang saat ini dimiliki akun. Aggregate
belum diproses dapat memiliki jumlah nol dan `updated_at` null. Response tidak
mengandung charge event atau requester/member identity.

`GET /api/admin/billing/initial-grant` mengembalikan
`{"amount": 100000}`. `PUT` menerima `{"amount": <positive integer>}` dan hanya
mengubah nilai untuk grant berikutnya. `GET
/api/admin/billing/accounts/{account_id}` mengembalikan account ID serta saldo,
total grant, dan total charge; jangan menyertakan email atau data personal yang
tidak dibutuhkan.

Contoh response account lookup:

```json
{
  "account_id": "account-id",
  "remaining_tokens": 90000,
  "total_granted": 100000,
  "total_charged": 10000
}
```

`POST /api/admin/billing/accounts/{account_id}/grants` menerima:

```json
{
  "amount": 5000,
  "reason": "Support adjustment",
  "operation_id": "unique-operation-id"
}
```

Operator ID berasal dari kredensial yang sudah diverifikasi server. Response
berisi hasil grant dan saldo terbaru, misalnya:

```json
{
  "grant": {
    "operation_id": "unique-operation-id",
    "amount": 5000,
    "reason": "Support adjustment",
    "created_at": "2026-12-14T03:00:00Z"
  },
  "balance": {
    "remaining_tokens": 95000,
    "total_granted": 105000,
    "total_charged": 10000
  }
}
```

Reuse operation ID dengan account ID, amount, dan reason yang sama
mengembalikan hasil idempotent; reuse dengan account ID atau payload berbeda
menghasilkan `409 Conflict`. Error API mengikuti JSON
error envelope framework dan memakai status yang sesuai: `401` unauthenticated,
`403` unauthorized, `404` account tidak ditemukan, dan `400`/`422` input tidak
valid. Debit saat saldo nol mengembalikan `402` dengan stable error code
`insufficient_credits`.

### 6.4 Authorization and charging sequence

Workspace request wajib menjalankan urutan:

1. Validasi session dan username.
2. Resolve workspace dari sumber kanonis dan verifikasi membership/ownership.
3. Ambil owner ID kanonis; jangan mempercayai workspace ID dari body/query/
   header tanpa validasi.
4. Dalam satu transaksi control DB, verifikasi saldo, kurangi satu token, dan
   simpan durable charge/outbox event.
5. Setelah commit, jalankan handler bisnis.

Debit atau ledger error harus rollback, dicatat secara observable, dan fail
closed sebelum handler. Handler yang setelah charge mengembalikan 2xx/4xx/5xx
tetap dikenai satu token. Admin routes dipasang pada root mux, tidak pada
`RegisterUserMount`; autentikasi session biasa tidak cukup, Admin harus
memverifikasi role pengelola platform. Role tersebut tidak diwarisi dari role
workspace.

### 6.5 Persistence, workers, and compatibility

- Control SQLite adalah sumber saldo, grant/charge ledger, durable outbox, dan
  aggregate lintas tenant. Saldo disimpan per account ID dengan
  `remaining_tokens`, `total_granted`, `total_charged`, dan timestamp.
- Debit saldo dan pencatatan charge event (owner ID, workspace ID, unit, event
  ID, timestamp) harus atomic.
- Grant awal dan manual memiliki operation ID unik. Nilai grant default
  disimpan durable dan dibaca ketika grant diberikan; rollout akun existing
  menggunakan nilai saat migrasi dan idempotent.
- Worker bounded memproses event ke aggregate `total_requests`/
  `total_tokens`; update aggregate dan status event atomic, idempotent, dan
  recoverable setelah restart.
- Cleanup workspace menggunakan tombstone/durable operation agar event tertunda
  tidak menghidupkan kembali breakdown. Charge historis tidak mengubah saldo.
- Ledger tidak menyimpan requester ID, email, route, method, response status,
  IP, user agent, header, atau request body. Grant menyimpan operator ID,
  operation ID, jumlah, reason, dan waktu untuk audit.
- Tidak ada perubahan pada response API bisnis yang sudah ada, tidak ada
  backfill request historis, dan control DB bukan sumber otorisasi workspace.

## 7. UI specification and composition

### 7.1 Pages and routes

| Method | Route | Submodule | Audience | Page purpose |
|---|---|---|---|---|
| `GET` | `/{username}/usage` | `internal/modules/usage/` | Owner dari setidaknya satu workspace | Saldo akun dan breakdown per workspace |
| `GET` | `/admin/billing` | `internal/modules/admin/` | Pengelola platform saja | Konfigurasi grant awal dan grant manual |

Usage page berada pada shell aplikasi pengguna dan hanya menampilkan data yang
dikembalikan Usage API. Admin billing page berada di root namespace platform
dan bukan bagian dari menu/workspace pengguna. Page guard meningkatkan UX,
tetapi API authorization tetap wajib; menyembunyikan menu bukan kontrol akses.

### 7.2 UI module composition

- `internal/modules/usage/` memuat frontend page/menu Usage dan typed API client
  untuk `GET /{username}/api/usage`. Menu hanya ditampilkan kepada owner; API
  tetap menolak member dan user tanpa workspace-owned access.
- `internal/modules/admin/` memuat halaman `/admin/billing`, form konfigurasi
  initial grant, account ID lookup, form manual grant, validasi input, dan
  tampilan hasil. Typed API client hanya memanggil route Admin di bagian 6.2.
- Admin UI tidak memiliki query/storage billing sendiri dan tidak memanggil
  endpoint tenant Usage sebagai jalan pintas.
- Kedua UI menggunakan `locales/id.json` dan `locales/en.json`; key Usage
  berprefix `usage.*` dan Admin berprefix `admin.*`. Error code API
  `insufficient_credits` dipetakan UI ke pesan lokal.
- Usage UI menyediakan loading/error/empty states, saldo habis, serta label
  kapan aggregate terakhir diperbarui. Admin UI menyediakan loading/error/
  success states dan tidak mengirim operator ID dari form.
- Usage client mengirim session pengguna yang memiliki workspace. Admin client
  memakai kredensial same-origin untuk pengelola platform setelah mekanisme
  autentikasinya diputuskan; session pengguna workspace saja tidak memberi
  akses Admin.

### 7.3 UI/API work boundary

Backend API dapat diimplementasikan dan diuji tanpa UI. UI mengonsumsi hanya
route contract bagian 6.2–6.3 dan tidak boleh menambah business logic billing.
Perubahan pada payload atau route harus dikoordinasikan antara pemilik API
(`usage`) dan UI (`usage`/`admin`) sebelum implementasi.

## 8. Decisions, assumptions, risks, and open questions

### Keputusan dari pemilik kebutuhan

- Grant awal: 100.000 token default, nilai dapat dikustomisasi admin.
- Akun existing menerima satu grant awal saat rollout.
- Saldo adalah saldo account-level bersama untuk semua workspace yang dimiliki
  akun.
- Biaya: satu token per API request workspace yang eligible.
- Request setelah autentikasi dan membership valid ditagih termasuk bila handler
  kemudian merespons error.
- Saldo nol memblokir request workspace baru.
- Debit saldo dan pencatatan charge harus synchronous dan atomic sebelum
  handler bisnis; debit/ledger failure fail-closed.
- Breakdown per workspace dapat diproses async dari event durable.
- Konfigurasi grant default dan grant manual dilakukan melalui UI pada modul
  Admin; CLI grant bukan bagian scope.
- Setelah ownership transfer, request berikutnya dibebankan ke saldo owner baru;
  saldo historis tidak berpindah.
- Tampilan Usage memperlihatkan saldo akun dan total terpakai per workspace,
  owner-only.
- Payment gateway dan automatic top-up bukan bagian rilis awal.
- Label menu: **Usage**; UI memakai localization shared id/en.
- Otorisasi pengelola platform memakai akun terautentikasi yang email
  ternormalisasinya tercantum di `PLATFORM_ADMIN_EMAILS`; API tetap menjadi
  sumber otorisasi, bukan UI.
- Repository external: `https://github.com/gatralaya/metrics`.
- Struktur repo external: source package di dalam root Go module host; tidak ada
  `go.mod` nested. Repo external masih kosong, sehingga struktur sumber awal
  akan dibuat saat implementasi.
- Repository external Admin: `https://github.com/gatralaya/admin`, dipasang di
  `internal/modules/admin/` sebagai submodule dan berada di root Go module host
  tanpa `go.mod` nested. Repo masih kosong dan struktur sumber awal dibuat saat
  implementasi.
- Keputusan ini belum merupakan approval atas keseluruhan spesifikasi.

### Asumsi yang diusulkan

- Nilai unit ini adalah usage/billing token per HTTP request, bukan token model
  AI atau token autentikasi.
- Setiap HTTP retry dari client adalah request baru dan dikenai biaya baru;
  idempotence hanya mencegah double-charge internal untuk satu request.
- Akun owner kini memiliki satu saldo yang dibagi semua workspace miliknya.
- Saat ownership transfer, role owner kanonis menentukan account yang didebit
  untuk request selanjutnya; charge lama tetap pada akun yang dahulu membayar.
- Grant default untuk existing accounts memakai nilai konfigurasi yang berlaku
  saat migration rollout dan hanya diberikan sekali.
- Admin UI mengubah default untuk grant mendatang dan grant manual menambah
  saldo/total grant tanpa mengubah charge historis.
- Tidak ada SLA consumer lag atau overhead numerik untuk rilis pertama;
  validasi mengukur hasil tanpa menjanjikan target produksi.

### Risiko

- **Write amplification dan contention:** setiap request eligible menulis ke
  control SQLite; transaksi debit harus atomic agar saldo tidak overspend.
- **Availability:** fail-closed saat debit/ledger gagal melindungi billing
  integrity tetapi dapat menolak request workspace saat control DB bermasalah.
- **Instrumentasi terlewat:** handler workspace yang tidak melewati charging
  path dapat menyediakan request tanpa charge. Audit semua routes wajib.
- **Charge ganda:** middleware dan handler yang sama-sama men-debit dapat
  menagih dua kali. Gunakan satu charging boundary per HTTP request.
- **Saldo habis:** tidak ada payment/top-up otomatis; akun butuh grant manual
  operator untuk melanjutkan.
- **Data ledger tumbuh:** billing records/processed events membutuhkan rencana
  retensi atau compact/archive yang tidak menghilangkan saldo dan totals.
- **Repo bootstrap:** repository external masih kosong; package dan test awal
  harus dibuat dalam layout Go module host yang telah disepakati.
- **Admin privilege:** kesalahan otorisasi atau audit pada Admin dapat
  memungkinkan perubahan saldo tanpa izin; validasi akses operator dan catatan
  grant merupakan syarat rilis.
- **Consumer lag:** saldo berkurang saat debit commit, tetapi breakdown per
  workspace dapat tertinggal sampai event diproses.

### Open questions

- Kebijakan retensi/archive untuk processed billing ledger belum ditentukan.
  Spec ini mengharuskan saldo dan totals tetap benar, tetapi keputusan retensi
  ledger perlu diputuskan sebelum rilis produksi.
- Source modul privat dimasukkan ke builtins secara otomatis saat source
  submodule tersedia di checkout. Checkout Community tanpa source privat tetap
  dapat build dan berjalan tanpa billing, Usage API, maupun Admin API/UI.
- Belum ada target SLA agregasi atau overhead yang disetujui; tidak ada klaim
  kapasitas produksi dalam rilis ini.

## 9. Acceptance criteria

### AC-01 (covers FR-01, FR-02)

Given konfigurasi initial grant bernilai 100.000, When akun baru berhasil
terdaftar, Then saldo awalnya tepat 100.000 dan retry registration tidak
menambah grant kedua.

### AC-02 (covers FR-01, FR-02)

Given konfigurasi initial grant diubah menjadi nilai lain, When akun baru
terdaftar, Then grant menggunakan nilai konfigurasi tersebut. Perubahan config
tidak mengubah saldo akun yang sudah memperoleh grant.

### AC-03 (covers FR-02)

Given akun existing ada sebelum rollout billing, When migrasi grant dijalankan
lebih dari sekali, Then setiap akun hanya menerima satu grant berdasarkan nilai
default rollout.

### AC-04 (covers FR-03, FR-04)

Given owner memiliki saldo dan dua workspace, When API request valid dilakukan
pada kedua workspace, Then kedua charge mengurangi saldo account-level yang
sama.

### AC-05 (covers FR-03, FR-04, FR-09)

Given akun A memiliki workspace A dan menjadi member di workspace B milik akun
B, When akun A membuat satu request pada masing-masing workspace, Then saldo A
berkurang satu token untuk workspace A, saldo B berkurang satu token untuk
workspace B, breakdown masing-masing workspace bertambah satu setelah consumer
memproses event, dan tidak ada charge yang dibebankan ke akun yang salah.

### AC-06 (covers FR-04)

Given beberapa request paralel bersaing atas saldo yang tersisa, When jumlah
request melebihi saldo, Then hanya sebanyak saldo yang tersedia yang boleh
berhasil didebit dan saldo akhir tidak pernah negatif.

### AC-07 (covers FR-05, FR-07)

Given request telah lolos autentikasi dan membership valid, When handler bisnis
kemudian mengembalikan 2xx, 4xx, atau 5xx, Then satu token tetap didebit dan
satu charge event durable tersimpan.

### AC-08 (covers FR-06)

Given saldo owner adalah nol, When request workspace terotorisasi tiba, Then
server mengembalikan 402 sebelum handler bisnis dijalankan dan saldo tetap nol.

### AC-09 (covers FR-06, NFR-02)

Given transaksi debit atau append charge event gagal, When request workspace
diproses, Then transaksi rollback, handler bisnis tidak dijalankan, saldo tidak
berubah, dan error server dicatat secara observable.

### AC-10 (covers FR-06, NFR-03)

Given durable charge event sudah commit tetapi consumer berhenti, When aplikasi
dimulai kembali, Then event diproses dan breakdown workspace bertambah tepat
satu kali tanpa mengubah debit saldo yang sudah commit.

### AC-11 (covers FR-08)

Given workspace ditransfer dari owner A ke owner B, When request berikutnya
lolos otorisasi, Then saldo B didebit dan saldo A tidak berubah; charge yang
telah dilakukan sebelum transfer tetap berada di akun A.

### AC-12 (covers FR-10, FR-11)

Given owner membuka Usage, When halaman dan API memuat billing data, Then owner
melihat saldo akunnya, lifetime total untuk setiap workspace miliknya, nilai
nol untuk workspace tanpa charge, serta loading/error/empty states.

### AC-13 (covers FR-10)

Given pengguna hanya member workspace atau tidak memiliki akses workspace,
When ia membuka halaman Usage atau meminta saldo/breakdown melalui API, Then
akses ditolak dan data billing owner tidak terungkap.

### AC-14 (covers FR-12)

Given operator platform mengirim dua request ke Admin grant API dengan
operation ID dan payload yang sama, When grant diproses, Then saldo hanya
bertambah satu kali dan retry mengembalikan hasil yang sama; operation ID yang
digunakan ulang dengan payload berbeda ditolak. Jumlah atau reason tidak valid,
dan operation ID kosong, menghasilkan error tanpa mengubah saldo.

### AC-15 (covers FR-13)

Given pengguna bukan pengelola platform (termasuk workspace owner/member)
membuka halaman Admin atau memanggil endpoint Admin billing, When otorisasi
diperiksa, Then akses ditolak dan saldo serta konfigurasi grant tidak berubah.

### AC-16 (covers FR-14)

Given workspace dihapus saat charge event masih pending, When cleanup selesai,
Then breakdown dan pending event workspace dihapus, saldo owner dan jumlah
token yang telah charged tetap tidak berubah, serta event lama tidak
menghidupkan kembali breakdown.

### AC-17 (covers NFR-01)

Given charge dan grant records disimpan, When schema diperiksa, Then hanya
account owner ID, workspace ID bila berlaku, operation/event ID, jumlah unit,
tipe transaksi, operator ID untuk grant manual, alasan grant, dan timestamp
yang diperlukan tersimpan; requester identity dan raw request detail tidak
disimpan.

### AC-18 (covers NFR-03)

Given antrean berisi lebih banyak event daripada ukuran batch consumer, When
consumer memproses antrean, Then concurrency dan batch tidak melampaui batas
yang ditetapkan dan tidak ada satu goroutine per event.

### AC-19 (covers NFR-04)

Given locale Indonesia atau Inggris dipilih, When halaman Usage, Admin, atau
response saldo habis dirender, Then wording menggunakan locale yang sesuai dan
key disimpan di katalog bersama dengan prefix `usage.*` atau `admin.*` sesuai
modul.

### AC-20 (covers NFR-05)

Given integration test mengirim request eligible dan consumer memproses event,
When validasi selesai, Then hasil melaporkan durasi transaksi debit serta
consumer lag yang terukur tanpa klaim SLA atau kapasitas produksi.

### AC-21 (covers FR-01, FR-12)

Given operator platform mengubah nilai grant default melalui Admin API, When
perubahan disimpan dan akun baru didaftarkan, Then grant akun baru memakai nilai
tersebut, saldo akun yang sudah ada tidak berubah.

### AC-22 (covers FR-11, FR-15)

Given owner membuka `/{username}/usage` dan pengelola platform membuka
`/admin/billing`, When masing-masing halaman dimuat, Then Usage memuat data
melalui Usage API dan Admin memuat konfigurasi/account balance melalui Admin
API; Admin dapat menyimpan konfigurasi grant default, mencari saldo account,
mengirim grant manual, dan melihat hasil/error, tanpa UI menulis ke database
billing secara langsung.

### AC-23 (private module build integration)

Given checkout tidak memiliki source submodule privat, When `make build`,
`make test`, atau `make dev` dijalankan, Then generator tidak menambahkan import
privat dan build Community tetap dapat berjalan tanpa akses ke repository
privat. Workspace API berjalan tanpa billing dan endpoint Usage/Admin tidak
terdaftar.

### AC-24 (private module discovery)

Given source modul privat tersedia pada checkout, When target Make dijalankan,
Then generator memasukkan modul yang tersedia ke builtins secara otomatis.
Jika `admin` atau `usage` tersedia tanpa dependency `billing`, generator
menghentikan target dengan error yang menjelaskan dependency tersebut.

## 10. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Bootstrap source package di remote `gatralaya/metrics` sebagai package Go dalam host module (tanpa `go.mod` nested), pin submodule di `internal/modules/usage/`, dan daftarkan modul. | — | Build host menemukan package |
| T2 | Tambahkan schema durable untuk saldo, grant/charge ledger, outbox, aggregate, operation ID, dan tombstone cleanup di control DB. | T1 | AC-01–AC-03, AC-06–AC-10, AC-16–AC-18 |
| T3 | Implementasikan charging boundary yang dipanggil setelah autentikasi dan canonical membership check, sebelum handler bisnis. | T1, T2 | AC-04–AC-09, AC-11 |
| T4 | Implementasikan bounded consumer, retry, aggregate update atomik, restart recovery, dan observability. | T2 | AC-05, AC-10, AC-16, AC-18 |
| T5 | Implementasikan Usage read API `GET /{username}/api/usage` dengan owner-only authorization dan response contract. | T1, T2 | AC-12–AC-13 |
| T6 | Implementasikan API grant/admin routes, initial-grant configuration, account lookup, manual grant, operation idempotence, dan platform-manager authorization. | T1, T2 | AC-14–AC-15, AC-21 |
| T7 | Bootstrap source package di remote `gatralaya/admin` sebagai UI package dalam host module tanpa `go.mod` nested, pin submodule di `internal/modules/admin/`, dan daftarkan modul. | — | Build host menemukan kedua package |
| T8 | Implementasikan Usage page/menu dan typed client terpisah dari Usage API. | T5 | AC-12–AC-13, AC-19 |
| T9 | Implementasikan Admin billing page dan typed client yang hanya memakai route contract Admin API. | T6, T7 | AC-15, AC-19, AC-22 |
| T10 | Tambahkan tes API untuk route inventory, permission boundaries, grants, billing failure modes, concurrency, restart, transfer, cleanup, dan measured debit/consumer latency. | T2–T6 | AC-01–AC-18, AC-20–AC-21 |
| T11 | Tambahkan tes UI untuk route/page access, API client usage, localization, loading/error/success states, dan tanpa akses langsung ke storage. | T8–T9 | AC-12–AC-15, AC-19, AC-22 |
| T12 | Jalankan targeted API/UI tests, localization checks, `make lint`, dan `make test`; catat debit duration serta consumer lag tanpa klaim SLA. | T10–T11 | Semua AC dan NFR |
| T13 | Generate import builtins untuk submodule privat yang tersedia dan jalankan generator sebelum target Make build/dev/test/lint/e2e. | T1, T7 | AC-23–AC-24 |

## 11. Validation, rollout, and operations

### Validasi

- **API:** unit/integration tests untuk route inventory, owner/member/platform
  authorization, grant configuration/manual grant, atomic debit, concurrency,
  failure behavior, restart recovery, transfer ownership, dan workspace
  deletion. Gunakan control DB dan tenant DB terpisah.
- **UI:** tests untuk Usage dan Admin routes/pages, typed API clients,
  localization, permissions reflected in navigation, loading/error/empty/
  success states, serta API errors. Pastikan UI tidak mengakses storage langsung.
- Verifikasi bahwa API/page/health/internal metrics non-workspace tidak
  mengubah aggregate.
- Ukur durasi tambahan di jalur request untuk durable enqueue serta consumer
  lag pada beban tes yang terdokumentasi. Jangan menyimpulkan kapasitas produksi
  dari tes lokal.
- Jalankan `scripts/generate-module-imports.sh` sebelum perintah Go langsung.
  Target `make dev`, `make build`, `make test`, `make lint`, dan `make e2e`
  menjalankannya otomatis. Uji checkout tanpa source privat maupun checkout
  dengan modul privat tersedia untuk memastikan pemilihan import sesuai.

### Rollout

- Pin setiap submodule privat yang tersedia ke commit yang diketahui. Checkout
  publik tidak diwajibkan mengambil repository privat.
- Inisialisasi package source pada kedua repo external yang saat ini kosong;
  jangan menambahkan `go.mod` nested. Commit submodule harus tersedia di remote
  sebelum gitlink dipakai oleh checkout lain.
- Inisialisasi schema usage pada control DB saat modul register/start.
- Seed konfigurasi grant default sebelum grant awal untuk akun baru atau akun
  existing dijalankan. Grant rollout harus idempotent.
- Tidak ada backfill untuk request sebelum modul aktif.
- Total UI menunjukkan agregat yang sudah diproses; jelaskan bahwa event baru
  dapat membutuhkan waktu untuk muncul.

### Operasi dan rollback

- Pantau kegagalan debit/ledger, grant operation failures, jumlah event
  pending, jumlah process/retry failure, dan umur event tertua.
- Bila transaksi debit/ledger gagal, request bisnis fail-closed. Bila consumer
  breakdown gagal, charge yang sudah durable tetap sah; event menunggu retry
  dan request bisnis tidak dibatalkan.
- Rollback modul menghentikan charging dan consumer tanpa menghapus saldo,
  grant, charge ledger, atau data workspace. Penghapusan billing data merupakan
  keputusan terpisah dan harus dilakukan dengan cleanup yang aman.

### Contoh penggunaan akun baru

Pada akun baru yang berhasil provisioned, halaman Usage dapat menampilkan satu
contoh penggunaan sintetis yang berlokalisasi untuk workspace personal. Contoh
itu wajib ditandai **sampel tidak dapat ditagihkan** / **non-billable sample**
dan hanya bersifat presentasi. Ia tidak boleh ditulis ke grant, saldo, charge
ledger, aggregate workspace, atau total akun dan tidak mengurangi grant awal
yang dikonfigurasi. Contoh tidak boleh ditingkatkan menjadi billing data oleh
retry, worker, migrasi, atau seed ulang.
