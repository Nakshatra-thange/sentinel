package store

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
)

// Only server-selected projections and ordering expressions enter query text.
var views = map[string]string{
	"policies":    `select p.code,p.version,p.config,coalesce(a.version=p.version,false) active from policies p left join active_policy a using(tenant,code) where p.tenant=$1 and (p.code=$2 or $2='') order by p.code,p.version desc`,
	"transcript":  `select r.*,j.body->>'event_type' event_type,j.body#>>'{payload,reason}' correction_reason,j.body#>>'{payload,replaces_revision}' replaces_revision,j.body->>'source_id' source_id,j.event,j.received,j.body->>'occurred_at' occurred_at, h.pos is not null authoritative,i.successor from revisions r join journal j using(tenant,conversation,pos) left join heads h using(tenant,conversation,utterance,pos) left join invalidations i using(tenant,conversation,pos) where tenant=$1 and conversation=$2 order by pos`,
	"evidence":    `select e.*,i.successor is null authoritative,i.successor,j.event,r.utterance,r.revision,r.final,r.speech->>'role' speaker_role from evidence e join revisions r using(tenant,conversation,pos) join journal j using(tenant,conversation,pos) left join invalidations i using(tenant,conversation,pos) where tenant=$1 and conversation=$2 order by pos,e.code`,
	"obligations": `select * from obligations where tenant=$1 and conversation=$2 order by code`,
	"alerts":      `select * from alerts where tenant=$1 and conversation=$2 order by id`,
	"alert":       `select * from alerts where tenant=$1 and id=$2`,
	"transitions": `select t.id,t.ordinal,t.previous,t.current_state,d.*,j.event triggering_event,array(select pos from decision_evidence de where de.tenant=d.tenant and de.conversation=d.conversation and de.code=d.code and de.n=d.n order by pos) evidence_positions from transitions t join decisions d using(tenant,conversation,code,n) join journal j on j.tenant=d.tenant and j.conversation=d.conversation and j.pos=d.cause where t.tenant=$1 and t.id=$2 order by t.ordinal`,
	"decisions":   `select d.*,array(select pos from decision_evidence de where de.tenant=d.tenant and de.conversation=d.conversation and de.code=d.code and de.n=d.n order by pos) evidence_positions from decisions d where tenant=$1 and conversation=$2 order by n`,
	"compliance": `select c.id,c.lifecycle,c.coverage,c.legacy,c.conflict,c.accepted-c.processed pending_events,
 (select count(*) from jobs where tenant=c.tenant and conversation=c.id and model like 'gemini-%' and state in ('pending','running','retry')) pending_reviews,
 (select count(*) from jobs where tenant=c.tenant and conversation=c.id and model like 'gemini-%' and state='failed') failed_reviews,
 (select count(*) from jobs where tenant=c.tenant and conversation=c.id and state in ('pending','running','retry')) pending_inference,
 c.ended is not null ended,
 c.lifecycle='CLOSED' transcript_finalized,
 c.lifecycle='CLOSED' and c.coverage is not null and c.coverage>=c.ended and not c.conflict and not c.blocked and c.accepted=c.processed
 and exists(select from pins where tenant=c.tenant and conversation=c.id)
 and not exists(select from obligations where tenant=c.tenant and conversation=c.id and (fired is null or state='INDETERMINATE'))
 and not exists(select from jobs where tenant=c.tenant and conversation=c.id and state in ('pending','running','retry','failed'))
 and not exists(select from alerts where tenant=c.tenant and conversation=c.id and state in ('INDETERMINATE','PROVISIONAL')) settled,
 case when c.blocked then 'BLOCKED' when c.gap_since is not null then 'GAP' when c.processed<c.accepted then 'PENDING' else 'OK' end processing_health,
 case when c.legacy then 'UNASSIGNED' when not exists(select 1 from pins where tenant=c.tenant and conversation=c.id) then 'NOT_APPLICABLE'
 when c.blocked or c.conflict or c.processed<c.accepted or c.coverage is null or c.ended is null or c.coverage<c.ended or c.lifecycle<>'CLOSED' then 'INCOMPLETE' else 'COVERED' end evidence_status,
 (select jsonb_object_agg(code,version) from pins where tenant=c.tenant and conversation=c.id) policies,
 (select count(*) from alerts where tenant=c.tenant and conversation=c.id and state='CONFIRMED') confirmed,
 (select count(*) from alerts where tenant=c.tenant and conversation=c.id and state='PROVISIONAL') provisional,
 (select count(*) from alerts where tenant=c.tenant and conversation=c.id and state='RETRACTED') retracted,
 (select count(*) from alerts where tenant=c.tenant and conversation=c.id and state='INDETERMINATE') indeterminate,
 (select count(*) from obligations where tenant=c.tenant and conversation=c.id and state='PENDING') pending_obligations,
 (select count(*) from obligations where tenant=c.tenant and conversation=c.id and state='SATISFIED') satisfied
 from conversations c where c.tenant=$1 and c.id=$2`,
}

func (d *DB) View(ctx context.Context, t, id, kind string, offset int64, limit int) ([]json.RawMessage, error) {
	sql, ok := views[kind]
	if !ok {
		return nil, Missing
	}
	switch kind {
	case "policies", "alert", "compliance":
	case "transitions":
		var n int
		if e := d.QueryRow(ctx, "select 1 from alerts where tenant=$1 and id=$2", t, id).Scan(&n); e != nil {
			return nil, e
		}
	default:
		if _, e := d.Get(ctx, t, id); e != nil {
			return nil, e
		}
	}
	rows, e := d.Query(ctx, "select to_jsonb(item) from ("+sql+" limit $3 offset $4) item", t, id, limit, offset)
	if e != nil {
		return nil, e
	}
	return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
}
