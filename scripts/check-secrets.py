#!/usr/bin/env python3
"""Check project files for common credential formats without printing values."""

import math
import re
import subprocess
import sys
from collections import Counter
from pathlib import Path

PATTERNS = {
    "private key": r"-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----",
    "AWS access key": r"\b(?:AKIA|ASIA)[A-Z0-9]{16}\b",
    "Stripe key": r"\b(?:sk|rk|pk)_(?:live|test)_[A-Za-z0-9]{16,}\b|\bwhsec_[A-Za-z0-9]{16,}\b",
    "GitHub token": r"\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{30,})\b",
    "Slack token": r"\bxox[baprs]-[A-Za-z0-9-]{15,}",
    "Google API key": r"\bAIza[A-Za-z0-9_-]{35}\b",
    "JWT": r"\beyJ[A-Za-z0-9_-]{12,}\.eyJ[A-Za-z0-9_-]{12,}\.[A-Za-z0-9_-]{12,}",
}


def high_entropy(value):
    counts = Counter(value)
    return -sum((n / len(value)) * math.log2(n / len(value)) for n in counts.values()) >= 3.5


def main():
    files = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"]
    ).decode().split("\0")
    findings = 0
    for name in sorted(set(files)):
        path = Path(name)
        if not name or not path.is_file():
            continue
        data = path.read_bytes()
        if b"\0" in data:
            continue
        text = data.decode("utf-8", errors="replace")
        for label, pattern in PATTERNS.items():
            for match in re.finditer(pattern, text):
                line = text.count("\n", 0, match.start()) + 1
                print(f"{name}:{line}: possible {label}", file=sys.stderr)
                findings += 1
        assignments = re.finditer(
            r"""(?i)(?:api[_-]?key|secret|password|access[_-]?token)\s*[:=]\s*["']([A-Za-z0-9_+/=-]{24,})["']""",
            text,
        )
        for match in assignments:
            if high_entropy(match.group(1)):
                line = text.count("\n", 0, match.start()) + 1
                print(f"{name}:{line}: possible hardcoded credential", file=sys.stderr)
                findings += 1
    if findings:
        return 1
    print("No common credential formats detected.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
