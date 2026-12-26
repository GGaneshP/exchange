"""Conservative tracked-file secret preflight (not a complete secret scanner)."""
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[1]
FORBIDDEN_SUFFIX = {".pem", ".key", ".p12", ".pfx", ".jks", ".keystore"}
TOKEN_PATTERNS = [
    re.compile(r"-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----"),
    re.compile(r"\bgh[pousr]_[A-Za-z0-9]{30,}\b"),
    re.compile(r"\bgithub_pat_[A-Za-z0-9_]{40,}\b"),
    re.compile(r"\bsbp_[a-zA-Z0-9]{30,}\b"),
    re.compile(r"\bsb_secret_[a-zA-Z0-9_-]{20,}\b"),
]
SECRET_NAME = re.compile(r"(?im)^(?:[A-Z_]*(?:SECRET|PASSWORD|TOKEN|API_KEY|SERVICE_ROLE_KEY))[ \t]*=[ \t]*([^ \t\r\n#].*)$")


def main() -> int:
    files = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT).decode().split("\0")
    failures = []
    for name in filter(None, files):
        path = ROOT / name
        if path.name.startswith(".env") and path.name != ".env.example" or path.suffix in FORBIDDEN_SUFFIX:
            failures.append(name)
            continue
        if not path.exists() or path.suffix in {".png", ".jpg", ".ico", ".lock"}:
            continue
        text = path.read_text(errors="replace")
        if name != "scripts/check_secrets.py" and any(p.search(text) for p in TOKEN_PATTERNS):
            failures.append(name)
        if path.name == ".env.example" and SECRET_NAME.search(text):
            failures.append(name)
    if failures:
        print("Review potential secret exposure in: " + ", ".join(sorted(set(failures))), file=sys.stderr)
        return 1
    print("Tracked-file secret preflight passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
