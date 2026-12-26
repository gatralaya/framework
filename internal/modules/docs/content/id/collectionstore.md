---
title: Penyimpanan koleksi SQLite
description: Cara kerja document store internal Gatra Framework di atas SQLite.
section: Panduan
order: 10
---

## Ringkasan

`internal/framework/collectionstore` adalah lapisan penyimpanan dokumen internal
Gatra Framework. Package ini memetakan sebuah koleksi ke tabel SQLite dan menyediakan
operasi schema, CRUD, pencarian metadata, serta transaksi. Ini adalah detail
implementasi internal, bukan API publik yang stabil untuk aplikasi di luar repo.

`Store` terikat pada satu koneksi `*sql.DB` yang diberikan pemanggil:

```go
store := collectionstore.New(db)
```

`collectionstore` tidak memilih file database dan tidak menerapkan isolasi
tenant atau otorisasi baris. Batas database ditentukan oleh pemanggil. Misalnya,
runtime Gatra Framework dapat memberikan database kontrol untuk koleksi global atau
database SQLite pengguna dari `TenantDatabaseResolver` untuk data tenant.

## Model penyimpanan

Setiap koleksi adalah satu tabel dengan kolom inti berikut:

| Kolom | Isi |
| --- | --- |
| `id` | Primary key dokumen; dibuat sebagai ULID bila tidak diberikan. |
| `payload` | Konten opaque dalam bentuk BLOB, maksimal 1 MiB. |
| `content_type` | Content type payload; wajib diisi saat insert. |
| `created_at`, `updated_at` | Timestamp UTC dalam format RFC3339Nano. |
| `meta_<key>` | Kolom metadata bertipe SQLite sesuai definisi schema. |

Metadata bukan JSON bebas: setiap field dideklarasikan di `CollectionSpec`.
Tipe yang tersedia dipetakan ke tipe kolom dan nilai Go berikut:

| `FieldType` | Nilai Go | Tipe SQLite |
| --- | --- | --- |
| `FieldText` | `string` | `TEXT` |
| `FieldInteger` | integer yang muat dalam `int64` | `INTEGER` |
| `FieldNumber` | `float32` atau `float64` | `REAL` |
| `FieldBoolean` | `bool` | `BOOLEAN`, dibatasi ke nilai `0` atau `1` |
| `FieldDatetime` | `time.Time` | `DATETIME`, disimpan sebagai milidetik Unix |

Nilai `datetime` dikembalikan sebagai waktu UTC. Field wajib menjadi
`NOT NULL`; kolom boolean juga memiliki batasan nilai `0` atau `1`. Timestamp
inti `created_at` dan `updated_at` memakai string RFC3339Nano.

## Membuat dan mengubah schema

`CollectionSpec` mendefinisikan nama koleksi, metadata, dan indeks:

```go
spec := collectionstore.CollectionSpec{
    Name: "customer_records",
    Fields: []collectionstore.Field{
        {Key: "email", Type: collectionstore.FieldText, Required: true, Indexed: true},
        {Key: "score", Type: collectionstore.FieldNumber, Indexed: true},
    },
    Indexes: []collectionstore.IndexSpec{
        {Fields: []string{"email", "score"}, Unique: true},
    },
}
```

Nama koleksi harus cocok dengan pola `^[a-z][a-z0-9_-]{0,62}$` dan tidak boleh
diawali `sqlite_`; key field cocok dengan `^[a-z][a-z0-9_]{0,62}$`. Schema
mendukung maksimal 100 field. `CreateCollection` membuat tabel dan indeks dalam
satu transaksi. `EnsureCollection` membuatnya bila belum ada; jika sudah ada,
definisi field—termasuk tipe, kewajiban, dan status indeks kolom—harus cocok.
Ia tidak otomatis menerapkan perubahan schema yang berbeda dan tidak
membandingkan definisi `Indexes` gabungan, termasuk perubahan aturan unik.
Perubahan indeks gabungan harus diperlakukan sebagai migrasi schema eksplisit.
Informasi schema yang ada dibaca dari metadata SQLite melalui `PRAGMA`; field
yang muncul pada indeks gabungan dapat terbaca sebagai `Indexed: true`, sehingga
`Field.Indexed` pada spec perlu sesuai meskipun field itu sudah tercantum di
`Indexes`.

Untuk perubahan eksplisit tersedia `AddField`, `RenameField`, `DropField`, dan
`SetFieldIndexed`. Field baru harus optional; penambahan field boolean tidak
didukung oleh `AddField` karena memerlukan rebuild tabel. `DropField` dan
`DropCollection` menghapus data terkait, jadi gunakan dengan hati-hati.

## Dokumen dan operasi

`Document` memisahkan payload dari metadata terstruktur. Jika `ID` kosong,
`Insert` membuat ULID. Metadata yang tidak dikenal, tipe nilai yang tidak cocok,
field wajib yang hilang, atau payload di atas 1 MiB ditolak.

Operasi utama `Store` meliputi:

- `Insert`, `Get`, dan `BatchGet`
- `Update` dengan `DocumentPatch` untuk payload, content type, atau metadata
- `Delete` dan `DeleteMany`
- `Search` untuk filter dan pagination
- `WithTransaction` untuk menjalankan operasi melalui `*Tx`
- `FindOneAndUpdate` untuk mencari dan memperbarui satu dokumen secara atomik

