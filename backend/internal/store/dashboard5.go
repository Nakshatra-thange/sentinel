package store

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/url"
	"strings"
)

func (d *DB) Desk(ctx context.Context, t string, q url.Values, offset int) ([]json.RawMessage, error) {
	sql := `select to_jsonb(item) from (select s.*,z.created_at,z.started,z.processed,z.detection,z.inference_config,z.spec->>'source_id' source,
 (select array_agg(distinct speech->>'language') from revisions where tenant=$1 and conversation=z.id) langs
 from conversations z cross join lateral (` + strings.ReplaceAll(views["compliance"], "$2", "z.id") + `) s
 where z.tenant=$1 and strpos(z.id::text,$2)>0 and ($3='' or z.lifecycle=$3)
 and ($4='' or exists(select from alerts where tenant=$1 and conversation=z.id and state=$4))
 and ($5='' or s.policies ? $5)
 and ($6='' or exists(select from revisions where tenant=$1 and conversation=z.id and speech->>'language'=$6))
 and ($7='' or z.created_at>=nullif($7,'')::date)
 and ($8='' or z.created_at<nullif($8,'')::date+1)
 and ($9='' or (s.pending_reviews>0)::text=$9)
 and ($10='' or s.settled::text=$10)
 order by z.created_at desc,z.id limit 21 offset $11) item`
	args := []any{t}
	for _, k := range strings.Fields("search lifecycle alert policy language from to review settled") {
		args = append(args, q.Get(k))
	}
	args = append(args, offset)
	if q.Get("id") != "" {
		sql = `select to_jsonb(item) from (select j.pos,j.code,j.model,j.fingerprint,j.state,j.generation,o.generation attempt,o.accepted,o.disposition,o.at,extract(epoch from o.at-j.created)*1000 creation_ms from jobs j left join outputs o using(tenant,conversation,id) where j.tenant=$1 and j.conversation=$2 order by j.pos,j.code,j.id,o.generation limit 201) item`
		args = []any{t, q.Get("id")}
	}
	rows, e := d.Query(ctx, sql, args...)
	if e != nil {
		return nil, e
	}
	return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
}
