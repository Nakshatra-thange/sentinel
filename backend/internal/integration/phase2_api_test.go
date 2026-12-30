package integration

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"net/url"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"sync"
	"testing"
)

func TestMigration001(t *testing.T) {
	f := setup(t)
	schema := "legacy_" + fmt.Sprintf("%x", uuid.New())
	ctx := f.ctx
	_, e := f.Exec(ctx, "create schema "+schema)
	must(t, e)
	defer func() { _, e := f.Exec(ctx, "drop schema "+schema+" cascade"); must(t, e) }()
	cfg := f.Cfg
	u, e := url.Parse(cfg.URL)
	must(t, e)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	cfg.URL = u.String()
	d, e := store.Open(ctx, cfg)
	must(t, e)
	defer d.Close()
	b, e := os.ReadFile("../store/001.sql")
	must(t, e)
	_, e = d.Exec(ctx, string(b))
	must(t, e)
	if d.Ready(ctx) == nil {
		t.Fatal("old schema ready")
	}
	must(t, d.Seed(ctx))
	c := store.Conversation{Tenant: store.Tenant(0), ID: uuid.NewString(), Create: workload.Fixture(f.r)}
	_, e = d.Exec(ctx, "insert into conversations(tenant,id,request_key,spec) values($1,$2,$3,$4)", c.Tenant, c.ID, uuid.NewString(), c.Create)
	must(t, e)
	a := start(c)
	receipt, e := d.Accept(ctx, a)
	must(t, e)
	must(t, d.Migrate(ctx))
	must(t, d.Migrate(ctx))
	must(t, d.Ready(ctx))
	must(t, d.Policies(ctx))
	same, e := d.Accept(ctx, a)
	must(t, e)
	if !same.Received.Equal(receipt.Received) || same.Position != 1 {
		t.Fatal("history")
	}
	_, e = d.Step(ctx)
	must(t, e)
	var valid bool
	must(t, d.QueryRow(ctx, "select legacy and processed=1 and not exists(select from pins) and not exists(select from decisions) from conversations").Scan(&valid))
	if !valid {
		t.Fatal("retroactive decision")
	}
}
func TestPolicyAPI(t *testing.T) {
	f := setup(t)
	k, b := f.Cfg.Keys[0], f.Cfg.Keys[1]
	p := engine.Catalog()[0]
	call := func(key, path string, body any, want int) json.RawMessage {
		t.Helper()
		method := "GET"
		if body != nil {
			method = "POST"
		}
		var result json.RawMessage
		must(t, workload.Call(f.ctx, method, f.url+"/v1/"+path, key, "", body, want, &result))
		return result
	}
	bad := p
	bad.Detector = "unregistered"
	call(k, "policies", bad, 422)
	call(k, "policies/validate", p, 200)
	call(k, "policies", p, 201)
	call(k, "policies", p, 409)
	activate := map[string]int{"expected_active": 0}
	call(b, "policies/I1", nil, 404)
	call(b, "policies/I1/versions/1/activate", activate, 404)
	call(k, "policies/I1/versions/1/activate", activate, 200)
	call(k, "policies", nil, 200)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "Guaranteed returns"))
	p.Version = 2
	p.Severity = "medium"
	call(k, "policies/I1/versions", p, 201)
	call(k, "policies/I1/versions/2/activate", activate, 409)
	call(k, "policies/I1/versions/2/activate", map[string]int{"expected_active": 1}, 200)
	next := f.newCall(t, 0)
	if f.count(t, "pins where (conversation=$1 and version=1) or (conversation=$2 and version=2)", c.ID, next.ID) != 2 || f.count(t, "alerts where version=1") != 1 {
		t.Fatal("pin")
	}
	var id string
	must(t, f.QueryRow(f.ctx, "select id::text from alerts").Scan(&id))
	for _, suffix := range []string{"transcript", "alerts", "obligations", "evidence", "decisions", "compliance"} {
		path := "conversations/" + c.ID + "/" + suffix
		call(k, path, nil, 200)
		call(b, path, nil, 404)
	}
	call(k, "alerts/"+id, nil, 200)
	call(b, "alerts/"+id, nil, 404)
	var page struct {
		Items []struct {
			Version int   `json:"version"`
			Refs    []int `json:"evidence_positions"`
		}
	}
	must(t, json.Unmarshal(call(k, "alerts/"+id+"/transitions?limit=1", nil, 200), &page))
	if len(page.Items) != 1 || page.Items[0].Version != 1 || len(page.Items[0].Refs) != 1 || page.Items[0].Refs[0] != 2 {
		t.Fatal("evidence provenance")
	}
	call(b, "alerts/"+id+"/transitions", nil, 404)
	for _, sql := range []string{"update policies set config='{}'", "update transitions set previous='x'", "update evidence set relevant=false", "insert into alerts select tenant,conversation,code,version,anchor,gen_random_uuid(),state,ordinal from alerts", "insert into pins select '" + store.Tenant(1) + "',conversation,code,version from pins", "insert into decision_evidence select '" + store.Tenant(1) + "',conversation,code,n,pos from decision_evidence", "insert into decision_evidence select tenant,'" + next.ID + "',code,n,pos from decision_evidence"} {
		if _, e := f.Exec(f.ctx, sql); e == nil {
			t.Fatal(sql)
		}
	}
}
func TestPhase2Races(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, progress(c, 2, 70))
	p := engine.Catalog()[0]
	p.Version = 2
	must(t, f.Publish(f.ctx, c.Tenant, p))
	spec := workload.Fixture(f.r)
	spec.Categories = []string{"insurance"}
	var wg sync.WaitGroup
	ready := make(chan struct{})
	for i := range 10 {
		wg.Go(func() {
			<-ready
			if i == 0 {
				if e := f.Activate(f.ctx, c.Tenant, p.Code, 2, 1); e != nil {
					t.Error(e)
				}
				return
			}
			if _, e := f.Create(f.ctx, c.Tenant, uuid.NewString(), spec); e != nil {
				t.Error(e)
			}
		})
	}
	close(ready)
	wg.Wait()
	if f.count(t, "pins where code='I1' and version in (1,2)") != 10 || f.count(t, "pins where conversation=$1 and code='I1' and version=1", c.ID) != 1 {
		t.Fatal("pin race")
	}
	f.due(t)
	f.workers(t)
	u := uuid.NewString()
	inputs := []core.Event{say(c, 3, 20, uuid.NewString(), 1, "finalized", 0, "We record this call"), say(c, 4, 22, u, 1, "partial", 0, "Return pakka hai"), say(c, 5, 22, u, 2, "finalized", 0, "Return pakka hai"), say(c, 6, 22, u, 3, "corrected", 0, "No guarantee"), say(c, 7, 22, u, 4, "corrected", 0, "Guaranteed returns")}
	for _, a := range inputs {
		wg.Go(func() {
			_, e := f.Accept(f.ctx, a)
			if e != nil {
				t.Error(e)
			}
		})
	}
	for range 8 {
		wg.Go(func() {
			var v json.RawMessage
			if e := workload.Call(f.ctx, "GET", f.url+"/v1/conversations/"+c.ID+"/compliance", f.Cfg.Keys[0], "", nil, 200, &v); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	f.wait(t, func() bool {
		return f.count(t, "conversations where processed=7") == 1 && f.count(t, "obligations where fired is not null") == 1
	})
	f.history(t, c, "I1", "PCRC")
	if f.count(t, "obligations where state='SATISFIED'") != 1 || f.count(t, "alerts where code='I2' and state<>'RETRACTED'") != 0 || f.count(t, "decisions where timer") != 1 {
		t.Fatal("timer race")
	}
}

func TestCoverageRepair(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, progress(c, 2, 60))
	f.tick(t)
	f.history(t, c, "I2", "C")
	f.apply(t, say(c, 4, 40, uuid.NewString(), 1, "finalized", 0, "Hello"))
	f.history(t, c, "I2", "CI")
	f.apply(t, say(c, 3, 12, uuid.NewString(), 1, "finalized", 0, "We record this call"))
	f.history(t, c, "I2", "CIR")
}
func TestWindowExemptions(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	for _, p := range engine.Catalog() {
		if p.Type != "temporal" {
			continue
		}
		p.Version = 2
		p.Context = map[string]string{"I2": "recording_off", "S2": "no_ticket"}[p.Code]
		must(t, f.Publish(f.ctx, store.Tenant(0), p))
		must(t, f.Activate(f.ctx, store.Tenant(0), p.Code, 2, 1))
	}
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, finish(c, 2, 10))
	if f.count(t, "obligations") != 0 {
		t.Fatal("exempt obligation")
	}
}
