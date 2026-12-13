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

Copy the example file and fill in the required target and Cloudflare values:

```bash
cp .env.cloudflare.example .env.cloudflare
```

| Variable | Purpose |
|---|---|
| `GCP_PROJECT` | Target GCP project ID (required) |
| `GCP_ZONE` | Zone containing the VM (required; example defaults to `us-central1-a`) |
| `GCP_INSTANCE` | Existing VM name (required) |
| `GATRA_PORT` | App port, from 1024 through 65535 (required; example defaults to `3000`) |
| `GATRA_HOSTNAME` | Public hostname proxied by Cloudflare (required) |
| `CF_IPV6_RANGES` | Cloudflare IPv6 source ranges allowed by the firewall (required) |
| `CF_API_TOKEN` | Cloudflare API token with permission to purge the zone cache (required) |
| `CF_ZONE_ID` | Cloudflare zone ID for the hostname (required) |

Values provided in the shell environment override values in `.env.cloudflare`:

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

The service's database and `SESSION_SECRET` are kept outside the release under
`/var/lib/gatraframework` and `/etc/gatraframework`. If local
`data/config.json` exists, `brand`, `exclude`, and `seo.image` are copied to
`/opt/gatraframework/site-config.json`; other config and runtime data are not
included in the release. The `exclude` list controls which module links appear
in the `/app` navigation.

CSS and JavaScript asset versions are derived from build contents so browsers
fetch updated assets after deployment.

## Optional background modules

Jobs, scheduler, and mailer stay disabled by default. Configure their
`JOBS_*`, `SCHEDULER_*`, and `MAILER_*` variables in
`/etc/gatraframework/gatraframework.env` on the VM. The installer preserves
Jobs and scheduler settings across deployments. If the local `.env` contains
`MAILER_*` variables, deployment overrides the matching mailer keys on the VM.
Only those variables are sent in a separate staged file; the full `.env` is not
included in the release bundle. Mailer keys not defined in `.env` remain from
the VM.

After changing the file manually, restart the service:

```bash
sudo systemctl restart gatraframework
```

For SMTP, set `MAILER_ENABLED=true`, `MAILER_PROVIDER=smtp`, and
`JOBS_ENABLED=true`. Keep `MAILER_SMTP_PASS` restricted to the root-owned
environment file. See [Jobs](job), [Scheduler](scheduler), and [Mailer](mailer)
for each variable and its constraints.
