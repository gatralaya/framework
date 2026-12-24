---
title: Perbandingan dengan Spring MVC
description: Perbandingan singkat Gatra Framework dengan Spring MVC, mencakup hosting, tooling, dan ruang lingkup fitur.
section: Perbandingan
order: 16
---

## Cakupan

Halaman ini membandingkan Gatra Framework di repositori ini dengan
[Spring MVC](https://spring.io/projects/spring-framework) berdasarkan informasi
publik per Desember 2026. Spring MVC adalah framework web Java untuk membangun
aplikasi web dan API dengan arsitektur bergaya MVC. Gatra Framework adalah
modular monolith berbasis Go dengan kolokasi backend Go dan frontend React.

Perbandingan ini bukan klaim kesetaraan fitur lengkap; untuk detail Spring,
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repositori ini) | Spring MVC |
|---|---|---|
| Bahasa | Go. | Java (atau Kotlin). |
| Bentuk aplikasi | Modular monolith: satu proses/biner Go, modul disusun lewat import/register. | Aplikasi web yang dideploy sebagai WAR/JAR, biasanya pada servlet container atau server tertanam. |
| Gaya arsitektur | Kolokasi berbasis fitur: backend Go + UI React dalam satu modul. | Arsitektur bergaya MVC dengan controller, service, dan view. |
| Fondasi HTTP | Handler Go standar (`net/http`) melalui mux/framework internal. | DispatcherServlet dan pemetaan handler. |
| Frontend | React + TypeScript dibundel dengan Bun + esbuild; halaman privat berjalan sebagai SPA di atas JSON API. | Templat JSP/Thymeleaf secara bawaan; dapat mengintegrasikan framework JS modern. |
| Basis data | SQLite sebagai basis data bersama (konvensi repositori). | Spring Data JPA/Hibernate dengan dukungan banyak basis data. |
| Migrasi | Migrasi SQL dijalankan modul (`RunMigrations`). | Flyway atau Liquibase (pilihan umum). |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, build frontend per modul. | Spring Boot CLI, Maven/Gradle, Spring Initializr. |
| Fitur bawaan | Routing, auth/session, workspace, tasks, docs, job/scheduler/mailer (opsional), i18n id/en, komponen UI bersama. | Security, akses data, validasi, cache, messaging, dan lainnya melalui ekosistem Spring. |
| Pengujian | `go test` + `vitest`/tes frontend per modul; quality gate `make lint`/`make test`. | JUnit dengan dukungan Spring Test. |
| Deploy | Skrip deploy ke VM GCE yang sudah ada melalui Cloudflare, systemd, satu biner + file SQLite. | Deploy JAR/WAR ke server atau kontainer; membutuhkan JVM dan dependensi. |

## Kapan memilih masing-masing

- **Pilih Gatra Framework** jika Anda menginginkan codebase Go yang ringan
  dengan kolokasi berbasis fitur, SQLite tanpa server basis data terpisah, dan
  deploy sederhana ke VM.
- **Pilih Spring MVC** jika Anda menginginkan ekosistem Java yang matang
  dengan tooling kuat, dependency injection, dan dukungan untuk aplikasi
  enterprise besar.

## Catatan akurasi

Fakta Spring pada halaman ini diringkas dari dokumentasi resmi Spring. Fitur,
versi, dan tooling dapat berubah; selalu rujuk dokumentasi resmi untuk informasi
terbaru.
