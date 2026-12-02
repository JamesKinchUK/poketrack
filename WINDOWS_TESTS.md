# Windows acceptance checklist

Record exact version, archive SHA-256, Windows version, GPU/renderer, display scaling and pass/fail results. Do not publish machine names, usernames or full logs. Run offline checks first; use the official game only for legitimate manual play. Stop immediately if a client tampering warning occurs.

- [ ] Fresh extraction, no administrator privileges, standard antivirus/SmartScreen enabled; verify archive hash.
- [ ] Launcher selects local official PokeMMO.exe, rejects missing paths, starts tracker, preserves settings on relaunch.
- [ ] Tampered tracker copy is rejected; restore original from verified archive.
- [ ] Overlay/window switch, drag/resize, scaling, hotkeys, opacity, page navigation, auto-close with game.
- [ ] Live swarm and Alpha display, simultaneous regional events, source-reported expiry transition; history off by default on fresh profile.
- [ ] History master/category selection, save/cancel, faded rows, grouped cards, correct age from expiry and source status in settings.
- [ ] Pheno history loads if provider available; live Pheno countdown only if explicit expiry is confirmed. Record unverified coverage rather than claiming it works.
- [ ] Loss of connectivity leaves no invented live reports; recovery works; settings show feed status. Verify no unexpected external connections.
- [ ] ANGLE switch requires confirmation while game closed, exact backup is created, cancel/permission-denied cases are handled, restore works; optional borderless mode and normal window mode.
- [ ] Sprite-enabled beta works with verified sprites and gracefully without them; sprite-free fallback makes no sprite requests.
- [ ] Uninstall and rollback instructions work; logs remain local and bounded.
- [ ] Repeat key cases on another Windows machine where feasible.

Maintainer sign-off: pending. CI tests and cross-compilation do not replace these tests.
