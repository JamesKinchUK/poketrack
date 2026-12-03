# v0.2.0 release record

2 December 2026: maintainer explicitly requested public release, selected existing PokéAPI runtime sprites and elected to proceed without waiting for Alphapedia permission or moderator clarification. This is a risk acceptance decision, not an assertion of third-party approval.

## Release procedure

The initial public beta workflow runs on the repository's transition from private to public, on a manual main-branch dispatch with publish_beta enabled, or on an explicitly marked initial release recovery commit (Publish v0.2.0:). It builds the exact source revision, runs the heuristic history audit, race tests, fuzz tests and Windows cross-compilation, packages the sprite-enabled Windows ZIP and matching SHA-256, attests it in the public repository and verifies the attestation before creating a non-overwriting prerelease at v0.2.0. Normal pushes cannot publish; the initial recovery trigger is intentionally restricted to the explicit release commit message and the official public repository. A sprite-free test build can be selected separately. The archive contains no downloaded Pokémon artwork. No paid services or certificates are required.

The maintainer must change visibility using GitHub's authenticated repository settings. This exposes source, history and Actions logs to the public. Privacy review is limited (see PRIVACY_REVIEW.md), not a guarantee that sensitive data is absent. Account MFA, repository branch protection, private vulnerability reporting, secret scanning, Dependabot security alerts and Actions settings need verification/configuration by the owner. Use free features only.

## Outstanding risks and tests

- No provider permission, moderator approval or independent artwork clearance. Credit Alphapedia and PokéAPI; do not claim endorsement. Poll at 120–150 seconds per endpoint plus failure backoff; no ntfy access. Stop or change data/sprite retrieval if requested by the respective provider or rights holder.
- Full fresh Windows acceptance checklist and real active Pheno validation remain incomplete. Label the release an unsigned beta; do not claim Windows runtime or anti-cheat certification.
- Free signing application deferred until eligibility; see CODE_SIGNING.md. No auto-updater. Do not disable antivirus or SmartScreen.
- Verify the release assets and checksum after publication. The user must submit the forum announcement in their authenticated forum account.

For local builds use the pinned Go toolchain and `python3 scripts/build.py`; supply the reviewed pinned checkout using `--remote-sprite-source` to enable downloads. The default build is sprite-free. Never distribute a diagnostic build. For public builds verify `gh attestation verify Kinchs_PokeTrack_v0.2.0_Windows.zip --repo JamesKinchUK/poketrack`. Checksums and attestations verify provenance/integrity, not safety.
