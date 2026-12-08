# Proposal: Document Store Koleksi di atas SQLite

**Status:** Proposal — menunggu keputusan implementasi
**Cakupan:** mengganti model penyimpanan relasional aplikasi dengan document
store berbasis koleksi. Setiap tenant memiliki satu file database SQLite untuk
koleksi data tenant; database kontrol bersama menyimpan akun/autentikasi dan
koleksi lintas-tenant. Setiap koleksi memiliki tepat satu tabel data dengan
kolom metadata/index yang didefinisikan secara dinamis dan diakses lewat
library Go di level repository.
**Di luar cakupan MVP:** mengganti SQLite sebagai engine, full-text search
payload, field metadata multi-value, vector search, dan penyimpanan file besar
di object storage. REST API, HTTP handler, dan route koleksi bukan bagian dari
desain ini.

## 1. Ringkasan

Pola akses aplikasi bergeser dari tabel relasional dan JOIN ke dokumen serta
referensi antar-dokumen, seperti document store. SQLite tetap menjadi engine
internal; repository menggunakan library Go dan tidak mengandalkan relasi SQL
sebagai API penyimpanan.

Satu koleksi dipetakan langsung ke satu tabel SQLite khusus:

- Saat koleksi dibuat, framework membuat satu tabel untuk koleksi itu.
- Kolom inti tabel menyimpan ID, payload, content type, dan timestamp.
- Setiap field metadata yang didefinisikan pada koleksi dibuat sebagai kolom
  SQLite dengan tipe yang sesuai.
- Field metadata yang dapat dicari/diurutkan memperoleh indeks pada tabel
  koleksi yang sama.
- Payload tidak dibatasi oleh kolom metadata; payload dapat berupa teks, JSON,
  atau byte biner.
- Repository Go menggunakan library collection store secara langsung; library
  menerima `*sql.DB` dan menangani DDL, CRUD, serta pencarian.

Tidak ada registry global atau foreign key antar-koleksi. Tabel SQLite koleksi
menjadi sumber kebenaran untuk nama, kolom, tipe, required, dan indeks; library
membaca skema melalui `PRAGMA`.
Tidak ada tabel bersama `documents`, `collection_metadata`, atau tabel
`collections`. Record dan metadata-nya berada sebagai satu baris pada tabel
khusus koleksinya. Library ini bukan REST API dan tidak mendaftarkan route
maupun HTTP handler.

Database dibagi menurut batas tenant:

- Database kontrol bersama menyimpan koleksi akun dan autentikasi, termasuk
  `users` dan `auth_otps`, agar akun dapat ditemukan sebelum database tenant
  dipilih. Koleksi lintas-tenant seperti job queue dan scheduler global juga
  ditempatkan di sini.
- Setiap tenant memiliki satu database SQLite terpisah untuk koleksi bisnisnya,
  seperti workspaces, tasks, dan data terkait.
- Batas database adalah tenant, bukan akun user individual. Beberapa user dapat
  mengakses atau mereferensikan data user lain bila aturan bisnis
  mengizinkannya; database tenant bukan pengganti pemeriksaan authorization.
  Akses antar-user dalam tenant diperiksa melalui aturan domain dan membership.
  Assignment lintas-tenant belum diputuskan; jika didukung, perlu alur akses
  dan pencarian lintas database yang eksplisit.
- Satu instance `Store` terikat pada satu `*sql.DB`. Aplikasi memilih database
  kontrol atau database tenant melalui resolver tepercaya; library koleksi
  tidak menentukan tenant berdasarkan input pengguna.
- Transaksi atomik berlaku di dalam satu file database saja. Tidak ada transaksi
  atomik lintas database kontrol dan database tenant.

Database kontrol bukan sistem penyimpanan atau format koleksi yang berbeda:
database kontrol dan setiap database tenant memakai library, API, bentuk tabel,
aturan metadata, dan kontrak koleksi yang sama. Perbedaannya hanya pada database
mana yang dipilih untuk suatu koleksi dan batas transaksi per file.

Database kontrol dipelihara melalui event-driven flow menggunakan Google
Pub/Sub. Karena perubahan sumber dan proyeksi kontrol/tenant dapat berada di
file database berbeda, konsistensi lintas-file bersifat eventual, bukan satu
transaksi atomik. Event harus memiliki ID dan versi entitas yang stabil, dan
consumer harus idempoten. Jika event berasal dari perubahan SQLite, simpan
event di collection outbox pada file sumber dalam transaksi yang sama, lalu
publikasikan ke Pub/Sub. Consumer mengakui event setelah perubahan proyeksi
tersimpan; kegagalan memakai retry dan dead-letter handling, dan event dapat
direplay. Untuk event satu entitas, consumer membandingkan versi agar event
terlambat tidak menimpa state yang lebih baru; gunakan ordering key bila urutan
pemrosesan memang diperlukan. Login, tenant routing, dan pencabutan akses tidak
boleh mengambil keputusan allow berdasarkan proyeksi yang stale; tentukan
sumber otoritatif atau tunggu konfirmasi proyeksi sebelum mengaktifkan akses.
Tenant tidak boleh dirutekan ke database yang status provisioning-nya belum
`ready`.

