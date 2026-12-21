---
title: Deploy to GCE with Cloudflare
description: Configure and run the existing GCE instance deployment script.
section: Guides
order: 6
---

## Overview

`scripts/deploy-gce.sh` builds a Linux/amd64 binary and frontend assets locally,
then installs a separate `gatraframework` systemd service on an existing GCE
VM. It connects over IAP, adds a dedicated firewall allow rule scoped to the
configured Cloudflare IPv6 ranges, and purges the Cloudflare cache after
installation.

The script does not create a VM or reconfigure other services on the instance.
The VM must be running, have an external IPv6 address, and accept SSH over IAP.
Local requirements are Go, Bun, gcloud authentication, and the necessary GCP
and IAP permissions.

## Configure deployment

Copy all three example files. Keep the GCP target and deployment app settings in
`.env.gcp`; `.env.cloudflare` is reserved for Cloudflare (`CF_*`) settings, and
`.env.prod` is the production runtime configuration source:

```bash
cp .env.gcp.example .env.gcp
cp .env.cloudflare.example .env.cloudflare
cp .env.prod.example .env.prod
chmod 600 .env.gcp .env.cloudflare .env.prod
```

Set `SESSION_SECRET` to a strong random value before deploying. Other runtime
keys left unset are removed from the service environment, so the app uses its
defaults for those settings.

| Variable | Purpose |
|---|---|
| `GCP_PROJECT` | Target GCP project ID in `.env.gcp` (required) |
| `GCP_ZONE` | Zone containing the VM in `.env.gcp` (required; example defaults to `us-central1-a`) |
| `GCP_INSTANCE` | Existing VM name in `.env.gcp` (required) |
| `GATRA_PORT` | App port in `.env.gcp`, from 1024 through 65535 (required; example defaults to `3000`) |
| `GATRA_HOSTNAME` | Public hostname in `.env.gcp` proxied by Cloudflare (required) |
| `CF_IPV6_RANGES` | Cloudflare IPv6 source ranges in `.env.cloudflare` allowed by the firewall (required) |
| `CF_API_TOKEN` | Cloudflare API token in `.env.cloudflare` with permission to purge the zone cache (required) |
| `CF_ZONE_ID` | Cloudflare zone ID in `.env.cloudflare` for the hostname (required) |
| Supported runtime keys | Production runtime configuration in `.env.prod` |

`.env.prod` is the complete source of runtime configuration: each deployment
rebuilds the VM service environment from that file. Runtime keys omitted from
the file are removed from the VM environment, and the app uses its defaults.
`APP_ENV`, `PORT`, `DATABASE_URL`, `BASE_URL`, and `CONFIG_FILE` are managed by
deployment. `SESSION_SECRET` is required; changing it invalidates existing user
sessions. The local `.env` is for development and is not sent during deployment.

Shell environment variables override target/provider file values:

```bash
GCP_PROJECT=my-project GCP_ZONE=us-central1-a GCP_INSTANCE=my-vm \
GATRA_PORT=3001 GATRA_HOSTNAME=framework.example.com \
  ./scripts/deploy-gce.sh
```

## Deploy and configure DNS

Run:

```bash
./scripts/deploy-gce.sh
```

Deployment always runs the repository test suite before calculating or changing
the release version. If testing fails, no version file, Git tag, GitHub release,
build, upload, or VM deployment is performed. `make deploy` runs the test suite
once, while invoking the deploy script directly runs it automatically.

Each deployment creates the next semantic release version. Use `patch` when no
type is specified, or choose `minor` or `major` explicitly:

```bash
make deploy
make deploy patch
make deploy minor
make deploy major
```

The deploy script also accepts `--bump patch`, `--bump minor`, or
`--bump major`. Major bumps reset minor and patch to zero; minor bumps reset
patch to zero. The current release is stored in `VERSION`, tagged locally, and
pushed to the `origin` Git remote after the release is installed. The deploy
script commits only `VERSION` to the current branch, pushes that branch, creates
the tag, pushes the tag, and creates a GitHub Release with the same tag.

After deployment, create a proxied AAAA record for `GATRA_HOSTNAME` pointing to
the instance's external IPv6 address. Configure a Cloudflare Origin Rule to
match that hostname and override the destination port to `GATRA_PORT`. The
origin connection uses HTTP; visitor HTTPS terminates at Cloudflare (for
example, with Cloudflare SSL mode Flexible).

