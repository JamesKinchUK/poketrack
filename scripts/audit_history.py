#!/usr/bin/env python3
"""Local, heuristic Git history audit. Never print matched content or secret values."""
import collections
import re
import subprocess

def git(*args):
    return subprocess.check_output(["git", *args])

# Patterns deliberately conservative. Report only category, blob ID, and
# whether a historical path is present; do not emit arbitrary source text.
patterns = {
    "private-key": re.compile(rb"-----BEGIN (?:RSA |EC |OPENSSH |DSA |ENCRYPTED )?PRIVATE KEY-----"),
    "github-token": re.compile(rb"\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})\b"),
    "aws-access-key": re.compile(rb"\b(?:AKIA|ASIA)[A-Z0-9]{16}\b"),
    "google-api-key": re.compile(rb"\bAIza[A-Za-z0-9_-]{35}\b"),
    "slack-token": re.compile(rb"\bxox[baprs]-[A-Za-z0-9-]{16,}\b"),
    "discord-webhook": re.compile(rb"https://(?:discord(?:app)?\.com)/api/webhooks/\d+/[A-Za-z0-9_-]{20,}"),
    "credential-assignment": re.compile(rb"""(?i)\b(?:api[_-]?key|client[_-]?secret|password|access[_-]?token)\s*[:=]\s*["'][^"'\r\n]{12,}["']"""),
    "windows-user-path": re.compile(rb"""(?i)[A-Z]:[\\/]+Users[\\/]+(?!Example\b|Test\b|Public\b|user\b)[A-Za-z0-9_. -]+"""),
    "email-address": re.compile(rb"(?i)\b[A-Z0-9._%+-]+@(?!users\.noreply\.github\.com\b)[A-Z0-9.-]+\.[A-Z]{2,}\b"),
}
# Only original source, documentation, synthetic/trimmed fixtures and
# the small settings gear asset are expected in the tracked repository.
allowed_extensions = {".go", ".md", ".py", ".json", ".yml", ".yaml", ".txt", ".mod", ".png"}
restricted_names = re.compile(r"(?i)(?:^|/)(?:settings\.json|\.env(?:\..*)?|credentials(?:\..*)?|secrets(?:\..*)?)(?:$|/)|\.(?:exe|dll|zip|7z|rom|nds|gba|pem|key|log|pfx|p12)$")
blob_paths = collections.defaultdict(set)
commits = git("rev-list", "--all").decode("ascii").splitlines()
for commit in commits:
    for entry in git("ls-tree", "-r", "-z", commit).split(b"\0"):
        if not entry:
            continue
        meta, path = entry.split(b"\t", 1)
        mode, kind, oid = meta.decode("ascii").split()
        if kind == "blob":
            blob_paths[oid].add(path.decode("utf-8", "replace"))

findings = 0
for oid, paths in sorted(blob_paths.items()):
    kinds = set()
    for path in paths:
        suffix = "." + path.rsplit(".", 1)[-1] if "." in path else ""
        if restricted_names.search(path):
            kinds.add("restricted-filename")
        if path not in ("LICENSE", ".gitignore") and suffix not in allowed_extensions:
            kinds.add("unexpected-filetype")
        if suffix == ".png" and path != "cmd/swarm/gear.png":
            kinds.add("unexpected-artwork")
    size = int(git("cat-file", "-s", oid))
    if size > 2 * 1024 * 1024:
        kinds.add("oversized-blob-not-content-scanned")
    else:
        data = git("cat-file", "blob", oid)
        # Avoid false positives from this scanner's own example pattern strings.
        # The audit script itself still requires ordinary source review.
        if paths != {"scripts/audit_history.py"}:
            for name, pattern in patterns.items():
                if pattern.search(data):
                    kinds.add(name)
    # Exact reviewed historical test fixture blobs. Never suppress new content,
    # different paths, or additional classes of findings.
    if (
        oid in {
            "4f11e6a6fcde81f32d08f01c0fa745eb33cf975a",
            "f378251bd163f414faac0ff09aa12451f310ed5f",
        }
        and paths == {"internal/security/security_test.go"}
        and kinds == {"email-address", "windows-user-path"}
    ):
        print("REVIEWED synthetic test fixture", oid)
        kinds.clear()
    if kinds:
        findings += 1
        print("REVIEW", oid, ",".join(sorted(kinds)))
# Commit author/committer email privacy: only GitHub noreply addresses
# should be made public without additional review. No actual email is printed.
metadata = git("log", "--all", "--format=%H%x00%ae%x00%ce").splitlines()
for row in metadata:
    sha, author, committer = row.split(b"\0")
    for role, value in (("author", author), ("committer", committer)):
        if not (value.endswith(b"@users.noreply.github.com") or value == b"noreply@github.com"):
            print("REVIEW", sha.decode("ascii"), role + "-email")
            findings += 1
print("Audit summary:", len(commits), "commits;", len(blob_paths), "distinct tracked blobs;", findings, "review items.")
print("Heuristic audit only: inspect false positives, PR/issue discussions, remote refs, logs and artifacts separately.")
raise SystemExit(1 if findings else 0)
