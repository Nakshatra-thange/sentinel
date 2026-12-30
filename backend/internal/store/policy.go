package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"sentinel/internal/engine"
)

func lockTenant(ctx context.Context, tx pgx.Tx, t string) error {
	var one int
	return tx.QueryRow(ctx, "select 1 from tenants where tenant=$1 for update", t).Scan(&one)
}
func (d *DB) Publish(ctx context.Context, t string, p engine.Policy) error {
	b, e := json.Marshal(p)
	if e != nil || len(b) > 8192 || !p.Valid() {
		return Invalid
	}
	return pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		if e := lockTenant(ctx, tx, t); e != nil {
			return e
		}
		tag, e := tx.Exec(ctx, `insert into policies select $1,$2,$3,$4 where $3::int=(select coalesce(max(version),0)+1 from policies where tenant=$1 and code=$2)`, t, p.Code, p.Version, p)
		if e == nil && tag.RowsAffected() != 1 {
			return Conflict
		}
		return e
	})
}
func (d *DB) Activate(ctx context.Context, t, code string, version, expected int) error {
	return pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		if e := lockTenant(ctx, tx, t); e != nil {
			return e
		}
		var current int
		var exists bool
		if e := tx.QueryRow(ctx, `select coalesce((select version from active_policy where tenant=$1 and code=$2),0),exists(select 1 from policies where tenant=$1 and code=$2 and version=$3)`, t, code, version).Scan(&current, &exists); e != nil {
			return e
		}
		if !exists {
			return Missing
		}
		if current != expected {
			return Conflict
		}
		_, e := tx.Exec(ctx, `insert into active_policy values($1,$2,$3) on conflict(tenant,code) do update set version=excluded.version`, t, code, version)
		return e
	})
}
func (d *DB) Policies(ctx context.Context) error {
	for i := range d.Cfg.Keys {
		for _, p := range engine.Catalog() {
			t := Tenant(i)
			if e := d.Publish(ctx, t, p); e != nil {
				if !errors.Is(e, Conflict) {
					return e
				}
				var same bool
				if e = d.QueryRow(ctx, "select config=$3::jsonb from policies where tenant=$1 and code=$2 and version=1", t, p.Code, p).Scan(&same); e != nil {
					return e
				}
				if !same {
					return Conflict
				}
			}
			if e := d.Activate(ctx, t, p.Code, 1, 0); e != nil && !errors.Is(e, Conflict) {
				return e
			}
		}
	}
	return nil
}
