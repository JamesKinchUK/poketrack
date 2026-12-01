# Private repository privacy review

1 December 2026 — preliminary review before public release.

- The private GitHub Actions history scan (run 46551539810, source commit 4a890be93f843352eed46a9e6ae3cb5fa60dd076) checked 23 locally reachable commits and 172 distinct tracked blobs. It reported two findings, both manually reviewed as synthetic security-test fixtures: a Sample Windows user path and deliberately invalid URL userinfo that resembles an email address. No other matches were reported by the heuristic patterns.
- The two exact fixture blobs and expected finding categories are recorded in the scanner. New content, paths, or other categories are not exempt.
- GitHub's listing of ordinary issues and PRs returned four dependency-update PRs and no other issues; no high-confidence token/key or private Windows path pattern appeared in their bodies. The issues listing showed zero issue comments. This does not establish that all PR review discussions, server-side refs, logs, attachments, or artifacts are free of sensitive content.
- The repository remains private. Main branch was reported unprotected. Account MFA status and settings for private vulnerability reporting, secret scanning and Actions permissions could not be verified through the available connection.
- Before changing visibility: review all PR review comments, workflow logs and artifact contents as appropriate; confirm account privacy/security controls and upstream data/artwork rights; review the exact final commit. The scan is a limited heuristic, not an independent audit, security certification, or proof of absence of secrets. Keep release gates open.

Run locally with a complete trusted checkout: `python3 scripts/audit_history.py`. The private workflow logs contain finding categories and blob IDs, not secret values. If a real secret is found, revoke/rotate it before considering history cleanup or any public release.
