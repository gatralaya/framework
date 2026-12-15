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

The service's database and `SESSION_SECRET` are kept outside the release under
`/var/lib/gatraframework` and `/etc/gatraframework`. If local
`data/config.json` exists, `brand`, `exclude`, and `seo.image` are copied to
`/opt/gatraframework/site-config.json`; other config and runtime data are not
included in the release. The `exclude` list controls which module links appear
in the `/app` navigation.

CSS and JavaScript asset versions are derived from build contents so browsers
fetch updated assets after deployment.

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
