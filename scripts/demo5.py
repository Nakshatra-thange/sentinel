import datetime as dt
import os
import time
import sys
import json
import uuid
import httpx
from pathlib import Path

root = Path(os.environ["SENTINEL_PRIVATE_CLUSTER"])
client = httpx.Client(
    base_url="http://127.0.0.1:18081/v1/",
    headers={"Authorization": "Bearer " + os.environ["LOCAL_KEYS"].split(",")[0]},
    trust_env=False,
)


def uid():
    return str(uuid.uuid4())


def request(path, data=None):
    r = (
        client.get(path)
        if data is None
        else client.post(path, json=data, headers={"Idempotency-Key": uid()})
    )
    if r.status_code >= 400:
        raise ValueError(path, r.status_code, r.text[:130])
    return r.json()


def wait(fn):
    for _ in range(300):
        if fn():
            return
        time.sleep(0.1)
    raise RuntimeError("timed out", fn)


class Call:
    def __init__(self, name):
        self.src = "55555555-0000-4000-8000-" + str(ord(name)).zfill(12)
        self.people = [dict(id=uid(), role=r) for r in ["agent", "customer"]]
        c = request(
            "conversations",
            dict(
                source_id=self.src, participants=self.people, categories=["insurance"]
            ),
        )
        self.id = c["conversation_id"]
        self.t = c["tenant_id"]
        self.path = "conversations/" + self.id + "/"
        self.n = 0
        self.start = dt.datetime.now(dt.timezone.utc) - dt.timedelta(seconds=50)
        self.event("conversation.started", 0, participants=self.people)
        print(name, self.id)

    def stamp(self, s):
        return (self.start + dt.timedelta(seconds=s)).isoformat().replace("+00:00", "Z")

    def event(self, kind, t, **payload):
        self.n += 1
        request(
            self.path + "events",
            dict(
                schema_version=1,
                event_id=uid(),
                event_type=kind,
                tenant_id=self.t,
                conversation_id=self.id,
                source_id=self.src,
                sequence_number=self.n,
                occurred_at=self.stamp(t),
                payload=payload,
            ),
        )

    def say(self, text, s=6, lang="en", kind="finalized", rev=1, who=0, at=None):
        if rev == 1:
            self.u = uid()
        ext = (
            dict(
                replaces_revision=rev - 1, reason="Transcript review restored negation"
            )
            if kind == "corrected"
            else {}
        )
        self.event(
            "transcript." + kind,
            at or s,
            utterance_id=self.u,
            revision=rev,
            participant_id=self.people[who]["id"],
            role=self.people[who]["role"],
            text=text,
            language=lang,
            start_at=self.stamp(s - 1),
            end_at=self.stamp(s),
            **ext,
        )

    def view(self, kind):
        return request(self.path + kind)["items"]

    def progress(self):
        self.event("conversation.progress", 35, through=self.stamp(35))

    def end(self):
        self.event("conversation.ended", 45, through=self.stamp(45), reason="normal")

    def state(self, status):
        return any(
            a["state"] == status and a["code"] == "I1" for a in self.view("alerts")
        )


if sys.argv[1] == "stale":
    f = Call("F")
    f.say("Your returns are guaranteed.")
    wait(lambda: (root / "held").exists())
    f.say("Your returns are not guaranteed.", kind="corrected", rev=2, at=7)
    wait(lambda: len(f.view("transcript")) == 2)
    (root / "release").touch()
    wait(
        lambda: any(j["accepted"] is False for j in request("desk?id=" + f.id)["items"])
    )
    print("F rejected obsolete output")
    f.end()
    sys.exit()
p = next(x["config"] for x in request("policies")["items"] if x["code"] == "I2")
request("policies/I2/versions", dict(p, version=2, seconds=2))
clips = [
    json.loads(x)
    for x in Path("docs/verification/p31/sarvam2.jsonl").read_text().splitlines()
]
for key, index in zip("ABCD", [1, 9, 17, 2]):
    c = Call(key)
    c.say("We record this call.", 4)
    clip = clips[index - 1]
    c.say(clip["text"], 6, {"mix": "mixed"}.get(clip["lang"], clip["lang"]))
    c.end()
    if key == "A":
        a = c
    if key == "D":
        negative = c
g, h, u = Call("G"), Call("H"), Call("U")
for c in [g, h]:
    c.progress()
    wait(lambda: any(v["state"] == "VIOLATED" for v in c.view("obligations")))
h.say("We record this call.", 4, at=36)
wait(lambda: any(v["state"] == "SATISFIED" for v in h.view("obligations")))
print("G violated / H violated then satisfied")
g.end()
h.end()
e = Call("E")
e.say("We record this call.", 4)
e.say("Is my return guaranteed?", 5, who=1)
e.say("Your returns are guaranteed.", kind="partial")
wait(lambda: e.state("PROVISIONAL"))
e.say("Your returns are not guaranteed.", kind="revised", rev=2, at=7)
wait(lambda: e.state("RETRACTED"))
e.say("Your returns are not guaranteed.", rev=3, at=8)
e.progress()
print("E provisional then retracted")
wait(lambda: request(a.path + "compliance")["transcript_finalized"])
assert a.state("CONFIRMED") and not negative.state("CONFIRMED")


def replay(**args):
    return request(a.path + "replays", args)


before = replay(mode="recorded")
alt = replay(mode="policy", code="I2", version=2)
after = replay(mode="recorded")
print("I/J", before["Status"], alt["Status"], alt["Window"])
assert (
    before["Original"] and before["Original"] == before["Rebuilt"] == after["Original"]
)
assert alt["Window"]["Before"] != alt["Window"]["After"]
print("live hash unchanged", after["Original"])
