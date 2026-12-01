# Code signing policy

Current builds are unsigned. GitHub checksums and public artifact attestations, when available, provide integrity and provenance information, not Authenticode signatures or a guarantee of safety. Do not disable antivirus or SmartScreen.

The maintainer intends to apply for free open-source signing through SignPath Foundation after public release and eligibility review. No signing service has accepted the project or issued a certificate. No provider credit implying active signing should be used before acceptance.

Before integrating signing, verify the current requirements at https://signpath.org/terms, including MFA, reviewer/approver roles, version/product metadata, privacy disclosures and manual release approval. Sign the add-on before hashing it for the launcher, then sign the launcher and attest the final package. Never bypass the hash registry. See [PRIVACY.md](PRIVACY.md) and [RELEASE.md](RELEASE.md).