The firewall rule allows the configured app port from the configured Cloudflare
IPv6 ranges. It does not replace firewall policy or disable other existing
rules on the VM.

## Runtime data and assets

The service databases and `SESSION_SECRET` are kept outside the release. The main
control database is at `/opt/gatralaya/data/gatraframework/data/app.db`, while
tenant databases for each owner identity are at
`/opt/gatralaya/data/gatraframework/data/users/<tenant-id>/main.db`.
`SESSION_SECRET` is stored under `/etc/gatraframework`.

Back up the control database and the complete tenant database directory either
separately or as one consistent data-disk snapshot. Do not rely on the
binary/release as a backup: databases and all tenant files must be retained and
restored independently of application files.

The WhatsApp (POC) module keeps its pairing session and OTP log in a single
SQLite file. Set `WHATSAPP_DB_PATH` in `.env.prod` to
`/opt/gatralaya/data/gatraframework/data/whatsapp.db` so the file lives in the
persistent data directory and survives release replacements. If the key is
omitted, the module uses the installer-provided `USER_DATABASE_DIR` (normally
`/opt/gatralaya/data/gatraframework/data/users`) and falls back to
`data/whatsapp.db` for development only. Include this file in data-dir backups;
the deployment runtime validator accepts the key.

If local `data/config.json` exists, `brand`, `exclude`, and `seo.image` are copied to
`/opt/gatraframework/site-config.json`; other config and runtime data are not
included in the release. The `exclude` list controls which module links appear
in the `/app` navigation.

CSS and JavaScript asset versions are derived from build contents so browsers
fetch updated assets after deployment.

## Health and metrics

`GET /health` returns only the service status and the control database ping
status and latency. HTTP `200` means the control database is ready; a failed
check returns `degraded` with HTTP `503`. It does not expose raw errors or
database paths.

Operational metrics in Prometheus text format are available at
`/internal/metrics`, including database and WAL file sizes and tenant-resolver
and authentication metrics.

`GET /health/capacity` requires a signed-in session and returns an aggregate
runtime snapshot: goroutine count, Go/CPU parallelism, heap and stack usage,
control database connection-pool statistics and limits, and tenant database
handle counts against the resolver limit. Goroutine count is not a capacity
limit; `max_procs` indicates how many Go tasks can run in parallel. The response
contains no tenant IDs or file paths.

The operational starting thresholds for the 2-vCPU, 1-GB-RAM, 20-GB-data-disk
profile are 80% CPU, 80% memory, and 80% disk. These are not production
capacity claims; override them with `CAPACITY_CPU_THRESHOLD_PERCENT`,
`CAPACITY_MEMORY_THRESHOLD_PERCENT`, `CAPACITY_DISK_THRESHOLD_PERCENT`,
`CONTROL_DB_MAX_OPEN_CONNS`, and `CONTROL_DB_MAX_IDLE_CONNS`. Existing
`TENANT_*` settings remain in use, and operator-supplied values take precedence.

When admission is full, public OTP request and verification endpoints return
HTTP `503` JSON with code `CAPACITY_FULL` and a localized message. The login
page displays that capacity-specific message. `Retry-After` is included only
when a retry estimate is available; refusal responses do not disclose resource
measurements, thresholds, or pool/handle counts.

## Optional background modules

Jobs, scheduler, and mailer stay disabled by default. Set the desired `JOBS_*`,
`SCHEDULER_*`, and `MAILER_*` variables in `.env.prod`. That file is the complete
runtime source; keys omitted from it are not preserved from the VM, so the app
uses its defaults. The development `.env` is not used for deployment or included
in the release bundle.

After changing the file manually, restart the service:

```bash
sudo systemctl restart gatraframework
```

For SMTP, set `MAILER_ENABLED=true`, `MAILER_PROVIDER=smtp`, and
`JOBS_ENABLED=true` in `.env.prod`. Keep `MAILER_SMTP_PASS` restricted to the
root-owned environment file. Set `SESSION_SECRET` in `.env.prod`, and change it
only when rotating sessions. See [Jobs](job), [Scheduler](scheduler), and
[Mailer](mailer) for each variable and its constraints.
