# v0.2.1 — feed hotfix

- Show “Location unknown” for swarms with an empty location. Keep the remaining reports visible across all regions.
- Add a regression test for mixed reports with and without a location.

# v0.2.0 — public beta candidate

- Adopt the name Kinch's PokéTrack for the launcher and public release. Preserve the existing settings location, tracker module and repository URL.
- Prepare initial public beta release with pinned sprite retrieval, no bundled Pokémon artwork, explicit unsigned/beta limitations and attribution.
- Reduce event polling to 120–150 seconds per endpoint with failure backoff; never poll ntfy.
- Publish the initial release only on public transition or explicit public manual dispatch after automated checks, checksum and attestation verification. No automatic publication on normal pushes.

# v0.1.27 — private release preparation

- Added MIT licence for original code, third-party notices, user installation/verification/uninstall guide, security reporting and signing policy, release and Windows acceptance checklists.
- Include original-code licence and Go toolchain notices in candidate archives.
- Manual public-equivalent private test build option; no public release or changes to gameplay or tracker behaviour.

# v0.1.26 candidate

- History disabled by default; synchronize master and individual history toggles, retaining saved enabled preferences.
- Fade historical text and sprites; join adjacent cards within the same region.
- Historical age and latest ordering use reported despawn time, with report-time fallback marked Seen for Phenos without expiry.
- Remove tracker footer; attribution and feed health in settings. Shorten history heading.

# v0.1.25 candidate

- Use Alphapedia landing-status for four Pheno types, with separate source health and strict data-only parsing.
- Support two verified sprites in a Pheno row and sprites in history.
- Report age is not a despawn countdown. Live Phenos require explicit despawn data, not yet verified in a real active Pheno response.

# v0.1.24 candidate

- Alpha support using validated community feed reports and actual despawn times.
- Provisional Pheno parser; coverage not yet verified with a real source record, Unova only, no invented timers.
- Independently configurable live event types and latest expired report types; history toggle.
- Separate rows for simultaneous events, expandable paginated viewport with saved base geometry.
- Existing security and sprite policies retained.

# v0.1.23 candidate

- More spacious 400 x 278 default overlay; minimum 330 x 253, old default migrated; other saved geometry retained within safe bounds.
- Reserve sprite column only when a verified sprite is available.
- Private candidates use revision-pinned Black & White PNGs with SHA-256 checks before decoding, strict download limits, no redirects, and session-only cache; no artwork bundled. Public candidates remain sprite-download disabled pending rights review.

# v0.1.22 candidate

- Recognise Google Docs text-export redirect hosts using a restricted hostname pattern; preserve HTTPS, certificate checks and response limits.
- Log safe HTTP status and failure categories without response bodies or private URLs.
- Match window-mode report wording to overlay mode.
- Compact launcher disclaimer with requested wording.

# v0.1.21 security candidate

- Fixed feed URL and restricted HTTPS redirect hosts; bounded headers, response bytes, record count and timeouts.
- English Gen I–V species allowlist, restricted region/location text, expiry and time validation; defensive Win32 UTF-16 conversion.
- Removed online sprite lookup, image downloads and old cache reads; optional reviewed offline sprite pack with build-bound hashes. No bundled art.
- Build-bound add-on allowlist and executable SHA-256 validation, including protected Windows handle during launch. No arbitrary third-party modules.
- System-directory DLL and PowerShell paths; reject linked and remote game/config paths, add config identity recheck, bounded settings and temporary-file replacement.
- Redacted capped rotating logs and bounded local diagnostics; PokeMMO disclaimer in launcher.
- Prepared pinned GitHub Actions test/build workflow, checksums and public-repository build attestations. No auto-publication or signing.
- Preserved existing UI, settings, automatic shutdown, ANGLE and optional true borderless logic except for explicit security changes above.
