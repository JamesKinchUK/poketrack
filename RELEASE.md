# v0.2.1 release record

2 December 2026: maintainer explicitly requested public release, selected existing PokéAPI runtime sprites and elected to proceed without waiting for Alphapedia permission or moderator clarification. This is a risk acceptance decision, not an assertion of third-party approval.

## Release procedure

Run Windows candidate build on main with publish_beta enabled and public_equivalent disabled to publish v0.2.1. The workflow checks the source, builds the sprite-enabled archive, verifies its checksum and GitHub attestation, and creates a prerelease. It refuses to overwrite an existing release. Normal pushes do not publish. The archive contains no Pokémon artwork.

## Outstanding risks and tests

- No provider permission, moderator approval or independent artwork clearance. Credit Alphapedia and PokéAPI; do not claim endorsement. Poll at 120–150 seconds per endpoint plus failure backoff; no ntfy access. Stop or change data/sprite retrieval if requested by the respective provider or rights holder.
- Full fresh Windows acceptance checklist and real active Pheno validation remain incomplete. Label the release an unsigned beta; do not claim Windows runtime or anti-cheat certification.
- Free signing application deferred until eligibility; see CODE_SIGNING.md. No auto-updater. Do not disable antivirus or SmartScreen.
- Verify the release assets and checksum after publication. The user must submit the forum announcement in their authenticated forum account.

For local builds use the pinned Go toolchain and `python3 scripts/build.py`; supply the reviewed pinned checkout using `--remote-sprite-source` to enable downloads. The default build is sprite-free. Never distribute a diagnostic build. For public builds verify `gh attestation verify Kinchs_PokeTrack_v0.2.1_Windows.zip --repo JamesKinchUK/poketrack`. Checksums and attestations verify provenance/integrity, not safety.
