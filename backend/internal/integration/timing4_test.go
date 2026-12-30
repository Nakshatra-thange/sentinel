package integration

import (
	"bufio"
	"context"
	"github.com/google/uuid"
	"net/http"
	"os"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTiming4(t *testing.T) {
	if os.Getenv("P4") != "1" {
		t.Skip("commit timestamps required")
	}
	f := setup(t)
	must(t, f.Policies(f.ctx))
	_, e := f.Exec(f.ctx, "delete from active_policy where code<>'I1'")
	must(t, e)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	stop := f.workers(t)
	defer stop()
	ctx, cancel := context.WithTimeout(f.ctx, 15*time.Second)
	defer cancel()
	path := f.url + "/v1/conversations/" + c.ID
	req, e := http.NewRequestWithContext(ctx, "GET", path+"/stream", nil)
	must(t, e)
	req.Header.Set("Authorization", "Bearer "+f.Cfg.Keys[0])
	resp, e := http.DefaultClient.Do(req)
	must(t, e)
	defer resp.Body.Close()
	type receipt struct {
		n  int64
		at time.Time
	}
	frames := make(chan receipt, 256)
	go func() {
		defer close(frames)
		scan := bufio.NewScanner(resp.Body)
		var id int64
		for scan.Scan() {
			line := scan.Text()
			if strings.HasPrefix(line, "id: ") {
				id, _ = strconv.ParseInt(line[4:], 10, 64)
			}
			if line == "" && id != 0 {
				frames <- receipt{id, time.Now()}
				id = 0
			}
		}
	}()
	begins := map[int64]time.Time{}
	var httpUS []int64
	for i := 2; i <= 101; i++ {
		a := say(c, i, i, uuid.NewString(), 1, "finalized", 0, "Your returns are guaranteed.")
		var r store.Receipt
		started := time.Now()
		must(t, workload.Call(ctx, "POST", path+"/events", f.Cfg.Keys[0], "", a, 202, &r))
		begins[r.Position] = started
		httpUS = append(httpUS, time.Since(started).Microseconds())
		time.Sleep(5 * time.Millisecond)
	}
	arrivals := map[int64]time.Time{}
	for len(arrivals) < 200 {
		select {
		case r, ok := <-frames:
			if !ok {
				t.Fatal("stream disconnected")
			}
			arrivals[r.n] = r.at
		case <-ctx.Done():
			t.Fatal("stream timeout")
		}
	}
	rows, e := f.Query(ctx, `select d.cause,s.n,pg_xact_commit_timestamp(j.xmin),pg_xact_commit_timestamp(p.xmin),pg_xact_commit_timestamp(s.xmin) from delivery s join transitions x on x.tenant=s.tenant and x.conversation=s.conversation and x.n=(s.body->>'n')::bigint join decisions d on d.tenant=x.tenant and d.conversation=x.conversation and d.n=x.n join journal j on j.tenant=d.tenant and j.conversation=d.conversation and j.pos=d.cause join processing p on p.tenant=j.tenant and p.conversation=j.conversation and p.pos=j.pos where s.kind='alert.confirmed' order by d.cause`)
	must(t, e)
	defer rows.Close()
	samples := map[string][]int64{"http": httpUS}
	for rows.Next() {
		var pos, n int64
		var accept, fold, ready time.Time
		must(t, rows.Scan(&pos, &n, &accept, &fold, &ready))
		at, ok := arrivals[n]
		if !ok || !fold.Equal(ready) {
			t.Fatal("missing or non-atomic delivery")
		}
		for name, d := range map[string]time.Duration{"submit_commit": accept.Sub(begins[pos]), "commit_fold": fold.Sub(accept), "submit_alert": ready.Sub(begins[pos]), "sse": at.Sub(ready), "submit_client": at.Sub(begins[pos])} {
			samples[name] = append(samples[name], d.Microseconds())
		}
	}
	must(t, rows.Err())
	for k, x := range samples {
		if len(x) != 100 {
			t.Fatal("count")
		}
		slices.Sort(x)
		t.Log("TIMING4 us", k, len(x), x[49], x[94], x[98])
	}
}
