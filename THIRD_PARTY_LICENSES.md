# Third-party components and distribution inventory

This inventory describes the source repository and its runtime Compose references. It is not a legal opinion or a substitute for the notices inside each immutable image.

## Runtime images

All references below resolve to the publisher's multi-platform OCI index digest as inspected on 2026-12-05. The Compose file selects the registry index; the registry selects the platform manifest (Linux amd64 and arm64 were shown for JumpServer Core). Runtime image layers are pulled directly from Docker Hub by the operator. This repository does not mirror, attach, or otherwise redistribute image layers.

| Service(s) | Publisher / source | Version tag | OCI index digest | License and redistribution status |
| --- | --- | --- | --- | --- |
| core, celery | `jumpserver/core` (JumpServer) | `v4.10.20-ce` | `sha256:15d84c08d088a54a2b8a1442f317ae66dd5b68a1183e4cd077e3d6819d1c64d7` | Upstream project states GPLv3; image contains transitive components whose exact licenses/notices must be confirmed from the generated SBOM and image notices. No image redistribution by this repo. Publisher Community terms and marks need legal review. |
| koko | `jumpserver/koko` (JumpServer) | `v4.10.20-ce` | `sha256:d73c38774599dee3e0ace1d0195263c5ea8f73d9e44864d647f7f632d6d5f5f7` | Same upstream review requirement. |
| lion | `jumpserver/lion` (JumpServer) | `v4.10.20-ce` | `sha256:dd52f7951219cf49ce2471937c190325a75fa446d973c710b078ce14982fd0f9` | Same upstream review requirement. |
| chen | `jumpserver/chen` (JumpServer) | `v4.10.20-ce` | `sha256:2478e64d1633a02d46cede3804cd28a13bb7aebec7db74b56722b2c8f313f540` | Same upstream review requirement. |
| web | `jumpserver/web` (JumpServer) | `v4.10.20-ce` | `sha256:661fd307cca43b9ec2751049593d49de888f70e93e4c7d4d129644f7f36d55f0` | Same upstream review requirement. |
| postgres | Docker Official Image, source `docker-library/postgres` | `16-bookworm` | `sha256:cd0e9518bda5f2ea667ff84d22795d089720c883f288e215d97ce57437e8ef37` | PostgreSQL License for PostgreSQL; the image's OS and other package licenses are per-image and require SBOM/notice review. No image redistribution by this repo. |
| redis | Docker Official Image, source `docker-library/redis` | `7-bookworm` | `sha256:6b645a37f49b0546582468706b32e71a8b7fbb5ba4583d0f9e27a8004716b738` | Redis 7.4 series is not represented here as BSD-only; verify Redis's applicable license and all image package licenses from image notices/SBOM. No image redistribution by this repo. |

The exact image SBOMs from Actions run `47532340377` were downloaded and reviewed at aggregate level. Syft recorded 39,272 components total across the seven images; 1,136 component records had explicit license metadata (2.9%). Per image: Chen 3,013/168, Core 10,186/391, KoKo 7,830/94, Lion 3,582/141, Web 3,338/97, PostgreSQL 8,235/156, Redis 3,088/89 (components/records with license metadata). These are inventory coverage figures, not a complete license determination. Missing metadata is not evidence that a component is unlicensed. `docs/runtime-image-license-metadata.csv` records license metadata reported by Syft; the full CycloneDX SBOMs remain CI artifacts and are not committed. Image notices and component license identifiers still require package-by-package review before public release.

The upstream `v4.10.22-ce` candidate exists in the official `ghcr.io/jumpserver` namespace. Its official tag digests were inspected, but the full candidate image set was not pulled, scanned, or exercised through Compose. The current runtime image references therefore remain unchanged; candidate digests are not treated as cleared or included in this project.

## Source dependencies

| Path | Provenance / license |
| --- | --- |
| `enterprise/connectors/magnus` | Original nGoServer experimental Go prototype. Go dependencies are resolved by `go.mod`/`go.sum`; the CI dependency review, govulncheck, and image/source scan results must be reviewed. Prototype is not production-ready. |
| `deploy/docker-compose.yml`, `deploy/.env.example` | Original orchestration/configuration authored for this project; GPL-3.0-only under this repository's `LICENSE`. |
| GitHub Actions | Upstream actions are pinned to immutable commit SHAs in `.github/workflows/ci.yml`; each action retains its own license. |

## Excluded from this repository and its Git history

- Vendored JumpServer source trees, including Core, Lina, Luna, KoKo, Lion, and Chen.
- XPack or other commercial source/artifacts, enterprise image references, license checks/bypasses, and license-flag overrides.
- Dameng, DB2, ClickHouse, or other bundled JDBC archives.
- JumpServer/FIT2CLOUD logos, product artwork, or other branded graphics.
- Image tarballs, mirrored image layers, release binaries, or built container images.

The Git history is an independent, short history. At initial source review, the tree contained none of the excluded source/artifact paths. Re-run history/path scanning on every release candidate; do not infer that the upstream private repository was cleaned or rewritten.
