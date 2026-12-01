# Release gates — v0.2.0 public beta

Status: private release preparation (v0.1.27). No public release or visibility change is authorized by this checklist. Keep the previous private candidate separately. Never spend money without maintainer approval.

## Required gates

- [x] Original-code licence and third-party notices prepared.
- [x] Install, verify, uninstall, privacy, security reporting and unsigned-build guidance documented.
- [ ] Complete historical secret/privacy review of all reachable refs, commit metadata and relevant repository surfaces (issues, pull requests, releases, artifacts and logs); resolve findings before visibility change.
- [ ] Receive Alphapedia's permission and agree endpoint(s), frequency, attribution, any data-use restrictions. The current private polling cadence is 60 seconds per endpoint; do not assume this is acceptable at public scale.
- [ ] Confirm forum posting requirements with PokeMMO moderators. Explain optional graphics configuration and external window management. No claim of endorsement.
- [ ] Complete rights review for data, artwork, trademarks, branding and all other non-original assets. Keep public candidates free of remote or bundled Pokémon sprites unless rights are established. Confirm release name to avoid confusion with existing projects.
- [ ] Maintainer verifies GitHub MFA/passkey; enable appropriate branch protection/ruleset, private vulnerability reporting, Dependabot alerts, secret scanning/push protection and restrict Actions/release permissions when available at no cost. Do not imply these have been enabled without checking.
- [ ] Review toolchain and Action pins immediately before release, and pass CI, race tests, fuzz tests and Windows cross-compilation on the exact release commit. Review available dependency/advisory updates; no automatic approval of upgrades.
- [ ] Complete Windows acceptance checklist in [WINDOWS_TESTS.md](WINDOWS_TESTS.md), including a public-equivalent candidate with sprites off. A fresh machine is preferable. Document failures and retest after fixes.
- [ ] Obtain explicit maintainer approval before making the repository public. Public workflow dispatch produces a candidate without Pokémon artwork, with a GitHub attestation; no push or workflow automatically publishes a release.
- [ ] Verify exact archive, SHA-256 and provenance, then obtain explicit version-specific approval to publish GitHub Release and forum announcement. Keep unsigned status and Pheno limitations clear.

## Build and verify

The workflow pins Go 1.27.4, confirmed current stable patch on 1 December 2026; recheck https://go.dev/dl/ at release. Private pushes to main build private sprite-enabled candidates, whereas public builds are manual and omit Pokémon sprites. Manual dispatch of a private repository may select a public-equivalent candidate for acceptance testing. Private free-plan artifacts are not attested. Never distribute a private sprite-enabled or diagnostic candidate.

Run `python3 scripts/build.py` locally with the exact supported Go pin. It tests and produces an unsigned ZIP plus SHA-256. `--dev-old-go` is private diagnostic only, with live feeds disabled. `--approved-sprites` is for reviewed, rights-cleared local packs only, not a way to bypass public release policy.

For the eventual public release, use the exact reviewed candidate ZIP from the public workflow. Compare its hash using PowerShell `Get-FileHash` and verify its GitHub artifact attestation with `gh attestation verify <ZIP> --repo OWNER/REPO`. Publish the matching checksum and release commit; do not repack or alter an attested ZIP. Checksums do not prove that software is safe. No automatic updater.

## Free signing

The first public beta may be unsigned if explicitly accepted. After eligibility requirements are met, apply to SignPath Foundation for free open-source signing; no certificate or approval exists now. See [CODE_SIGNING.md](CODE_SIGNING.md). Signing changes executable hashes: sign the tracker first, embed the resulting hash in the launcher, then sign the launcher, package, hash and attest the final ZIP. Never sign an existing tracker after embedding its unsigned hash.