Lokasi file dikonfigurasi untuk database tenant saat provisioning; semua
koleksi tenant itu memakai file yang sama. Mengganti folder adalah operasi
relokasi database, bukan sekadar mengubah konfigurasi path: salin dengan
mekanisme backup SQLite yang konsisten sambil menghentikan atau mengoordinasikan
penulisan, verifikasi hasil, lalu perbarui resolver dan simpan file lama untuk
rollback. Library collection store tetap menerima koneksi `*sql.DB` dan tidak
mengelola path atau pemindahan file.

## 2. Tujuan dan bukan tujuan

### Tujuan

- Menjadikan satu koleksi setara dengan satu tabel data SQLite.
- Membentuk kolom dan indeks metadata saat koleksi dibuat.
- Memperbarui serta mencari record melalui kolom metadata tabel tersebut.
- Mengubah definisi koleksi saat runtime tanpa mengubah Go struct atau
  menerbitkan versi aplikasi baru.
- Memindahkan tabel aplikasi ke koleksi pada database yang sesuai: kontrol
  bersama atau database tenant.
- Mengisolasi data bisnis dengan satu file SQLite per tenant; satu database
  tetap dapat berisi banyak koleksi.
- Menyediakan operasi Go yang dapat dipanggil repository domain tanpa
  ketergantungan pada HTTP atau bentuk request/response transport.
- Menjadikan payload dokumen sebagai data fleksibel dan metadata/index sebagai
  field koleksi yang terdefinisi.

### Bukan tujuan

- Menghapus kebutuhan migrasi SQLite. Perubahan skema koleksi tetap memerlukan
  operasi DDL SQLite, tetapi dilakukan oleh framework saat runtime.
- Mempertahankan foreign key dan JOIN SQL sebagai kontrak aplikasi. Referensi
  dan konsistensi antar-dokumen ditangani oleh library/domain service.
- Menjanjikan semua jenis data dapat dicari. Search hanya berlaku pada metadata
  yang didefinisikan dan diberi indeks.

## 3. Pemetaan koleksi ke tabel

Misalnya aplikasi membuat koleksi `customer-records` dengan metadata:

| Key metadata | Tipe | Required | Indexed |
|---|---|---:|---:|
| `external_id` | text | Ya | Ya |
| `score` | number | Tidak | Ya |
| `updated_on` | datetime | Tidak | Ya |

Framework akan:

1. Membuat satu tabel data bernama persis `customer-records`.
2. Membuat kolom `meta_external_id`, `meta_score`, dan `meta_updated_on`
   pada tabel itu.
3. Membuat indeks untuk field yang `indexed`.

Payload adalah body dokumen yang opaque; metadata adalah atribut terpisah yang
dipakai untuk filter/sort. Repository memilih atribut pencarian saat membuat
koleksi. Saat memindahkan tabel lama, field yang perlu dicari menjadi metadata;
field lainnya diserialisasi ke payload. Jangan menyimpan nilai logis yang sama
di payload dan metadata kecuali repository memperbarui keduanya secara atomik.

Nama tabel SQL sama persis dengan nama koleksi. Nama koleksi menjadi identifier
SQL, sehingga dibatasi ke huruf kecil ASCII, angka, `_`, dan `-`, dimulai dengan
huruf, dan panjang maksimum 63 karakter. Contoh yang valid: `customer-records`.
Identifier selalu di-quote oleh schema builder; nama mentah tidak pernah
disisipkan ke SQL tanpa validasi dan quoting.

Nama tabel harus unik di dalam file database yang sama (case-insensitive), dan
tidak boleh bertabrakan dengan tabel/view lain atau nama internal SQLite pada
file tersebut. Nama koleksi yang sama boleh digunakan di database tenant yang
berbeda, karena masing-masing memiliki namespace SQLite sendiri. Repository
memilih database tenant berdasarkan identitas tenant tepercaya; pemisahan file
menjadi batas isolasi data tenant, bukan pengganti otorisasi pengguna di dalam
tenant.

```text
customer-records  -> "customer-records"
product-imports   -> "product-imports"
```

Kedua tabel mempunyai kolom inti yang sama, tetapi masing-masing dapat mempunyai
kolom metadata dan indeks yang berbeda.

## 4. Skema tabel sebagai definisi koleksi

Tidak ada tabel metadata/registry terpisah untuk definisi field. Saat
`CreateCollection` dipanggil, schema builder membuat kolom dan indeks sesuai
spec. Library membaca `PRAGMA table_info(...)`, `PRAGMA index_list(...)`, dan
`PRAGMA index_info(...)` untuk mengetahui field, tipe, apakah wajib, dan apakah
diindeks.

Aturan MVP:

- Kolom inti (`id`, `payload`, `content_type`, `created_at`, `updated_at`)
  dibedakan dari metadata melalui nama yang dicadangkan.
- Kolom metadata bernama `meta_<key>`. Tipe kolom SQLite menyimpan tipe field.
- `NOT NULL` menyimpan aturan `required`.
- Keberadaan indeks pada kolom `meta_` menyatakan field `indexed`; field
  terindeks dapat dipakai untuk filter dan sort.
- Tipe, aturan `required`, dan status indeks dibaca ulang lewat PRAGMA; tidak
  diduplikasi di tempat lain.
- Nama dan field key dibatasi sebelum DDL. Query tidak menerima nama kolom/table
  bebas dari pemanggil.
- Schema koleksi diperoleh berdasarkan nama yang diketahui repository; library
  tidak menyediakan enumerasi semua tabel database sebagai koleksi.
