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


def strip_code(text: str) -> str:
    result = []
    fence_char = None
    fence_len = 0
    for line in text.splitlines():
        stripped = line.lstrip()
        if stripped.startswith("`" * 3) or stripped.startswith("~" * 3):
            marker_char = stripped[0]
            marker_len = len(stripped) - len(stripped.lstrip(marker_char))
            if fence_char is None:
                fence_char, fence_len = marker_char, marker_len
            elif marker_char == fence_char and marker_len >= fence_len:
                fence_char, fence_len = None, 0
            continue
        if fence_char is None:
            result.append("".join(line.split("`")[::2]))
    return "\n".join(result)


def local_links(path: Path, text: str):
    cleaned = strip_code(text)
    for line in cleaned.splitlines():
        start = 0
        while True:
            marker = line.find("](", start)
            if marker < 0:
                break
            end = line.find(")", marker + 2)
            if end < 0:
                break
            target = line[marker + 2:end].strip()
            start = end + 1
            parts = urlsplit(target)
            if parts.scheme or parts.netloc or not parts.path:
                continue
            decoded = unquote(parts.path)
            candidate = (ROOT / decoded.lstrip("/")) if decoded.startswith("/") else (path.parent / decoded)
            resolved = candidate.resolve()
            if not resolved.is_relative_to(ROOT):
                yield target, resolved, "escapes repository root"
            else:
                yield target, resolved, None


def expand_requirement_ids(text: str):
    result = set()
    pattern = re.compile(r"(FR|NFR)-([0-9]{3})(?:[ \t]*[–-][ \t]*([0-9]{3}))?")
    for match in pattern.finditer(text):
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
        for raw_target, resolved, error in local_links(path, text):
            link_count += 1
            if error:
                failures.append(f"{path.relative_to(ROOT)}: unsafe local link {raw_target!r}: {error}")
            elif not resolved.exists():
                failures.append(
                    f"{path.relative_to(ROOT)}: broken local link {raw_target!r} "
                    f"(resolved to {resolved.relative_to(ROOT)})"
                )

    requirements_path = ROOT / "docs" / "vision" / "requirements.md"
    traceability_path = ROOT / "docs" / "testing" / "requirements-traceability.md"
    try:
        requirements_text = requirements_path.read_text(encoding="utf-8")
        traceability_text = traceability_path.read_text(encoding="utf-8")
        declared = set()
        for line in requirements_text.splitlines():
            stripped = line.strip()
            if stripped.startswith("- FR-") or stripped.startswith("- NFR-"):
                declared.add(stripped.split(":", 1)[0][2:])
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
