from pathlib import Path
import sys
import hashlib
import json
import subprocess

root = Path("research/v1")


def sha(p):
    return hashlib.sha256(Path(p).read_bytes()).hexdigest()


def manifest():
    files = [
        Path(x)
        for x in [
            "docs/FINAL_EVALUATION_PROTOCOL.md",
            ".models/model.onnx",
            ".models/tokenizer.json",
            "backend/go.mod",
            "backend/go.sum",
            "inference/requirements.txt",
            "inference/service.py",
            "inference/views31.py",
            "inference/download.py",
            "inference/contract.py",
        ]
    ]
    for d in ["engine", "store", "core", "api"]:
        files.extend(
            p
            for p in Path("backend/internal", d).glob("*")
            if p.suffix in (".go", ".sql")
            and not p.name.endswith("_test.go")
            and p.name != "dashboard5.go"
        )
    return dict(
        model="MoritzLaurer/mDeBERTa-v3-base-mnli-xnli",
        revision="8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c@guard32-targeted",
        policy_versions=dict.fromkeys(["I1", "I4", "F2", "S1"], 1),
        thresholds=[0.2, 0.65],
        seed=1729,
        bootstrap=2000,
        mode="hybrid",
        context="empty for isolated finals; F2 previous turn in backend",
        python=sys.version,
        go=subprocess.check_output(["go", "version"], text=True).strip(),
        packages=subprocess.check_output(
            [
                sys.executable,
                "-m",
                "pip",
                "list",
                "--format=freeze",
                "--disable-pip-version-check",
            ],
            text=True,
        ).splitlines(),
        hashes={str(p): sha(p) for p in sorted(files)},
    )


p = root / "manifest.json"
if __name__ == "__main__":
    if "freeze" in sys.argv:
        with p.open("x") as f:
            json.dump(manifest(), f, indent=2)
        p.chmod(0o444)
        (root / "manifest.sha256").open("x").write(sha(p))
    assert sha(p) == (
        root / "manifest.sha256"
    ).read_text() and manifest() == json.loads(p.read_text())
    print(sha(p))
