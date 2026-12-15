# Security Policy

## Supported versions

Only the latest release on `main` is maintained.

## Reporting a vulnerability

Use GitHub private vulnerability reporting: **Security → Report a vulnerability**. Please do not open a public issue.

## Do not paste

- Riot account names, tags, or `accountId`
- Snapshot files (`.lvs`), `state.json`, `shares.json`, or gallery tokens
- Full `%APPDATA%\LOLVault` directories

## In scope

- Writing outside the selected League install / snapshot directory
- Path traversal or arbitrary file read/write through snapshot import, gallery download, or restore
- Bypassing the restore token / install check, or corrupting backups during recovery
- Tampering with the update chain (installer URL, redirects, or SHA-256 verification)
- Leaking local account identity through shared snapshots or uploads

## Out of scope

- Issues in the League client or Riot services
- Problems that require an already-compromised Windows account
- Anti-cheat or process-injection concerns: LOLVault does not inject, read game memory, or touch match state