- `CollectionSchema` hanya menerima tabel yang mempunyai seluruh kolom inti
  koleksi dan nama kolom metadata berprefix `meta_`; tabel lain ditolak.

Tidak ada foreign key antar-koleksi dan tidak ada JOIN pada API document store.
Relasi seperti `workspace_id`, `user_id`, atau `assignee_id` menjadi reference
ID di metadata/payload. Reference `user_id` dari koleksi tenant menunjuk ke
akun di database kontrol. Validasi reference dan hak akses dilakukan oleh
domain/service, bukan foreign key SQLite. Transaksi tidak dapat mencakup
database kontrol dan database tenant sekaligus.

## 5. Bentuk tabel data koleksi

Untuk contoh koleksi di atas, tabel yang dibuat setara dengan:

```sql
CREATE TABLE "customer-records" (
    id TEXT PRIMARY KEY NOT NULL,
    payload BLOB NOT NULL,
    content_type TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    meta_external_id TEXT NOT NULL,
    meta_score REAL,
    meta_updated_on DATETIME
);

CREATE INDEX "idx_customer-records_external_id"
    ON "customer-records" (meta_external_id);
CREATE INDEX "idx_customer-records_score"
    ON "customer-records" (meta_score);
CREATE INDEX "idx_customer-records_updated_on"
    ON "customer-records" (meta_updated_on);
```

Ini contoh hasil DDL untuk koleksi `customer-records`, bukan SQL yang boleh
langsung dijalankan dengan nama mentah dari pemanggil. Tabel dan indeks dibuat
oleh schema builder internal setelah identifier divalidasi dan di-quote. Nama
indeks mengikuti pola internal `idx_<collection>_<field>`; schema builder juga
memeriksa benturan nama objek indeks di `sqlite_schema`.

### Pemetaan field library ke kolom SQL

| Field API/definisi | Kolom pada tabel koleksi | Tipe SQLite | Aturan |
|---|---|---|---|
| ID record | `id` | `TEXT PRIMARY KEY NOT NULL` | Dibuat library |
| Payload | `payload` | `BLOB NOT NULL` | Byte mentah; JSON/text dikodekan UTF-8 |
| Format payload | `content_type` | `TEXT NOT NULL` | MIME type atau format yang divalidasi |
| Waktu dibuat | `created_at` | `TEXT NOT NULL` | Timestamp UTC |
| Waktu diubah | `updated_at` | `TEXT NOT NULL` | Timestamp UTC |
| Metadata bertipe text | `meta_<key>` | `TEXT` | `NOT NULL` jika `required` |
| Metadata bertipe integer | `meta_<key>` | `INTEGER` | `NOT NULL` jika `required` |
| Metadata bertipe number | `meta_<key>` | `REAL` | `NOT NULL` jika `required` |
| Metadata bertipe boolean | `meta_<key>` | `BOOLEAN` | Nilai `0`/`1`; `NOT NULL` jika `required` |
| Metadata bertipe datetime | `meta_<key>` | `DATETIME` | Epoch milliseconds UTC |

Kolom tetap `id`, `payload`, `content_type`, `created_at`, dan `updated_at`
dicadangkan. Nama metadata menjadi `meta_` + key, misalnya `score` menjadi
`meta_score`. Field metadata MVP berupa nilai skalar tunggal; array/multi-value
belum didukung sebagai field yang dapat dicari.

### Tipe dan validasi metadata

- `text` disimpan sebagai `TEXT`.
- `integer` disimpan sebagai `INTEGER`.
- `number` disimpan sebagai `REAL`.
- `boolean` dideklarasikan `BOOLEAN`, disimpan sebagai `0`/`1`, dan memakai
  constraint `CHECK (kolom IN (0, 1))`.
- `datetime` disimpan sebagai epoch milliseconds UTC agar perbandingan dan sort
  numerik konsisten; kolom dideklarasikan `DATETIME` agar tipenya dapat dibaca
  kembali dari schema SQLite.
- Kolom metadata nullable kecuali field didefinisikan `required`.
- Service memvalidasi tipe input, field yang dikenal, dan nilai required sebelum
  menjalankan query. Constraint SQLite menjadi lapisan integritas tambahan.

## 6. Indeks dan pencarian

Indeks dibuat pada tabel koleksi itu sendiri untuk setiap metadata field yang
ditandai `indexed`. Field terindeks dapat dipakai untuk filter dan sort. Ini
indeks per kolom metadata, bukan indeks generik pada tabel nilai bersama.

Contoh query untuk koleksi di atas:

```sql
SELECT id, payload, content_type, created_at, updated_at,
       meta_external_id, meta_score, meta_updated_on
FROM "customer-records"
WHERE meta_score >= ?
  AND meta_external_id LIKE ?
ORDER BY meta_updated_on DESC, id
LIMIT ?;
```

Nilai filter diparameterisasi dan digabungkan dengan semantik AND pada MVP. Nama
tabel dan kolom harus lolos validasi
identifier dan schema introspection; jangan menerima identifier SQL mentah dari
pemanggil. Library mengembalikan metadata sebagai map Go dengan key aslinya,
bukan mengekspos nama kolom `meta_` sebagai kontrak publik.

Search dan sort hanya menerima field yang mempunyai indeks. Operator yang
diizinkan ditentukan library; MVP dapat menyediakan equality/range untuk tipe
numerik/waktu dan equality/prefix untuk teks. Prefix harus meng-escape wildcard
`%` dan `_` bila dianggap karakter literal. Semantik case-sensitive untuk teks
harus ditentukan konsisten pada query dan indeks. `Limit`, jumlah filter, dan
cursor juga divalidasi library.

