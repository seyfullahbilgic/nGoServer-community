# nGoServer Community

An independent Compose deployment and integration project using official JumpServer Community container images. JumpServer source code is not vendored here.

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

Open http://127.0.0.1:8080/ on the Docker host. The upstream initial account is admin with password ChangeMe. Change it immediately after first login. Web and SSH ports bind to loopback.

Stop with docker compose down. Use --volumes only when intentionally removing local data.

## Feature status

The deployment runs official upstream images. CI checks Compose startup, health endpoints, gateway restart and browser dashboard access. Target SSH/RDP connectivity and end-to-end session audit are not covered by CI.

Magnus under enterprise/connectors/magnus is an experimental MySQL proxy prototype. It is outside Compose and is not integrated with JumpServer authentication, authorization, session recording or audit. Do not use it for production access.

## Licensing and attribution

Original deployment and integration files use GPL-3.0-or-later. Official JumpServer Community images and contents are provided by their publishers under applicable terms. This repository does not redistribute JumpServer source, image layers or JDBC archives. See LICENSE, NOTICE and THIRD_PARTY_LICENSES.md. Public distribution and trademark terms require review.

JumpServer and FIT2CLOUD identify upstream products. This project does not claim official status or endorsement.

## Security

This is an evaluation deployment, not a production-hardened distribution. See SECURITY.md.

## Roadmap

- Complete third-party and trademark permission review.
- Expand isolated target-connection and audit coverage.
- Review image and dependency advisories before releases.
