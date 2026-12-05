#!/usr/bin/env python3
"""Redact secret values from Trivy JSON without changing the scan result."""

from __future__ import annotations

import json
import sys
from pathlib import Path


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: redact_trivy_secrets.py INPUT OUTPUT", file=sys.stderr)
        return 2

    source, destination = map(Path, sys.argv[1:])
    report = json.loads(source.read_text(encoding="utf-8"))
    for result in report.get("Results") or []:
        for finding in result.get("Secrets") or []:
            finding["Match"] = "[REDACTED]"
            code = finding.get("Code") or {}
            for line in code.get("Lines") or []:
                if line.get("IsCause"):
                    line["Content"] = "[REDACTED]"
                    line["Highlighted"] = "[REDACTED]"

    destination.write_text(
        json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