`IndexSpec` mendukung indeks gabungan dan unique index untuk invariant yang
diperlukan aplikasi. Foreign key, check constraint domain, serta cascade delete
tidak dipertahankan sebagai relasi SQLite; validasi tersebut dipindahkan ke
service/repository dan transaksi document-store.

`Tx` menyediakan operasi `Get`, `BatchGet`, `Insert`, `Update`,
`FindOneAndUpdate`, `Delete`, `DeleteMany`, dan `Search` yang sama, tetapi
seluruhnya memakai satu transaksi SQLite. Callback yang mengembalikan error
menyebabkan rollback; jika sukses, library commit. DDL perubahan skema
dijalankan sebagai operasi schema terpisah, bukan di tengah transaksi dokumen.

`FindOneAndUpdate` dan update operator (`Set`/`Unset`/`Increment`) diperlukan
untuk mempertahankan operasi atomik seperti claim job, consume OTP, dan counter
retry. Operasi itu tidak boleh ditulis sebagai read di repository lalu update
terpisah tanpa transaksi/conditional update. Nilai increment divalidasi terhadap
tipe field dan dikonversi ke representasi SQLite-nya.

Full-text search payload tidak termasuk MVP. SQLite FTS5 memerlukan objek indeks
tambahan di luar satu tabel data koleksi; jika kebutuhan ini muncul, perlu
keputusan terpisah apakah indeks internal tersebut diperbolehkan.

## 7. Pembuatan, update, dan perubahan definisi

### Membuat koleksi

Dalam satu transaksi, framework:

1. Memvalidasi nama koleksi, daftar field, key unik, tipe, dan aturan pencarian.
2. Memastikan nama koleksi belum dipakai objek lain di `sqlite_schema`.
3. Membuat satu tabel data yang namanya sama persis dengan nama koleksi, berisi
   kolom tetap serta kolom metadata.
4. Membuat indeks untuk field yang ditandai `Indexed`.

Jika salah satu langkah gagal, transaksi DDL dibatalkan. Tabel itu sendiri
menjadi satu-satunya sumber skema koleksi; tidak ada registry yang perlu
disinkronkan.

### Membuat dan memperbarui record

Create/update adalah `INSERT` atau `UPDATE` pada tabel milik koleksi tersebut.
Payload, metadata, serta `updated_at` tersimpan dalam satu row dan satu operasi
SQL. Pada `PATCH`, field yang tidak dikirim tidak berubah; `null` menghapus nilai
field opsional dan ditolak untuk field required.

### Menambah atau mengubah field

- Menambahkan metadata `DEF` membuat kolom baru, misalnya
  `ALTER TABLE "customer-records" ADD COLUMN meta_def TEXT`. Record lama
  mendapat nilai `NULL`; record berikutnya dapat mengisi field itu. `AddField`
  pada MVP hanya menerima field opsional untuk koleksi yang sudah ada record.
  Field baru yang harus `required` membutuhkan migrasi eksplisit yang menentukan
  nilai default/backfill dan membangun ulang tabel dengan kolom `NOT NULL`.
- Rename metadata `ABC` menjadi `DEF` adalah perubahan skema nyata:
  `meta_abc` menjadi `meta_def`. Operasi rename eksplisit mempertahankan nilai
  yang sudah tersimpan:
  `ALTER TABLE "customer-records" RENAME COLUMN meta_abc TO meta_def`. Schema
  builder menggunakan rename kolom bila didukung atau rebuild tabel dengan copy
  data; indeks field ikut dipertahankan/dibuat ulang.
- Menghapus metadata `ABC` menghapus kolom `meta_abc` beserta nilainya.
  Penghapusan harus eksplisit dan destruktif; lakukan rebuild tabel bila
  diperlukan agar kompatibel dengan versi SQLite.
- Mengubah tipe field bukan sekadar rename: perlu transformasi nilai dan rebuild
  tabel. Bukan operasi MVP tanpa migrasi/transformasi yang eksplisit.
- Mengubah field optional menjadi required pada tabel berisi record juga
  memerlukan backfill lalu rebuild/pengetatan constraint. Menambah atau
  menghapus indeks tidak mengubah data kolom.
- Mengubah status `Indexed` menambah atau menghapus indeks untuk kolom itu;
  nilai metadata tidak berubah.
- Perubahan `Required` setelah field dibuat bukan operasi MVP; lakukan sebagai
  migrasi eksplisit yang menentukan nilai untuk record yang sudah ada.
- Nama koleksi juga menjadi nama tabel, sehingga rename koleksi mengharuskan
  `ALTER TABLE ... RENAME TO ...`.
  Rename koleksi tidak termasuk operasi MVP.

Perubahan ini memang mengubah struktur **tabel koleksi tersebut**, tetapi tidak
mengubah struct Go atau skema tabel fitur lain dan tidak memerlukan rilis kode
baru untuk setiap koleksi.

## 8. Library Go untuk repository

Tempat yang diusulkan: package bersama `internal/framework/collectionstore`,
dengan file implementasi awal bernama `collection.go` (singular). Package ini
menggunakan `*sql.DB`, tidak bergantung pada router, HTTP request/response, JSON
API, atau autentikasi transport. Repository/domain service memutuskan kapan
koleksi digunakan dan nama koleksi apa yang boleh diakses.

