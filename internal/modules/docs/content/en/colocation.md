---
title: Colocation in Gatra Framework
description: How Gatra Framework groups all code for one feature in a single module folder.
section: Getting started
order: 4
---

## The old way: MVC / layered global

Imagine a simple task: add a `priority` field (High / Medium / Low) to the
`tasks` feature.

In a layer-based structure, files are grouped by technical type. One `tasks`
feature is split across 5-6 different folders:

```text
app/
├── routes/
│   └── api.go                  <-- (1) Open this to check tasks endpoints
├── controllers/
│   ├── auth_controller.go
│   ├── billing_controller.go
│   └── tasks_controller.go     <-- (2) Move to this folder
├── services/
│   ├── auth_service.go
│   ├── billing_service.go
│   └── tasks_service.go        <-- (3) Move to this folder again
├── repositories/
│   └── tasks_repo.go           <-- (4) Move again
├── models/
│   └── task.go                 <-- (5) Move again
└── frontend/
    └── pages/
        └── tasks/
            └── TaskForm.tsx    <-- (6) Jump to the frontend folder
```

Once the application has 20 features, each folder above holds 20 files. For one
small change in `tasks`, you must expand and collapse 6 different folders and
walk past dozens of files from unrelated features.

## The colocation way: Gatra Framework

Files are grouped by feature. Everything related to `tasks` sits side by side in
one folder:

```text
internal/modules/tasks/
├── routes.go          <-- HTTP/JSON endpoints
├── handler.go         <-- receives requests
├── service.go         <-- business rules
├── repository.go      <-- data access
├── model.go           <-- data shape
├── pages.go           <-- public SSR (when SEO is needed)
├── tasks_test.go      <-- unit tests for tasks
└── view/
    └── TaskForm.tsx   <-- React UI (SPA)
```

To add the `priority` field, you only open one folder:
`internal/modules/tasks/`. No jumping out, no searching among `auth` or
`billing` files.

## A simple analogy

- MVC / layered: like a filing cabinet that sorts paper by color (all receipts
  in the red drawer, all contracts in the blue drawer, all designs in the green
  drawer). When you handle Project A, you open the red, blue, and green drawers
  and sort them one by one.
- Colocation: like one folder for Project A (Project A's receipts, contracts,
  and designs all live in that one folder). When Project A is no longer used,
  you throw away one folder and you are done.

## Where does shared code live?

Code that is foundational and used by many modules stays outside feature
modules:

- `internal/framework/` -> router, auth, database, config
- `internal/components/` -> buttons, modals, React inputs used across features
- `cmd/gatra/` -> application entry point

Simple rule: if only `tasks` uses it, put it in `modules/tasks/`. If many
features use it, promote it to a global folder.