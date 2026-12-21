# Security Policy

## Supported Versions

Security fixes are released forward-only on the latest `v2.x` minor/patch version on `main`.

| Version | Supported |
| :--- | :---: |
| `v2.1.x` (latest) | Yes |
| `< v2.1.0` | No (upgrade to latest release) |

## Reporting a Vulnerability

Please **do not** open public GitHub issues for security vulnerabilities.

Use **GitHub Private Vulnerability Reporting** (`Security` -> `Advisories` -> `Report a vulnerability` on `dolfbarr/birthseed`) and include:
- Birthseed version (`birthseed --version`) and OS/architecture
- Reproduction steps or minimal proof-of-concept pack/payload
- Impact assessment

## Security Boundaries & Threat Model

- **Zero Outbound Telemetry:** Birthseed makes zero outbound network connections at runtime.
- **Local Server Mode (`--web` / `--serve http|ws`):** Binds strictly to loopback `127.0.0.1` by default. Remote exposure requires explicit `--allow-remote` and `--auth-token` (Bearer token + WebSocket subprotocol). Never bind `--allow-remote` on untrusted networks without TLS termination.
- **External Mod Packs (`--pack-dir`):** Pack loading uses an `os.OpenRoot` filesystem jail with strict size and entry limits (`PackLoadLimits`) to prevent symlink escapes, path traversal, and YAML/gzip bombs.
- **Persistence & Config:** Save files (`timelines.sqlite`) and `config.yaml` are written with `0600` permissions inside `0750` directories; gzip snapshot decoding enforces strict `io.LimitReader` bounds.
- **Supply Chain:** Official releases publish `SHA256SUMS.txt`, keyless Sigstore Cosign bundles (`SHA256SUMS.txt.sigstore.json`), CycloneDX SBOMs (`*.cdx.json`), and GitHub build provenance attestations.
