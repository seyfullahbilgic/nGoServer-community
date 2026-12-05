# Security policy

This is an evaluation deployment, not a production-hardened distribution. Magnus is an experimental prototype and must not be used for production access. Report vulnerabilities through the repository's private vulnerability reporting channel or contact maintainers directly.

Do not include credentials, customer records, session recordings or sensitive data in reports. Compose web and SSH ports bind to loopback by default. Replace upstream initial administrator credentials immediately; do not expose the deployment before changing them. Known evaluation risks include unresolved upstream image findings and the lack of CI verification for target SSH/RDP connectivity, authenticated login, session recording and end-to-end audit.