`WithTransaction` melakukan commit bila callback berhasil dan rollback bila
callback mengembalikan error. `DeleteMany` tanpa filter menghapus semua dokumen
dalam koleksi; `DropCollection` menghapus tabel sekaligus seluruh isinya.
`FindOneAndUpdate` menerima `UpdateOps` untuk menyetel (`Set`), mengosongkan
field optional (`Unset`), atau menambah nilai numerik (`Increment`) pada dokumen
yang ditemukan.

## Pencarian dan indeks

Filter pencarian digabungkan dengan `AND`. Operator yang tersedia adalah `eq`,
`ne`, `lt`, `lte`, `gt`, `gte`, dan `prefix`; `prefix` hanya berlaku untuk
field teks. Field yang dipakai untuk filter atau pengurutan harus berindeks.
Ada batas maksimal 20 filter dalam satu pencarian.

`SearchOptions.Limit` default-nya 100 dan tidak boleh lebih dari 100. `SortBy`
default ke `id`; pengurutan field metadata memerlukan indeks. Hasil
mengembalikan `NextCursor`, yaitu offset numerik berbentuk string yang dapat
dikirim kembali sebagai `Cursor` untuk halaman berikutnya. Pagination ini
berbasis offset, bukan snapshot; perubahan data di antara request dapat
menggeser hasil halaman.

`Field.Indexed` membuat indeks satu kolom. `IndexSpec` dapat membuat indeks
gabungan, termasuk indeks unik untuk menjaga kombinasi nilai tetap unik.

## Enkripsi payload

`collectionstore` dapat mengenkripsi hanya kolom `payload` secara transparan. Metadata (`meta_*`) tetap plaintext dan tetap dapat dicari, diurutkan, serta diindeks.

Aktifkan per koleksi melalui `CollectionSpec`:

```go
spec := collectionstore.CollectionSpec{
    Name:      "customer_records",
    Encrypted: true, // alias: EncryptPayload, EncryptedPayload, PayloadEncrypted, EncryptPayloads
    Fields:    []collectionstore.Field{{Key: "email", Type: collectionstore.FieldText}},
}
```

Kunci dapat ditetapkan di level Store:

```go
store := collectionstore.New(db, []byte("kunci-store"))
// atau
store := collectionstore.New(db, collectionstore.WithEncryptionKey([]byte("kunci-store")))
```

Atau per koleksi:

```go
spec := collectionstore.CollectionSpec{
    Name:           "customer_records",
    Encrypted:      true,
    EncryptionKey:  []byte("kunci-koleksi-ini"),
}
```

Operasi `Insert`, `Get`, `BatchGet`, `Update`, `Search`, dan transaksi mendekripsi/ mengenkripsi payload otomatis. Jika koleksi terenkripsi tetapi kunci tidak tersedia, operasi tulis mengembalikan `ErrEncryptionKeyMissing`. Jika kunci salah, operasi baca/mutasi mengembalikan `ErrPayloadDecryption`.

## Enkripsi pada database per user

Pada database per user, `TenantDatabaseResolver` dapat menyediakan `TenantHandle.Store` yang memakai kunci unik pengguna. Tetapkan environment variable `GATRA_USER_DB_MASTER_KEY` berisi 32 byte (base64). Jika variabel ini ada, resolver membuat kunci per pengguna, menyimpannya terenkripsi di database kontrol, dan memakai kunci itu untuk `collectionstore.Store` pengguna. Jika variabel tidak ada, database pengguna tetap dibuka tanpa enkripsi. Jika variabel ada tetapi tidak valid, `Open` mengembalikan error.

Hanya payload yang dienkripsi. Metadata tetap plaintext agar filter dan indeks tetap bekerja.

Rotasi master key didukung melalui perintah operator `scripts/rotate-master-key.sh` (binary `cmd/rotate-master-key`). Perintah ini re-wrap semua key per user di database kontrol secara atomik; key per user dan payload tidak berubah. Lihat `docs/specs/master-key-rotation/spec.md`.

Rotasi key per user didukung melalui `scripts/rotate-user-key.sh` (binary `cmd/rotate-user-key`). Perintah ini membuat key per user baru dan mengenkripsi ulang semua payload koleksi pada database pengguna itu, lalu memperbarui key terbungkus di database kontrol. Lihat `docs/specs/user-key-rotation/spec.md`.

Langkah aman:

1. Simpan master key lama di tempat aman.
2. Backup database kontrol (`data/app.db`).
3. Stop server (maintenance window).
4. Dry-run: `./scripts/rotate-master-key.sh --control-db data/app.db --dry-run`
5. Jika sukses, rotasi nyata: `./scripts/rotate-master-key.sh --control-db data/app.db` (atau tambahkan `--new-key "<KEY>"`).
6. Catat key baru yang dicetak (jika dihasilkan).
7. Set `GATRA_USER_DB_MASTER_KEY` ke key baru di `.env`, lalu start server.
8. Smoke check: login dan buka data user/workspace.

## Koleksi global dan batas tanggung jawab

`GlobalCollectionSpecs` menyediakan schema koleksi kontrol bawaan:
`users`, `auth_otps`, `jobs`, dan `schedules`. Pemanggil tetap harus menjalankan
`EnsureCollection` pada database yang dipilih. Modul seperti auth, jobs, dan
scheduler memakai store ini untuk membaca atau menyimpan record mereka.

`collectionstore` mengelola struktur dan akses record, bukan aturan bisnis.
Pemanggil tetap bertanggung jawab memilih koneksi database yang benar,
memeriksa kepemilikan dan izin akses, serta memvalidasi arti payload. Untuk
menjalankan tes package:

```bash
go test ./internal/framework/collectionstore/... -count=1
```
