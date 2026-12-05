# Source selection and release review

This private repository was created with a new Git history. No JumpServer source tree, image layer, or JDBC archive was copied from the original nGoServer repository.

## Included

- deploy/docker-compose.yml and deploy/.env.example. These configure official JumpServer Community images, PostgreSQL, Redis, health checks, loopback publishing and generated local secrets.
- enterprise/connectors/magnus. This is original nGoServer prototype code, marked experimental and excluded from the supported Compose stack. Its Go tests pass. It does not integrate with JumpServer authorization or audit.
- GPL-3.0-only license for this project's original deployment and prototype source, plus attribution and contribution/security documents.

## Excluded

- Vendored JumpServer Core, Lina, Luna, KoKo, Lion and Chen sources.
- XPack/license-flag overrides, enterprise Dockerfiles and branding/cloud modules.
- Panda and Razor placeholders.
- All bundled JDBC binaries.
- JumpServer/FIT2CLOUD logo assets.
- Original development Git history.

## Licensing status

The Compose file pulls upstream images at runtime. Each image has publisher-defined contents and terms. The image digests are pinned and local CycloneDX SBOMs were generated, but the SBOM license metadata is incomplete and image notices have not been fully reviewed. FIT2CLOUD's current Community terms contain trademark restrictions. Written permission for branding use has not been obtained. This project uses product names only to identify upstream services and makes no endorsement claim. Public distribution remains blocked pending legal review of these terms and third-party attribution.

Magnus was written in the original project and appears to be original work. Its Go module dependency licenses and full provenance have not been exhaustively verified. It remains explicitly experimental.

## Security and verification

The previous nGoServer branch contains unresolved findings in vendored-source scans and historical secret scans. Vendored source is absent from this repository, so those results do not establish that this clean source tree is vulnerable or clear.

For this repository, Compose/Core/login/dashboard/health were confirmed by the user in the previous session and were not re-run. The pull request workflow confirms Compose startup, health endpoints, HTTP dashboard delivery and restart. Magnus tests and build passed in CI before its byte-encoding change; follow-up test/Gosec/Govulncheck results are pending. Trivy reported upstream image CVEs and a known python-ldap test fixture key; see `release-readiness-tr.md`. SSH/RDP target connectivity, session recording and audit flow are not claimed as tested.

Do not make this repository public until image digest/SBOM review, trademark and third-party license review, and CI completion have been assessed.
