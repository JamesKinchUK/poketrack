# PokeMMO Companion v0.1.22 — security candidate

Designed by Mr. Kinch. Unofficial Windows x64 desktop companion. The swarm tracker displays public Alphapedia reports for all five regions with reported despawn times. No accounts, chat logs, gameplay automation, game-memory reads, network interception, rendering hooks or injection.

**Not a public release.** This candidate has not been run on Windows in the build environment. Use v0.1.20 as a rollback reference; neither build is approved by PokeMMO. Do not continue using any build if a client tampering warning occurs. PokeMMO support stated that it does not review or approve third-party applications; informational tools are generally allowed provided they do not interfere with the client or automate gameplay. Compatibility is not guaranteed.

## Private testing and installation

Keep the previous version in its own folder; extract a complete candidate into a new local folder (do not mix executables across releases). Start `PokeMMO Companion.exe`. Your settings in `%APPDATA%\PokeMMOCompanion` are retained. A development diagnostic build produced using an unsupported Go compiler disables the live feed and is intended for offline UI tests only. The supported-toolchain candidate produced by CI enables the feed. Do not distribute either as a public beta until the release checklist has been completed. No elevation is needed. If the file picker fails, paste the full local path to the official PokeMMO.exe. No third-party add-on executables are allowed; only the bundled hash-verified add-on can launch.

Use ANGLE and windowed/borderless mode; exclusive fullscreen and native OpenGL may hide the overlay. The launcher can optionally change the game's graphics preference with explicit confirmation while the game is closed. It makes a local exact backup and rejects ambiguous or linked configuration paths. First-time ANGLE library setup may still need to be done by PokeMMO itself; if uncertain, use its own settings. True borderless is optional and uses Windows window management. Neither is formally approved by PokeMMO; turn off those functions if compatibility is uncertain. To restore the graphics config, close PokeMMO and replace `config/main.properties` with the corresponding `main.properties.companion-backup-*` file; retain a copy of the current config first. Never restore an unknown backup.

Click the cog for display mode, opacity, and keybinds. Drag header/edges to move/resize. Defaults: Ctrl+Alt+F8 show/hide, Ctrl+Alt+F9/F10 adjust opacity by 10 percentage points. Preferences are saved locally. The overlay stays above other apps when visible; hide it if needed.

## Data and sprites

The only live network endpoint is the fixed public Google Docs export used by Alphapedia, with a narrow Google export redirect allowlist. It is checked every 60 seconds. Reports are community supplied, not verified game events. Zero reports is not proof that no swarms exist in the game. A malicious source can still supply plausible but false reports or become unavailable. Live sprite downloading is removed; no Pokémon artwork is included in this candidate because redistribution rights have not been established. The optional offline sprite pack requires a maintainer-reviewed, rights-cleared set with hashes embedded at build time. Existing downloaded image caches are not trusted or read. Swarm text and timers work without artwork.

For a supported toolchain, use the included GitHub Actions workflow (automatic private builds on pushes to main; manual dispatch remains available) or see RELEASE.md. See SECURITY.md, PRIVACY.md and CHANGELOG.md for limitations and testing details.