### Tipe publik usulan

```go
import "time"

type FieldType string

const (
    FieldText     FieldType = "text"
    FieldInteger  FieldType = "integer"
    FieldNumber   FieldType = "number"
    FieldBoolean  FieldType = "boolean"
    FieldDatetime FieldType = "datetime"
)

type Field struct {
    Key      string
    Type     FieldType
    Required bool
    Indexed  bool
}

type IndexSpec struct {
    Fields []string
    Unique bool
}

type CollectionSpec struct {
    Name    string
    Fields  []Field
    Indexes []IndexSpec
}

type Collection struct {
    Name    string
    Fields  []Field
    Indexes []IndexSpec
}

type Document struct {
    ID          string
    Payload     []byte
    ContentType string
    Metadata    map[string]any
}

type Record struct {
    ID          string
    Payload     []byte
    ContentType string
    Metadata    map[string]any
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type DocumentPatch struct {
    Payload     *[]byte
    ContentType *string
    Metadata    map[string]any
}

type UpdateOps struct {
    Set       map[string]any
    Unset     []string
    Increment map[string]any
}

type Operator string

const (
    OpEqual    Operator = "eq"
    OpNotEqual Operator = "ne"
    OpLess     Operator = "lt"
    OpLessEq   Operator = "lte"
    OpGreater  Operator = "gt"
    OpGreaterEq Operator = "gte"
    OpPrefix   Operator = "prefix"
)

type Filter struct {
    Field string
    Op    Operator
    Value any
}

type SearchOptions struct {
    Filters []Filter
    SortBy  string
    Desc    bool
    Limit   int
    Cursor  string
}

type SearchResult struct {
    Documents []Record
    NextCursor string
}
```

`Field.Indexed` meminta indeks satu-kolom biasa. `IndexSpec` mendefinisikan
indeks gabungan dan/atau unique index. Unique index dengan nilai metadata `NULL`
mengizinkan beberapa dokumen tanpa nilai; nilai kosong yang secara domain berarti
tidak ada harus dinormalisasi menjadi `NULL` oleh repository.

`Metadata` map key harus sesuai dengan definisi koleksi. Value Go yang diterima
ditentukan oleh tipe field: `string`, integer Go, `float64`, `bool`, atau
`time.Time`. Library memvalidasi type/value sebelum SQL. JSON payload dibuat
pemanggil dengan `json.Marshal` lalu diberikan sebagai byte; teks atau biner
diberikan langsung melalui `Payload`.

Pada `DocumentPatch`, pointer nil berarti payload/content type tidak diubah;
pointer ke byte slice kosong berarti payload dikosongkan. Key metadata yang
tidak disertakan tidak berubah, sedangkan key yang disertakan menggantikan nilai
field. Nilai `nil` pada metadata menghapus field opsional dan ditolak untuk
field required.

### Operasi library usulan

```go
import (
    "context"
    "database/sql"
)

type Store struct { /* database and schema builder */ }
type Tx struct { /* transaction-scoped document operations */ }

func New(db *sql.DB) *Store

func (s *Store) EnsureCollection(
    ctx context.Context, spec CollectionSpec,
) (*Collection, error)
func (s *Store) CreateCollection(
    ctx context.Context, spec CollectionSpec,
) (*Collection, error)
func (s *Store) CollectionSchema(
    ctx context.Context, collectionName string,
) (*Collection, error)
func (s *Store) DropCollection(ctx context.Context, collectionName string) error
func (s *Store) AddField(
    ctx context.Context, collectionName string, field Field,
) error
func (s *Store) RenameField(
    ctx context.Context, collectionName, oldKey, newKey string,
) error
func (s *Store) DropField(
    ctx context.Context, collectionName, key string,
) error
func (s *Store) SetFieldIndexed(
    ctx context.Context, collectionName, key string, indexed bool,
) error

func (s *Store) Insert(
    ctx context.Context, collectionName string, doc Document,
) (string, error)
func (s *Store) Get(
    ctx context.Context, collectionName, documentID string,
) (*Record, error)
func (s *Store) BatchGet(
    ctx context.Context, collectionName string, documentIDs []string,
) ([]Record, error)
func (s *Store) Update(
    ctx context.Context, collectionName, documentID string, patch DocumentPatch,
) error
func (s *Store) FindOneAndUpdate(
    ctx context.Context, collectionName string, options SearchOptions, update UpdateOps,
) (*Record, error)
func (s *Store) Delete(
    ctx context.Context, collectionName, documentID string,
) error
func (s *Store) DeleteMany(
    ctx context.Context, collectionName string, filters []Filter,
) (int64, error)
func (s *Store) Search(
    ctx context.Context, collectionName string, options SearchOptions,
) (SearchResult, error)
func (s *Store) WithTransaction(
    ctx context.Context, fn func(tx *Tx) error,
) error
```

