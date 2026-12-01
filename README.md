# PokeMMO Companion

An independent, free Windows x64 desktop companion, designed by Mr. Kinch. See community-reported events without leaving the game.

**Release preparation — v0.1.27 private candidate. No public beta is available yet.** The repository and downloads remain private until the release gates in [RELEASE.md](RELEASE.md) are satisfied.

## Features

- Swarm and Alpha reports across all five regions, with source-reported despawn times.
- Pheno history in Unova; active Pheno detection requires an explicit expiry and is not yet verified against a real active report.
- Independent live and history filters, with history off by default. Historical records use expiry times where available and otherwise indicate report age.
- External resizable, draggable overlay or ordinary window; configurable opacity and keyboard shortcuts.
- Optional Windows borderless presentation and opt-in ANGLE graphics preference, with a backup.
- Local settings and logs; no companion account, ads, gameplay automation, game memory reads, rendering hooks, injection or game-traffic interception.

## Installation and verification

Windows x64 and an existing official PokeMMO installation are required. Use only a release explicitly published by the maintainer on the eventual official GitHub Releases page. Private CI artifacts expire and are not public releases.

1. Download the ZIP and its matching SHA-256 file from the official release page. Compare the SHA-256 in PowerShell using `Get-FileHash .\<downloaded ZIP> -Algorithm SHA256` (replace the placeholder with the actual filename). For attested public builds, verify with `gh attestation verify <downloaded ZIP> --repo OWNER/REPO` using the official repository.
2. Extract the entire ZIP into a new local folder. Do not mix executable files from different versions.
3. Open `PokeMMO Companion.exe`, select the official local PokeMMO.exe and launch. No administrator privileges are required.
4. Open the tracker's cog to change mode, opacity, filters and keyboard shortcuts. Drag the header or edges to move or resize the overlay.

Candidates are unsigned until a signing service has been configured. Do not turn off antivirus or SmartScreen to run the companion. If an unexpected warning appears, stop and report it privately.

## Display and controls

Use windowed or borderless mode. ANGLE is recommended for reliable overlays; native OpenGL or exclusive fullscreen can hide them. Prefer changing graphics API using the game's own settings. The optional launcher switch requires consent while the game is closed and saves a backup; if ANGLE libraries are missing, use the game's own renderer setup. Borderless and ANGLE modifications are optional.

Default shortcuts: Ctrl+Alt+F8 show/hide; Ctrl+Alt+F9/F10 decrease/increase opacity in 10% steps. The visible overlay is above ordinary desktop windows, not just PokeMMO.

## Uninstall / rollback

Close the game and companion. Delete the extracted companion folder. To remove preferences and logs as well, delete `%APPDATA%\PokeMMOCompanion`. This is optional; keeping it preserves preferences for later installs.

If you used the ANGLE switch, close PokeMMO and change the graphics preference in the game or restore the corresponding known `config/main.properties.companion-backup-*` to `config/main.properties`. Preserve a copy of the current configuration first. Do not restore unknown backups. Remove backups only when no longer needed.

## Data and limitations

Thanks to **[Alphapedia](https://alpha.pokemmotools.org/)** for its community event information. The current private candidate polls the fixed Google Docs export and public landing-status API every 60 seconds. These are player reports rather than verified game events; missing or inaccurate reports are possible. Pheno report ages alone do not establish that a Pheno is active. History is bounded and not a complete archive.

Private sprite-enabled tests use SHA-256-verified, revision-pinned Pokémon PNGs. Public candidates disable retrieval and bundle no Pokémon artwork. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [PRIVACY.md](PRIVACY.md).

## Safety and support

Not endorsed by PokeMMO. Stop using if a client tampering warning appears. The companion is not approved by PokeMMO or guaranteed compatible with anti-cheat. Community reports and the operating system can change. The application does not require administrator access.

For ordinary bugs, use GitHub Issues once the repository is public. Do not include personal information, full logs, game credentials or configuration files. See [SECURITY.md](SECURITY.md) for private security reporting, [PRIVACY.md](PRIVACY.md) for network and local storage details, and [CODE_SIGNING.md](CODE_SIGNING.md) for signing status.

## Source and builds

Original code: [MIT licence](LICENSE). Third-party content is excluded from that grant. Builds use a pinned Go toolchain, no third-party Go modules, and pinned GitHub Actions. See [RELEASE.md](RELEASE.md), [CHANGELOG.md](CHANGELOG.md) and `python3 scripts/build.py --help`. Public candidates require a separate manually approved release; automated builds never publish a release.
