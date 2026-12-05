# nGoServer Community

**Alpha evaluation project — not production ready.**

[![Community checks](https://github.com/seyfullahbilgic/nGoServer-community/actions/workflows/ci.yml/badge.svg)](https://github.com/seyfullahbilgic/nGoServer-community/actions/workflows/ci.yml)
[![Security policy](https://img.shields.io/badge/security-policy-informational)](SECURITY.md)
[![License: GPL-3.0-only](https://img.shields.io/badge/License-GPL--3.0--only-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/seyfullahbilgic/nGoServer-community?include_prereleases&label=release)](https://github.com/seyfullahbilgic/nGoServer-community/releases)

An independent Compose deployment and integration project using upstream-published JumpServer Community container images. JumpServer source code is not vendored here. This project is not an official JumpServer product and is not sponsored, supported, or endorsed by JumpServer or FIT2CLOUD. This alpha has not completed all publisher trademark, runtime-image license and security reviews.

## Architecture

```mermaid
flowchart LR
  Browser --> Web[Official JumpServer web image]
  Web --> Core[Official Core image]
  Web --> KoKo[Official KoKo image: SSH]
  Web --> Lion[Official Lion image: RDP/VNC]
  Web --> Chen[Official Chen image: databases]
  Core --> DB[(PostgreSQL)]
  Core --> Cache[(Redis)]
  Celery[Official Core Celery service] --> DB
  Celery --> Cache
```

## Quick start

Requires Docker Engine and Compose v2. Use a dedicated evaluation host.

```sh
cd deploy
umask 077
cp .env.example .env
for entry in SECRET_KEY:24 BOOTSTRAP_TOKEN:12 DB_PASSWORD:24 REDIS_PASSWORD:24; do
  key=${entry%:*}
  value=$(openssl rand -hex "${entry#*:}")
  sed -i "s/^${key}=.*/${key}=${value}/" .env
done
docker compose config --quiet
docker compose up -d --wait --wait-timeout 300
```

Open http://127.0.0.1:8080/ on the Docker host. Sign in using the upstream initial account instructions, then set a unique administrator password immediately. Web and SSH ports bind to loopback.

Stop with docker compose down. Use --volumes only when intentionally removing local data.

## Feature status

The deployment runs upstream-published images pinned to immutable registry digests. CI checks Compose startup, health endpoints, gateway restart and HTTP dashboard delivery. Target SSH/RDP connectivity, authenticated login, session recording and end-to-end audit are not covered by CI.

Magnus under enterprise/connectors/magnus is an experimental MySQL proxy prototype. It is outside Compose and is not integrated with JumpServer authentication, authorization, session recording or audit. Do not use it for production access.

## Licensing and attribution

Original deployment and integration files are licensed under GPL-3.0-only, matching the included license text. Runtime images are fetched from their publishers and are not redistributed by this source repository. See LICENSE, NOTICE and THIRD_PARTY_LICENSES.md for the current inventory and limitations. Image license inventories and trademark conditions require publisher/legal review; no blanket legal clearance is claimed.

Upstream product names are used only to identify runtime dependencies. No upstream logos or graphics are included. This independent project makes no claim of official status or endorsement.

## Security

**Known upstream image risks (scan dated 2026-12-05):** the pinned JumpServer v4.10.20-ce and database/cache images returned 1,222 HIGH and 46 CRITICAL package/advisory matches. This is a scanner inventory, not a claim that every match is remotely exploitable; however, reachability was not cleared, so do not treat the stack as safe for production. Critical findings include Chen's Spring MVC, embedded Tomcat, Netty and Java runtime, and Core's Pillow, PyJWT and Certifi packages. Trivy also reported four secret-pattern matches inside upstream image layers; two Core matches may be credentials and were not proven to be public examples. This repository does not distribute those image layers, but Compose pulls them at runtime. Review the [full scan inventory](docs/security-findings-47532340377.csv) and [release gate report](docs/release-readiness-tr.md) before use.

This is an evaluation deployment, not a production-hardened distribution. Target SSH/RDP connectivity, authenticated login, session recording and end-to-end audit are not verified by CI. Magnus is an experimental prototype and not production ready. See SECURITY.md.

## Roadmap

- Complete third-party and trademark permission review.
- Expand isolated target-connection and audit coverage.
- Review image and dependency advisories before releases.
