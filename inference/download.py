import hashlib
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1] / ".models"
MODEL = "MoritzLaurer/mDeBERTa-v3-base-mnli-xnli"
REV = "8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c"
ASR = "Systran/faster-whisper-base"
ASR_REV = "ebe41f70d5b6dfa9166e2c581c45c9c0cfc57b66"
HASHES = {
    "onnx/model.onnx": "7d39629484bdad052176a0cff26ffe408d8c2b69c7abd242716fee320badd661",
    "tokenizer.json": "3aca3ce69a0a35aeb144a52c4f1d41c4246b8785f8f398315cc8fb6b24057810",
}


def verify(p, digest):
    with open(p, "rb") as f:
        if hashlib.file_digest(f, "sha256").hexdigest() != digest:
            raise ValueError("artifact checksum")


if __name__ == "__main__":
    ROOT.mkdir(exist_ok=True)
    if "asr" in sys.argv:
        from huggingface_hub import snapshot_download

        print(
            snapshot_download(
                ASR,
                revision=ASR_REV,
                allow_patterns=[
                    "config.json",
                    "model.bin",
                    "vocabulary.txt",
                    "tokenizer.json",
                ],
            )
        )
    else:
        for name in ["config.json", *HASHES]:
            p = ROOT / Path(name).name
            if not p.exists():
                tmp = p.with_suffix(".part")
                subprocess.run(
                    [
                        "curl",
                        "-fsSL",
                        "--retry",
                        "3",
                        "--max-time",
                        "360",
                        "-o",
                        str(tmp),
                        f"https://huggingface.co/{MODEL}/resolve/{REV}/{name}",
                    ],
                    check=True,
                )
                if name in HASHES:
                    verify(tmp, HASHES[name])
                tmp.replace(p)
            if name in HASHES:
                verify(p, HASHES[name])
            print(name, p.stat().st_size, flush=True)
