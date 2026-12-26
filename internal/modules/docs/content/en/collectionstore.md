---
title: SQLite collection store
description: How Gatra Framework's internal document store works on top of SQLite.
section: Guides
order: 10
---

## Overview

`internal/framework/collectionstore` is Gatra Framework's internal document-storage
layer. It maps a collection to a SQLite table and provides schema, CRUD,
metadata-search, and transaction operations. This is an internal
implementation detail, not a stable public API for applications outside this
repository.

A `Store` is bound to the `*sql.DB` supplied by its caller:

```go
store := collectionstore.New(db)
```

`collectionstore` does not choose a database file or enforce tenant isolation or
row-level authorization. The caller determines the database boundary. For
example, Gatra Framework's runtime can provide the control database for global
collections or a user's SQLite database from `TenantDatabaseResolver` for
tenant data.

## Storage model

Each collection is a SQLite table with these core columns:

| Column | Contents |
| --- | --- |
| `id` | Document primary key; generated as a ULID when omitted. |
| `payload` | Opaque BLOB content, up to 1 MiB. |
| `content_type` | Payload content type; required on insert. |
| `created_at`, `updated_at` | UTC timestamps in RFC3339Nano format. |
| `meta_<key>` | Typed metadata column declared by the schema. |

Metadata is not arbitrary JSON: each field is declared in a `CollectionSpec`.
The available types map to SQLite column types and Go values as follows:

| `FieldType` | Go value | SQLite type |
| --- | --- | --- |
| `FieldText` | `string` | `TEXT` |
| `FieldInteger` | an integer that fits in `int64` | `INTEGER` |
| `FieldNumber` | `float32` or `float64` | `REAL` |
| `FieldBoolean` | `bool` | `BOOLEAN`, constrained to `0` or `1` |
| `FieldDatetime` | `time.Time` | `DATETIME`, stored as Unix milliseconds |

`datetime` values are returned as UTC times. Required fields become `NOT NULL`;
boolean columns also have a `0` or `1` constraint. The core `created_at` and
`updated_at` timestamps are RFC3339Nano strings.

## Creating and changing schemas

`CollectionSpec` defines the collection name, metadata fields, and indexes:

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

Collection names must match `^[a-z][a-z0-9_-]{0,62}$` and cannot start with
`sqlite_`; field keys must match `^[a-z][a-z0-9_]{0,62}$`. A schema supports up
to 100 fields. `CreateCollection` creates the table and indexes in one
transaction. `EnsureCollection` creates a missing collection; if it already
exists, field definitions—including types, required flags, and single-column
index flags—must match. It does not automatically apply a changed schema and
does not compare composite `Indexes` definitions, including unique constraints.
Treat composite-index changes as explicit schema migrations. Existing schema
information is read from SQLite metadata through `PRAGMA`; fields present in a
composite index may be reported as `Indexed: true`, so the spec's
`Field.Indexed` value must match even when the field is also listed in
`Indexes`.

Explicit schema operations include `AddField`, `RenameField`, `DropField`, and
`SetFieldIndexed`. New fields must be optional; `AddField` does not support
boolean fields because doing so requires rebuilding the table. `DropField` and
`DropCollection` delete associated data, so use them carefully.

## Documents and operations

`Document` keeps the payload separate from structured metadata. If `ID` is
empty, `Insert` generates a ULID. Unknown metadata, mismatched value types,
missing required fields, and payloads larger than 1 MiB are rejected.

The main `Store` operations are:

- `Insert`, `Get`, and `BatchGet`
- `Update` with `DocumentPatch` for payload, content type, or metadata
- `Delete` and `DeleteMany`
- `Search` for filtering and pagination
- `WithTransaction` for operations through `*Tx`
- `FindOneAndUpdate` to search for and update one document atomically

`WithTransaction` commits when its callback succeeds and rolls back when the
callback returns an error. `DeleteMany` with no filters deletes every document
in the collection; `DropCollection` removes the table and all its contents.
`FindOneAndUpdate` accepts `UpdateOps` to set (`Set`), clear optional fields
(`Unset`), or increment numeric values (`Increment`) on the matched document.

## Search and indexes

