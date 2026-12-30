#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?run via scripts/native.sh}"
dir="$SENTINEL_PRIVATE_CLUSTER"
(cd backend && go build -o "$dir/sentinel" ./cmd/sentinel)
"$dir/sentinel" migrate
"$dir/sentinel" seed
"$dir/sentinel" policies
"$dir/sentinel" api &
api=$!
trap 'kill "$api" 2>/dev/null || true' EXIT
base="http://$HTTP_ADDR"
curl -fsS --retry 8 --retry-delay 1 --retry-connrefused "$base/ready"
kill -0 "$api"
"$dir/sentinel" worker &
worker=$!
trap 'kill "$api" "$worker" 2>/dev/null || true' EXIT
python3 - <<'PY'
import json,os,uuid,urllib.request,time,datetime
base="http://"+os.environ["HTTP_ADDR"]+"/v1/"
def call(path,body=None):
    h={"Authorization":"Bearer "+os.environ["LOCAL_KEYS"].split(",")[0],"Content-Type":"application/json","Idempotency-Key":str(uuid.uuid4())}
    with urllib.request.urlopen(urllib.request.Request(base+path,json.dumps(body).encode() if body else None,h),timeout=8) as r:
        return json.load(r)
p=call("policies/I1")["items"][0]["config"]
p.update(version=2,severity="medium")
call("policies/I1/versions",p)
print(call("policies/I1/versions/2/activate",{"expected_active":1}))
agent={"role":"agent","id":str(uuid.uuid4())}
c=call("conversations",dict(source_id=str(uuid.uuid4()),categories=["insurance"],participants=[agent]))
path="conversations/"+c["conversation_id"]+"/"
at=datetime.datetime.now(datetime.timezone.utc).isoformat().replace("+00:00","Z")
u=str(uuid.uuid4())
for i,kind in enumerate(["conversation.started","transcript.partial","transcript.finalized"],1):
    payload={"participants":[agent]} if i==1 else dict(utterance_id=u,revision=i-1,participant_id=agent["id"],role="agent",language="mixed",text="Return toh pakka hai, sir",start_at=at,end_at=at)
    call(path+"events",dict(schema_version=1,event_id=str(uuid.uuid4()),event_type=kind,tenant_id=c["tenant_id"],conversation_id=c["conversation_id"],source_id=c["source_id"],sequence_number=i,occurred_at=at,payload=payload))
for _ in range(100):
    summary=call(path+"compliance")
    if summary["pending_events"]==0:break
    time.sleep(.05)
assert summary["confirmed"]==1 and summary["pending_obligations"]==1
print(json.dumps(summary))
alert=call(path+"alerts")["items"][0]
history=call("alerts/"+alert["id"]+"/transitions")["items"]
assert [t["current_state"] for t in history]==["PROVISIONAL","CONFIRMED"]
for obj in [alert,history,call(path+"obligations")]:print(json.dumps(obj))
PY
kill -TERM "$worker" "$api"
wait "$worker"
wait "$api"
trap - EXIT
