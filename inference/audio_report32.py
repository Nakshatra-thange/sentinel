import json
from pathlib import Path

print(
    "|Source / id|Send|Data|Final|Journal|HTTP|Rules|Last local|Confirmed|Client|SSE lag|Outcome|"
)
print("|---|" + "---:|" * 10 + "---|")
for name in ("live",):
    for line in Path("docs/verification/p32", name + ".txt").read_text().splitlines():
        if not line.startswith("PIPE32 "):
            continue
        row = json.loads(line[7:])
        t = row["times"]
        db = row["db"]
        start = t["first_send"]
        norm = t["normalized"]
        confirm = next(
            ((i, x) for i, k, x in db["delivery"] if k == "alert.confirmed"), None
        )
        values = [
            t["flush"] - start,
            t["last_data"] - start,
            norm - start,
            db["journal"] - norm,
            t["receipt"] - norm,
            db["processed"] - norm,
            max(m[3] for m in db["models"]) - norm,
        ]
        if confirm:
            i, x = confirm
            client = dict(row["events"])[i]
            values.extend([x - norm, client - start, client - x])
        else:
            values.extend([None] * 3)
        print(
            "|"
            + name
            + " "
            + str(row["id"])
            + "|"
            + "|".join("—" if v is None else str(round(v * 1000)) for v in values)
            + "|"
            + str(db["alerts"])
            + "|"
        )
