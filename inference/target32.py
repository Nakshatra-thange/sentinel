from pathlib import Path
import json
from views31 import views, Model

D = Path("docs/verification/p32")


def main():
    m = Model()
    for split in ("contrast32", "validation32"):
        for line in Path("datasets/fixtures", split + ".psv").read_text().splitlines():
            parent, policy, role, gold, text = line.split("|")
            print(
                json.dumps(
                    dict(
                        split=split,
                        parent=parent,
                        policy=policy,
                        role=role,
                        gold=gold,
                        text=text,
                        **views(m, text, policy),
                    ),
                    ensure_ascii=False,
                ),
                flush=True,
            )


if __name__ == "__main__":
    main()
