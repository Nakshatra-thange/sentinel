from views31 import Model, views
from pathlib import Path
import json


def main():
    m = Model()
    for line in Path("datasets/fixtures/amendment-groups.psv").read_text().splitlines():
        parent, code, lang, label, text = line.split("|")
        print(
            json.dumps(
                dict(
                    parent=parent,
                    policy=code,
                    lang=lang,
                    gold=label,
                    **views(m, text, code),
                ),
                ensure_ascii=False,
            ),
            flush=True,
        )


if __name__ == "__main__":
    main()
