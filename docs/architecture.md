# Architecture

Compose pulls official JumpServer Community images at runtime. PostgreSQL stores application data and Redis provides cache and queue services. Core serves the API. The web gateway routes UI and connection traffic to KoKo, Lion and Chen.

This repository contains deployment configuration and an experimental MySQL proxy prototype. It does not include JumpServer source or build JumpServer images.
