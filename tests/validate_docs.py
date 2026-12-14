#!/usr/bin/env python3
"""Check local Markdown links and requirements traceability."""

from pathlib import Path
import re
import sys
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
SCAN_ROOTS = ["README.md", "AGENTS.md", "docs", "decisions", "status", "handoffs"]


def markdown_files():
    found = set()
    for entry in SCAN_ROOTS:
        path = ROOT / entry
        if path.is_file() and path.suffix.lower() == ".md":
            found.add(path)
        elif path.is_dir():
            found.update(p for p in path.rglob("*.md") if p.is_file())
    return sorted(found)


def local_links(path: Path, text: str):
    # Remove fenced code blocks and inline code so examples are not treated as links.
    text = re.sub(r"\x60\x60\x60.*?\x60\x60\x60", "", text, flags=re.DOTALL)
    text = re.sub(r"\x60[^\x60]*\x60", "", text)
    for match in re.finditer(r"!?[[^]]*](([^)]+))", text):
        target = match.group(1).strip()
        parts = urlsplit(target)
        if parts.scheme or parts.netloc or not parts.path:
            continue
        decoded = unquote(parts.path)
        candidate = (ROOT / decoded.lstrip("/")) if decoded.startswith("/") else (path.parent / decoded)
        yield target, candidate.resolve()


def expand_requirement_ids(text: str):
    result = set()
    for match in re.finditer(r"(FR|NFR)-(\d{3})(?:\s*[–-]\s*(\d{3}))?", text):
        prefix, first, last = match.groups()
        start = int(first)
        end = int(last) if last else start
        for number in range(start, end + 1):
            result.add(f"{prefix}-{number:03d}")
    return result


def main() -> int:
    failures = []
    files = markdown_files()
    link_count = 0

    for path in files:
        try:
            text = path.read_text(encoding="utf-8")
        except OSError as error:
            failures.append(f"{path.relative_to(ROOT)}: cannot read: {error}")
            continue
        for raw_target, resolved in local_links(path, text):
            link_count += 1
            if not resolved.exists():
                relative = resolved.relative_to(ROOT) if resolved.is_relative_to(ROOT) else resolved
                failures.append(
                    f"{path.relative_to(ROOT)}: broken local link {raw_target!r} "
                    f"(resolved to {relative})"
                )

    requirements_path = ROOT / "docs" / "vision" / "requirements.md"
    traceability_path = ROOT / "docs" / "testing" / "requirements-traceability.md"
    try:
        requirements_text = requirements_path.read_text(encoding="utf-8")
        traceability_text = traceability_path.read_text(encoding="utf-8")
        declared = {
            match.group(1)
            for match in re.finditer(r"^-\s+((?:FR|NFR)-\d{3}):", requirements_text, re.MULTILINE)
        }
        mapped = expand_requirement_ids(traceability_text)
        missing = sorted(declared - mapped)
        if missing:
            failures.append("requirements missing traceability: " + ", ".join(missing))
    except OSError as error:
        failures.append(f"requirements traceability files unavailable: {error}")
        declared = set()

    if failures:
        print("\n".join(failures), file=sys.stderr)
        return 1

    print(
        f"Validated {len(files)} Markdown files, {link_count} local links "
        f"and {len(declared)} requirement IDs."
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