Signature ini adalah kontrak usulan, bukan implementasi yang sudah ada.
`EnsureCollection` idempoten untuk setup modul: membuat tabel bila belum ada,
atau memvalidasi bahwa tabel yang ada sesuai spec. Schema drift dilaporkan
sebagai error; perubahan dilakukan lewat operasi schema eksplisit, bukan
auto-alter diam-diam.
`CollectionSchema` membaca nama dan definisi field langsung dari tabel SQLite.
Jika `Document.ID` kosong, `Insert` membuat ID; hasil operasi mengembalikan ID
tersebut.
Library mengembalikan error eksplisit untuk koleksi/record yang tidak ditemukan,
field tak dikenal, tipe tidak cocok, dan operator yang tidak diizinkan.
`WithTransaction` memberi callback `Tx` yang menyediakan `Get`, `BatchGet`,
`Insert`, `Update`, `FindOneAndUpdate`, `Delete`, `DeleteMany`, dan `Search`
pada koneksi transaksi yang sama. Error me-rollback seluruh perubahan; sukses
me-commit. Operasi DDL koleksi berjalan terpisah dari transaksi dokumen.

### Contoh pemakaian dari repository

```go
import (
    "context"
    "time"

    "github.com/gatralaya/framework/internal/framework/collectionstore"
)

type ImportRepository struct {
    collections *collectionstore.Store
}

func (r *ImportRepository) SaveCustomer(
    ctx context.Context, payload []byte,
) (string, error) {
    return r.collections.Insert(ctx, "customer-records", collectionstore.Document{
        Payload:     payload,
        ContentType: "application/json",
        Metadata: map[string]any{
            "external_id": "cust-42",
            "score":       8.5,
            "updated_on":  time.Now().UTC(),
        },
    })
}
```

Repository memegang nama koleksi yang digunakannya dan menerima `Store` untuk
database yang benar. Pemisahan database mengisolasi data antar-tenant, tetapi
tidak menggantikan pemeriksaan hak akses antar-user di dalam tenant. Library
tidak mengimplementasikan autentikasi atau authorization policy.

`CreateCollection` membuat tabel dan indeks secara atomik. Operasi record
menggunakan query berparameter pada tabel yang diminta. `WithTransaction`
menangani operasi atomik yang melibatkan beberapa dokumen/koleksi dalam file
database yang sama. Operasi lintas database kontrol dan tenant memerlukan
koordinasi di level aplikasi (mis. proses idempoten/compensating action), bukan
transaksi SQLite lintas-file.

## 9. Keamanan dan integritas

- Library tidak mengelola owner atau authorization. Repository membatasi nama
  koleksi yang boleh dipakai dan memilih database tenant dari identitas tenant
  tepercaya. Path file harus diturunkan dari ID tenant internal yang stabil;
  jangan menerima path database dari pengguna atau membentuk path dari
  nama/email.
- Setiap file database tenant harus memiliki permission filesystem yang sesuai.
  File database, file WAL, dan file journal terkait harus diperlakukan sebagai
  satu unit data saat backup, pemindahan, dan pemulihan.
- Nama koleksi dibatasi ke pola `[a-z][a-z0-9_-]{0,62}` dan digunakan persis
  sebagai nama tabel. Tolak prefix `sqlite_`, nama internal, serta nama yang
  sudah ada pada `sqlite_schema` (termasuk tabel dan view aplikasi).
- Validasi field key dengan aturan ASCII seperti
  `[a-z][a-z0-9_]{0,62}`; batasi jumlah field koleksi (usulan MVP: 100).
- Quote identifier yang sudah divalidasi (mis. `"customer-records"`) dengan
  helper schema builder. Jangan menggabungkan nama mentah ke SQL. Parameter SQL
  biasa tetap digunakan untuk semua nilai.
- Terapkan batas payload dan jumlah filter/limit di library; pemanggil boleh
  menerapkan batas yang lebih ketat. Batas payload usulan MVP: 1 MiB.
- `DropCollection` menghapus tabel koleksi dan seluruh record-nya; pemanggil
  bertanggung jawab memastikan operasi itu diizinkan.

## 10. Batasan dan trade-off

- Menambah field berarti menjalankan DDL pada tabel tersebut; banyak perubahan
  skema dapat menimbulkan lock dan biaya migrasi.
- Tiap field `Indexed` menambah indeks dan biaya tulis/penyimpanan.
  Jangan membuat indeks untuk semua metadata secara otomatis.
- Pencarian metadata menggunakan indeks SQLite pada kolom koleksi; library tidak
  perlu menduplikasi indeks tersebut ke cache Go. Cache hasil `Search` bisa
  dipertimbangkan untuk query metadata yang berulang, tetapi bukan bagian MVP
  sebelum benchmark menunjukkan manfaat.
- Cache bersifat volatile dan hanya turunan dari data; SQLite tetap satu-satunya
  sumber kebenaran. Cache boleh hilang saat restart dan dibangun ulang saat
  dibutuhkan. Jangan menulis cache sebagai bagian dari persistensi dokumen.
- Jika cache hasil pencarian ditambahkan, batasi memorinya. Mutasi dan transaksi
  tetap commit ke SQLite terlebih dahulu; hasil cache untuk koleksi terkait
  harus dibuat tidak berlaku sebelum operasi mutasi dinyatakan berhasil kepada
  pemanggil. Operasi baca di dalam transaksi melewati cache. Implementasi harus
  menyinkronkan pembacaan cache dengan commit/invalidation agar pembaca lokal
  tidak melihat hasil lama setelah commit.
- Cache proses lokal tidak konsisten terhadap penulis dari proses lain atau SQL
  langsung tanpa mekanisme invalidasi bersama. Dalam kondisi tersebut, matikan
  cache hasil atau gunakan mekanisme koordinasi lintas proses yang eksplisit.
