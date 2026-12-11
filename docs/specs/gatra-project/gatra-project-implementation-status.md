# Catatan Implementasi Teknis Gatra Project

Dokumen ini mencatat fakta repository dan bukti teknis untuk membantu
implementasi; **dokumen ini bukan checklist dan bukan sumber status kedua**.
Satu-satunya sumber status, kriteria selesai, dan dependensi adalah
[backlog implementasi](./gatra-project-implementation-tasks.md). Jika catatan
teknis ini tidak sesuai kode terbaru, perbarui catatan ini; jika status tugas
berubah, perbarui backlog.

## Snapshot struktur saat ini

- Database tenant per user dikelola oleh `TenantDatabaseResolver`; database
  control dipakai untuk data global/user.
- Tasks menyimpan data melalui collection store. Nama koleksi aktif meliputi
  `task_items`, `task_groups_v2`, `task_settings_v2`, dan `task_comments`.
- Workspaces memakai `workspace_records`, `workspace_memberships`,
  `workspace_invitations_v2`, dan `workspace_refs`.
- Workspace ID memuat owner locator. Handler membuka tenant owner setelah
  memvalidasi owner melalui control DB; operasi domain membaca membership dari
  data kanonis owner. Referensi workspace di tenant member hanya untuk
  discovery.
- Route Tasks dan Workspaces dipasang pada `/{username}`; username dicocokkan
  dengan identitas session. Operasi Tasks memakai `workspace_id` sebagai scope.
- Tasks saat ini menyediakan Board/List/Archive, task groups, assignment,
  `started_at`/`due_date`, subtasks, komentar/reply, retensi arsip, dan
  maintenance terjadwal.
- Skema collection aktif tidak seluruhnya sama dengan schema usulan di
  [rancangan detail](./gatra-project-detail.md). Field jadwal aktif memakai
  `due_date`; schema usulan menggunakan `due_at`.

## Bukti kode dan test

- Database tenant: [tenant_database.go](../../../internal/framework/tenant_database.go)
- Tasks repository dan owner tenant routing:
  [repository.go](../../../internal/modules/tasks/repository.go),
  [handler.go](../../../internal/modules/tasks/handler.go),
  [tenant_routing_test.go](../../../internal/modules/tasks/tenant_routing_test.go)
- Workspace repository, ID scoped, dan service:
  [repository.go](../../../internal/modules/workspaces/repository.go),
  [workspace_id.go](../../../internal/modules/workspaces/workspace_id.go),
  [service.go](../../../internal/modules/workspaces/service.go)
- Route contract dan frontend:
  [routes.go](../../../internal/modules/tasks/routes.go),
  [api.ts](../../../internal/modules/tasks/view/api.ts),
  [App.test.tsx](../../../internal/modules/tasks/view/App.test.tsx)
- Test domain terkait:
  [workspace_test.go](../../../internal/modules/tasks/workspace_test.go),
  [comment_handler_test.go](../../../internal/modules/tasks/comment_handler_test.go),
  [subtask_test.go](../../../internal/modules/tasks/subtask_test.go),
  [service_test.go](../../../internal/modules/workspaces/service_test.go)

Perbedaan schema dan penerimaan lintas-tenant yang perlu ditindaklanjuti
ditautkan ke ID tugas pada backlog. Selama development, data lokal lama boleh
dibuang dan database development boleh dibuat ulang; kebutuhan mempertahankan
data historis di luar scope ini.
