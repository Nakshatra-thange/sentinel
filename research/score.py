import json
from pathlib import Path
from views31 import Model, views

root = Path(__file__).parent / "v1"
m = Model()
with (root / "raw.jsonl").open("x") as out:
    for line in (root / "cases.psv").read_text().splitlines():
        id, code, lang, role, gold, tag, text = line.split("|")
        scores = views(m, text, code) if role == "agent" else {}
        print(
            json.dumps(
                dict(
                    id=id,
                    code=code,
                    lang=lang,
                    role=role,
                    gold=gold,
                    tag=tag,
                    text=text,
                    **scores,
                ),
                ensure_ascii=False,
            ),
            file=out,
            flush=True,
        )