- SQLite tetap memiliki karakteristik konkurensi penulis yang sama dengan
  database aplikasi sekarang di dalam setiap file. Database tenant yang
  berbeda dapat menerima penulisan secara independen; database kontrol bersama
  tetap menjadi titik kontensi untuk operasi autentikasi dan pekerjaan global.
- Event-driven mengurangi pekerjaan sinkron pada request hanya jika pemanggil
  menerima eventual consistency; mekanisme ini tidak menghilangkan batas
  single-writer SQLite pada database kontrol. Retry, backlog, urutan event, dan
  pemulihan proyeksi harus dioperasikan serta dipantau.
- Satu file per tenant menambah jumlah file, koneksi, dan operasi backup/migrasi.
  Resolver perlu membatasi koneksi database yang terbuka, menggunakan storage
  persisten lokal yang sesuai untuk SQLite/WAL, serta menyediakan backup/restore
  per tenant. Jangan membuka seluruh database tenant sekaligus tanpa batas.
- Tidak ada FK antar-koleksi berarti service harus memeriksa referensi dan
  menjalankan cascade sendiri. Operasi yang mengubah beberapa dokumen dan harus
  konsisten memakai transaksi.
- SQLite tetap engine relasional di bawahnya. Yang berubah adalah model dan
  kontrak akses aplikasi menjadi document store, bukan file/database engine.
- BLOB besar lebih cocok disimpan di object storage dengan referensi di payload.
- Field multi-value tidak menjadi kolom skalar yang dapat diindeks dengan
  semantik yang jelas. Jika diperlukan, tentukan desain terpisah karena tabel
  nilai pendamping berarti bukan lagi satu tabel fisik per koleksi.

## 11. Mengganti tabel aplikasi yang ada

Targetnya adalah tabel aplikasi yang dikelola repository Go menjadi collection
document store. Database kontrol menampung identitas/autentikasi dan data
lintas-tenant; data workspace disimpan pada database tenant. Nama tabel lama
dapat dipertahankan sebagai nama koleksi dalam database tempat data tersebut
berada.

| Database | Tabel saat ini | Identitas dokumen | Metadata/index penting yang perlu dipertahankan |
|---|---|---|---|
| Kontrol | `users` | `id` | Unique index pada `email_norm` agar lookup/keunikan case-insensitive tetap konsisten |
| Kontrol | `auth_otps` | `email` | `expires_at` untuk pembersihan/validitas kode |
| Tenant | `workspaces` | `id` | `created_by_id`, `type` |
| Tenant | `workspace_members` | Encoding stabil `(workspace_id, user_id)` | Unique gabungan workspace/user; index user/workspace |
| Tenant | `workspace_invitations` | `id` | Index workspace/status/email dan `token_hash` |
| Tenant | `tasks` | `id` | Index workspace/status/position, workspace/archive, dan assignee |
| Tenant | `task_groups` | Encoding stabil `(workspace_id, id)` | Unique `(workspace_id, name_norm)`; index workspace/position |
| Tenant | `task_settings` | `workspace_id` | `archive_after_days` |
| Kontrol | `jobs` | `id` | Index status/run_at; unique `dedupe_key` dengan nilai kosong dinormalisasi sebagai tidak ada |
| Kontrol | `schedules` | `name` | `last_run_at` |

`jobs` dan `schedules` bersifat global dan ditempatkan di database kontrol.
Job yang menargetkan tenant harus membawa `tenant_id` sebagai metadata agar
worker dapat membuka database tenant yang benar.

ID user pada dokumen tenant merujuk ke identitas global di database kontrol.
Task yang ditugaskan ke user dalam tenant yang sama dapat dicari melalui
metadata `assignee_id` pada koleksi `tasks`. Jika assignment lintas-tenant
didukung, task tetap canonical di database tenant pemiliknya; Pub/Sub dapat
memelihara collection proyeksi seperti `user_task_assignments` di database
kontrol agar daftar task user tidak perlu scan semua database. Hasil proyeksi
bersifat eventual dan akses ke task tetap harus diotorisasi terhadap tenant
pemilik. Cakupan assignment lintas-tenant harus diputuskan sebelum fitur itu
diimplementasikan.

Semua field tetap menjadi bagian dari dokumen. Field yang sering difilter,
diurutkan, atau harus unik diproyeksikan ke metadata kolom berindeks; konten
lainnya disimpan pada payload. Repository memetakan payload + metadata kembali
ke model domain.

Unique index tunggal/gabungan dipakai untuk invariant unik yang masih diperlukan.
Constraint `CHECK`, foreign key, dan cascade SQL diganti validasi pada
domain/service. Relasi disimpan sebagai ID/reference; operasi yang sebelumnya
memakai JOIN menggunakan `Get`/`BatchGet` dan bila perlu denormalisasi terbatas.
Operasi multi-dokumen yang harus konsisten memakai `WithTransaction`.
Normalisasi seperti `email_norm` dan `name_norm` dihitung serta ditulis bersama
field tampilan dalam satu operasi dokumen. Untuk `jobs.dedupe_key`, nilai kosong
disimpan sebagai `NULL` agar unique index mengizinkan banyak job tanpa dedupe key.

### Integrasi dan urutan migrasi

Aplikasi mengelola koneksi database kontrol dan resolver database tenant.
Module setup memanggil `EnsureCollection` pada database yang sesuai dengan
spec koleksinya. Tidak ada registry koleksi global; operasi SQL tetap internal
pada library dan tidak ada route atau handler HTTP untuk koleksi.

