"""Local publication checks. Never echo matched material."""

from pathlib import Path
import hashlib
import re
import json

secrets = []
if Path(".env").exists():
    for line in Path(".env").read_text().splitlines():
        k, _, v = line.partition("=")
        if k.strip().upper() in {"GEMINI_API_KEY", "SARVAM_API_KEY", "INFERENCE_KEY"}:
            secrets.append(v.strip().strip("'\"").encode())
if Path(".tmp/console5").exists():
    path = Path(Path(".tmp/console5").read_text().strip()) / "keys"
    if path.exists():
        secrets.extend(path.read_bytes().strip().split(b","))
patterns = [
    rb"AIza[\w-]{35}",
    rb"-----BEGIN (?:RSA |EC )?PRIVATE KEY-----",
    rb"Bearer [A-Za-z0-9_-]{40,}",
]
count = 0
for name in [
    "README.md",
    "Makefile",
    "docs",
    "datasets",
    "frontend",
    "research",
    "backend",
    "inference",
    "scripts",
    "compose.yaml",
]:
    p = Path(name)
    for f in p.rglob("*") if p.is_dir() else [p]:
        if (
            not f.is_file()
            or f.is_symlink()
            or {"node_modules", "__pycache__", ".pytest_cache"} & set(f.parts)
        ):
            continue
        b = f.read_bytes()
        if any(s and s in b for s in secrets) or any(
            not (
                # The three archived Go Mach-O probes join the Bearer prefix
                # to unrelated packed literals including negative and application.
                f.name == "probe"
                and b.startswith(bytes.fromhex("cffaedfe"))
                and hashlib.sha256(hit.group()).hexdigest()
                == "ab5edd33d9d450621089ddef7391a5529c6a6b0ce85626bb3599ecb06d280c7e"
            )
            for pat in patterns
            for hit in re.finditer(pat, b)
        ):
            raise ValueError(f"possible credential in {f}")
        count += 1
print(
    "Credential scan clean",
    count,
    "files",
    len([s for s in secrets if s]),
    "nonempty local reference values",
)
for f in [
    Path("README.md"),
    *Path("docs").glob("FINAL_*.md"),
    *[
        Path("docs", name + ".md")
        for name in (
            "DASHBOARD_ARCHITECTURE",
            "RESEARCH_REPORT",
            "PHASE_5_IMPLEMENTATION_PLAN",
            "PHASE_5_REPORT",
            "PORTFOLIO_MATERIALS",
            "DEMO_SCRIPT",
            "INTERVIEW_GUIDE",
            "LIMITATIONS",
        )
    ],
]:
    for href in re.findall(r"\]\(([^)]+)\)", f.read_text()):
        if not href.startswith("https://"):
            assert (f.parent / href.split("#")[0]).exists(), (f, href)
print("Phase 5 local links resolved")
diagrams = re.findall(
    r"~~~mermaid\n(.*?)~~~", Path("docs/FINAL_ARCHITECTURE.md").read_text(), re.S
)
assert len(diagrams) == 15
for d in diagrams:
    assert (
        d.startswith(("flowchart", "sequenceDiagram", "stateDiagram-v2")) and "->" in d
    )
    for a, b in ["[]", "{}", "()"]:
        assert d.count(a) == d.count(b)
print("15 blocks checked structurally only")
assert (
    Path("research/v1/results.json").read_bytes()
    == Path("frontend/public/results-v1.json").read_bytes()
)
assert (
    len(json.loads(Path("research/v1/results.json").read_text())["tables"]["Micro"])
    == 6
)
print("Dashboard matches analysis")
