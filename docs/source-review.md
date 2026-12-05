# Source selection and release review

This private repository was created with a new Git history. No JumpServer source tree, image layer, or JDBC archive was copied from the original nGoServer repository.

## Included

- deploy/docker-compose.yml and deploy/.env.example. These configure official JumpServer Community images, PostgreSQL, Redis, health checks, loopback publishing and generated local secrets.
- enterprise/connectors/magnus. This is original nGoServer prototype code, marked experimental and excluded from the supported Compose stack. Its Go tests pass. It does not integrate with JumpServer authorization or audit.
- GPL-3.0-or-later license for this project's original deployment and prototype source, plus attribution and contribution/security documents.

## Excluded

- Vendored JumpServer Core, Lina, Luna, KoKo, Lion and Chen sources.
- XPack/license-flag overrides, enterprise Dockerfiles and branding/cloud modules.
- Panda and Razor placeholders.
- All bundled JDBC binaries.
- JumpServer/FIT2CLOUD logo assets.
- Original development Git history.

## Licensing status

The Compose file pulls upstream images at runtime. Each image has publisher-defined contents and terms. Exact image digests, transitive image SBOMs, and component notices have not been fully inventoried. FIT2CLOUD's current Community terms contain trademark restrictions. Written permission for branding use has not been obtained. This project uses product names only to identify upstream services and makes no endorsement claim. Public distribution remains blocked pending legal review of these terms and third-party attribution.

Magnus was written in the original project and appears to be original work. Its Go module dependency licenses and full provenance have not been exhaustively verified. It remains explicitly experimental.

## Security and verification

The previous nGoServer branch contains unresolved findings in vendored-source scans and historical secret scans. Vendored source is absent from this repository, so those results do not establish that this clean source tree is vulnerable or clear.

For this repository, Magnus Go tests and build passed locally. A local Compose deployment is being checked. CI run 47527655380 was queued at report preparation. No SSH/RDP target, authentication, session recording or audit flow is claimed as tested here.

Do not make this repository public until image digest/SBOM review, trademark and third-party license review, and CI completion have been assessed.