Contoh konseptual inisialisasi:

```go
controlStore := collectionstore.New(controlDB)
tenantStore := collectionstore.New(tenantDB)
repo := NewWorkspaceRepository(tenantStore, controlStore)
```

Migrasi bukan sekadar mengganti `RunMigrations`: aplikasi perlu mempartisi data
lama ke database kontrol dan database per tenant, serta menyediakan resolver
database tenant yang aman.

1. Implementasikan API document store dan tesnya: CRUD, query, unique/composite
   indexes, introspection schema, `BatchGet`, transaksi, dan perubahan metadata.
2. Tetapkan identitas tenant yang stabil, pemetaan pengguna ke tenant, lokasi
   database tenant, serta aturan siklus hidup (buat, backup, restore, hapus).
3. Tulis definisi koleksi dan pemetaan field/index untuk database kontrol dan
   database tenant. Tentukan bagaimana versi skema tiap file dilacak tanpa
   registry koleksi global.
4. Ubah repository/service agar memilih database yang tepat dan memvalidasi
   reference serta hak akses lintas koleksi. Operasi lintas database harus
   idempoten dan punya strategi pemulihan karena tidak ada transaksi lintas-file.
5. Jalankan converter offline dari backup: `users`/`auth_otps` ke database
   kontrol, lalu data bisnis ke file database tenant masing-masing. Aturan
   pemetaan workspace dan anggota ke tenant harus eksplisit. Untuk tabel
   ber-primary-key gabungan, gunakan encoding deterministik yang tidak ambigu.
6. Validasi jumlah dokumen per tenant, ID, unique invariants, references,
   isolasi antar-tenant, dan hasil query utama. Sediakan backup dan prosedur
   rollback untuk database kontrol maupun setiap database tenant.
7. Cutover ke topology baru setelah validasi; jangan mencampur repository lama
   dengan repository baru pada file yang sama.
8. Jalankan tes integrasi lintas auth, workspaces, tasks, jobs, dan scheduler,
   termasuk tes isolasi tenant dan pemulihan database, kemudian quality gate.

## 12. Rekomendasi keputusan MVP

Untuk menjaga implementasi sederhana dan operasi tulis tetap efisien, rekomendasi
awal untuk MVP adalah:

- Metadata yang dapat dicari hanya scalar (`text`, `integer`, `number`,
  `boolean`, atau `datetime`). Payload JSON tetap boleh berisi array dan object,
  tetapi elemen di dalamnya belum dapat dicari sebagai metadata. Mengindeks
  array secara efisien memerlukan strategi tambahan yang belum cocok dengan
  batas satu tabel per koleksi.
- Tunda full-text search payload. FTS5 memerlukan virtual table dan tabel
  pendukung/indeks tambahan, serta biaya penyimpanan dan penulisan; ini
  menyimpang dari target satu tabel fisik per koleksi. MVP menyediakan pencarian
  terstruktur melalui metadata terindeks saja.
- Pertahankan batas maksimum 100 field metadata dan payload 1 MiB per dokumen
  sebagai guardrail awal, bukan target penggunaan. Jangan mengindeks semua
  metadata: buat indeks hanya untuk field yang benar-benar dipakai pada pola
  filter, sort, atau uniqueness. Payload lebih besar sebaiknya disimpan di
  object storage dan direferensikan dari dokumen.
- Metadata pencarian harus dipasok secara eksplisit oleh repository, bukan
  diekstrak otomatis oleh library dari payload JSON. Repository boleh
  membentuk payload dan metadata dari model domain yang sama, lalu mengirim
  keduanya dalam satu operasi agar nilainya konsisten. Cara ini tetap berlaku
  untuk payload teks/biner dan menghindari perilaku parsing tersembunyi.
- Jangan aktifkan cache hasil pencarian pada MVP. Indeks SQLite menjadi jalur
  utama pencarian metadata; tambahkan cache hasil `Search` yang bounded hanya
  jika benchmark menunjukkan query metadata berulang merupakan bottleneck dan
  tersedia invalidasi yang menjaga konsistensi.
- Cache, jika kelak ditambahkan, tidak mengubah jaminan persistensi atau
  atomicity: dokumen dan metadata disimpan dalam satu baris SQLite, dan operasi
  multi-dokumen memakai transaksi. Cache hanya boleh diterbitkan/diperbarui
  setelah commit; rollback tidak boleh meninggalkan hasil cache dari perubahan
  yang gagal.

Tinjau kembali batas ukuran dan kebutuhan array/FTS berdasarkan pola query serta
ukuran data nyata sebelum memperluas MVP.

## 13. Kesimpulan

Model ini memenuhi pemetaan satu koleksi ke satu tabel data SQLite yang nyata.
Field metadata menjadi kolom pada tabel tersebut dan indeks pencarian dibuat
langsung di sana. Payload tetap fleksibel dalam kolom BLOB. Nama koleksi menjadi
nama tabel secara persis dan skema tabel itu sendiri menyimpan definisi field.
Perubahan definisi koleksi mengubah tabelnya melalui DDL runtime, tanpa registry
koleksi global, model Go khusus, atau perubahan pada tabel fitur lain. Data
autentikasi berada di database kontrol bersama; data bisnis berada pada satu
file SQLite per tenant, yang dapat berisi banyak koleksi.
