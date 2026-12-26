"""Preflight guard for the sandbox-only development baseline."""
import os
import sys
from collections.abc import Mapping


def validate_environment(env: Mapping[str, str]) -> None:
    """Reject every configuration except sandbox mode and real-money disabled.

    Unset values are safe defaults. This is a development preflight check,
    not an authorization mechanism for future application endpoints.
    """
    if env.get("QBIT_MODE", "sandbox").strip().lower() != "sandbox":
        raise ValueError("QBIT_MODE must be sandbox")
    if env.get("QBIT_REAL_MONEY_ENABLED", "false").strip().lower() != "false":
        raise ValueError("QBIT_REAL_MONEY_ENABLED must be false")


def main() -> int:
    try:
        validate_environment(os.environ)
    except ValueError as exc:
        print(f"Sandbox preflight failed: {exc}", file=sys.stderr)
        return 1
    print("Sandbox preflight passed: real-money functionality is disabled.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
