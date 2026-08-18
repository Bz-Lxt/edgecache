package store

import (
	"context"

	"github.com/Bz-Lxt/edgecache/types"
)

// ScanEntries 按层级分页取条目：layer<=0 取全部层级，offset/limit 控制分页。
func (db *DB) ScanEntries(ctx context.Context, layer, offset, limit int) ([]types.Entry, error) {
	if db == nil || db.sql == nil {
		return nil, ErrClosed
	}
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 100
	}
	var rows scanRows
	if layer > 0 {
		q := `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
			FROM entries WHERE layer=? ORDER BY created LIMIT ? OFFSET ?`
		rs, err := db.sql.QueryContext(ctx, q, layer, limit, offset)
		if err != nil {
			return nil, err
		}
		rows = rs
	} else {
		q := `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
			FROM entries ORDER BY created LIMIT ? OFFSET ?`
		rs, err := db.sql.QueryContext(ctx, q, limit, offset)
		if err != nil {
			return nil, err
		}
		rows = rs
	}
	defer rows.Close()
	return scanCollect(rows)
}

// scanRows 抽象 *sql.Rows，便于 ScanEntries 与测试复用。
type scanRows interface {
	Close() error
	Next() bool
	Scan(...any) error
	Err() error
}

// scanCollect 把游标扫成条目切片，复用 entryScan。
func scanCollect(rows scanRows) ([]types.Entry, error) {
	var out []types.Entry
	for rows.Next() {
		var e types.Entry
		var pin int
		if err := rows.Scan(&e.Key, &e.Layer, &e.Value, &e.TTL, &e.Expires,
			&e.Created, &e.Updated, &e.Hits, &e.Generation, &pin, &e.ETag, &e.Segment); err != nil {
			return nil, err
		}
		e.Pinned = pin != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

// EntriesByGeneration 返回指定世代的条目，按创建时间升序。
func (db *DB) EntriesByGeneration(ctx context.Context, gen uint64) ([]types.Entry, error) {
	if db == nil || db.sql == nil {
		return nil, ErrClosed
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
		FROM entries WHERE generation=? ORDER BY created`, gen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCollect(rows)
}

// PinnedEntries 返回所有被钉住的条目。
func (db *DB) PinnedEntries(ctx context.Context) ([]types.Entry, error) {
	if db == nil || db.sql == nil {
		return nil, ErrClosed
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
		FROM entries WHERE pinned<>0 ORDER BY created`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCollect(rows)
}

// EntriesByLayer 是 CountByLayer 的别名语义，返回某层的全部条目。
func (db *DB) EntriesByLayer(ctx context.Context, layer int) ([]types.Entry, error) {
	if db == nil || db.sql == nil {
		return nil, ErrClosed
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
		FROM entries WHERE layer=? ORDER BY created`, layer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCollect(rows)
}

// ExpiredEntries 返回 expires 非空且早于 now 串的条目（按字符串比较，与 clock.Format 一致）。
func (db *DB) ExpiredEntries(ctx context.Context, now string) ([]types.Entry, error) {
	if db == nil || db.sql == nil {
		return nil, ErrClosed
	}
	if now == "" {
		return nil, nil
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
		FROM entries WHERE expires<>'' AND expires<? ORDER BY expires`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCollect(rows)
}

// EntryKeys 返回全部条目的键，按创建时间升序，便于批量预热与失效枚举。
func (db *DB) EntryKeys(ctx context.Context) ([]string, error) {
	if db == nil || db.sql == nil {
		return nil, ErrClosed
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key FROM entries ORDER BY created`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
