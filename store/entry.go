package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/edgecache/types"
)

// PutEntry 写入或更新一条缓存条目；键冲突时整体覆盖。
func (db *DB) PutEntry(ctx context.Context, e types.Entry) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO entries(
		key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(key) DO UPDATE SET
			layer=excluded.layer, value=excluded.value, ttl=excluded.ttl,
			expires=excluded.expires, created=excluded.created, updated=excluded.updated,
			hits=excluded.hits, generation=excluded.generation, pinned=excluded.pinned,
			etag=excluded.etag, seg=excluded.seg`,
		e.Key, e.Layer, e.Value, e.TTL, e.Expires, e.Created, e.Updated,
		e.Hits, e.Generation, pinned(e.Pinned), e.ETag, e.Segment)
	return err
}

// GetEntry 读取一条条目，缺失返回 ErrNotFound。
func (db *DB) GetEntry(ctx context.Context, key string) (types.Entry, error) {
	var e types.Entry
	var pin int
	err := db.sql.QueryRowContext(ctx, `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
		FROM entries WHERE key=?`, key).Scan(
		&e.Key, &e.Layer, &e.Value, &e.TTL, &e.Expires, &e.Created, &e.Updated,
		&e.Hits, &e.Generation, &pin, &e.ETag, &e.Segment)
	if err == sql.ErrNoRows {
		return e, types.ErrNotFound
	}
	e.Pinned = pin != 0
	return e, err
}

// DeleteEntry 删除一条条目，不存在不报错。
func (db *DB) DeleteEntry(ctx context.Context, key string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM entries WHERE key=?`, key)
	return err
}

// TouchEntry 仅更新命中数与更新时间，用于命中后的轻量写。
func (db *DB) TouchEntry(ctx context.Context, key, updated string, hits int64) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE entries SET hits=?, updated=? WHERE key=?`, hits, updated, key)
	return err
}

// ListEntries 返回全部条目，按创建时间升序。
func (db *DB) ListEntries(ctx context.Context) ([]types.Entry, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg
		FROM entries ORDER BY created`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Entry
	for rows.Next() {
		var e types.Entry
		var pin int
		if err := rows.Scan(&e.Key, &e.Layer, &e.Value, &e.TTL, &e.Expires, &e.Created, &e.Updated,
			&e.Hits, &e.Generation, &pin, &e.ETag, &e.Segment); err != nil {
			return nil, err
		}
		e.Pinned = pin != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

// CountEntries 返回条目总数。
func (db *DB) CountEntries(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM entries`).Scan(&n)
	return n, err
}

// CountByLayer 返回指定层级的条目数。
func (db *DB) CountByLayer(ctx context.Context, layer int) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM entries WHERE layer=?`, layer).Scan(&n)
	return n, err
}

func pinned(b bool) int {
	if b {
		return 1
	}
	return 0
}