Search filters are combined with `AND`. Supported operators are `eq`, `ne`,
`lt`, `lte`, `gt`, `gte`, and `prefix`; `prefix` applies only to text fields.
Fields used for filtering or sorting must be indexed. A search accepts at most
20 filters.

`SearchOptions.Limit` defaults to 100 and cannot exceed 100. `SortBy` defaults
to `id`; sorting by a metadata field requires an index. Results include
`NextCursor`, a numeric offset encoded as a string that can be sent back as
`Cursor` for the next page. This is offset-based pagination, not a snapshot;
data changes between requests may shift page results.

`Field.Indexed` creates a single-column index. `IndexSpec` can create composite
indexes, including unique indexes that enforce uniqueness across a combination
of values.

## Payload encryption

`collectionstore` can encrypt only the `payload` column transparently. Metadata (`meta_*`) stays plaintext and remains searchable, sortable, and indexable.

Enable it per collection through `CollectionSpec`:

```go
spec := collectionstore.CollectionSpec{
    Name:      "customer_records",
    Encrypted: true, // aliases: EncryptPayload, EncryptedPayload, PayloadEncrypted, EncryptPayloads
    Fields:    []collectionstore.Field{{Key: "email", Type: collectionstore.FieldText}},
}
```

Set a Store-level key:

```go
store := collectionstore.New(db, []byte("store-key"))
// or
store := collectionstore.New(db, collectionstore.WithEncryptionKey([]byte("store-key")))
```

Or a per-collection key:

```go
spec := collectionstore.CollectionSpec{
    Name:          "customer_records",
    Encrypted:     true,
    EncryptionKey: []byte("collection-key"),
}
```

`Insert`, `Get`, `BatchGet`, `Update`, `Search`, and transactions encrypt and decrypt the payload automatically. If a collection is encrypted but no key is available, write operations return `ErrEncryptionKeyMissing`. If the key is wrong, read and mutation operations return `ErrPayloadDecryption`.

## Encryption for per-user databases

For per-user databases, `TenantDatabaseResolver` can provide `TenantHandle.Store` with a unique key per user. Set the `GATRA_USER_DB_MASTER_KEY` environment variable to 32 bytes (base64). When it is set, the resolver creates a per-user key, stores it encrypted in the control database, and uses it for that user's `collectionstore.Store`. When it is not set, user databases open without encryption. When it is set but invalid, `Open` returns an error.

Only the payload is encrypted. Metadata stays plaintext so filters and indexes keep working.

Master-key rotation is supported through the operator command `scripts/rotate-master-key.sh` (binary `cmd/rotate-master-key`). It re-wraps every per-user key in the control database atomically; per-user keys and payloads do not change. See `docs/specs/master-key-rotation/spec.md`.

Per-user key rotation is supported through `scripts/rotate-user-key.sh` (binary `cmd/rotate-user-key`). It generates a new per-user key and re-encrypts every collection payload in that user's database, then updates the wrapped key in the control database. See `docs/specs/user-key-rotation/spec.md`.

Safe steps:

1. Save the old master key in a safe place.
2. Back up the control database (`data/app.db`).
3. Stop the server (maintenance window).
4. Dry run: `./scripts/rotate-master-key.sh --control-db data/app.db --dry-run`
5. If successful, run for real: `./scripts/rotate-master-key.sh --control-db data/app.db` (or add `--new-key "<KEY>"`).
6. Record the new key printed (if generated).
7. Set `GATRA_USER_DB_MASTER_KEY` to the new key in `.env`, then start the server.
8. Smoke check: log in and open user/workspace data.

## Global collections and responsibilities

`GlobalCollectionSpecs` provides schemas for the built-in control collections:
`users`, `auth_otps`, `jobs`, and `schedules`. Callers still need to run
`EnsureCollection` against the selected database. Modules such as auth, jobs,
and scheduler use this store to read and persist their records.

`collectionstore` manages record structure and access, not business rules.
Callers remain responsible for selecting the correct database connection,
checking ownership and access permissions, and validating the meaning of
payloads. Run the package tests with:

```bash
go test ./internal/framework/collectionstore/... -count=1
```
