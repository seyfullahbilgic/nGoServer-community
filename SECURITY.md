# Security policy

This is an evaluation deployment, not a production-hardened distribution. Magnus is an experimental prototype and must not be used for production access. Report vulnerabilities through the repository's private vulnerability reporting channel or contact maintainers directly.

Do not include credentials, customer records, session recordings or sensitive data in reports. Compose web and SSH ports bind to loopback by default. The upstream initial `admin` / `ChangeMe` account must be changed immediately; do not expose the deployment before changing it. This default credential and the lack of target SSH/RDP, authentication, session recording and end-to-end audit checks are known evaluation risks.
