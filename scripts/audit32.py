"""Check local publication paths without printing credentials or matching lines."""

from pathlib import Path
import re

values = []
for line in Path(".env").read_text().splitlines():
    key, _, value = line.partition("=")
    if key.strip().upper() in ("GEMINI_API_KEY", "SARVAM_API_KEY"):
        values.append(value.strip().strip("'").strip('"').encode())
assert len(values) == 2 and all(values)
files = [Path("Makefile"), Path("README.md")]
for root in ("docs", "scripts", "backend", "inference", "datasets/fixtures"):
    files.extend(
        p
        for p in Path(root).rglob("*")
        if p.is_file() and "__pycache__" not in p.parts and not p.is_symlink()
    )
assert not any(
    any(key in data for key in values) for data in (f.read_bytes() for f in files)
), "credential found"
print("Exact provider credential matches: 0 across", len(files), "files")
for name in (
    "PHASE_3_AMENDMENT_02_REPORT",
    "PHASE_3_AMENDMENT_02_PLAN",
    "GEMINI_COMPLETE_EVALUATION",
    "INFERENCE_OPERATING_ENVELOPE",
    "CONTINUOUS_AUDIO_LATENCY",
    "SEMANTIC_FALSE_POSITIVE_ANALYSIS",
):
    for href in re.findall(r"\]\(([^)]+)\)", Path("docs", name + ".md").read_text()):
        if not href.startswith("https://"):
            assert (Path("docs") / href).is_file(), href
print("Amendment document local links resolved")
