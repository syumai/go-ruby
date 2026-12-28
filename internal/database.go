package internal

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"time"
)

type dbState struct {
	pools       map[string]*sql.DB
	ctx         context.Context
	connections map[int]*sql.Conn
	next        int
}

func (r *Reactor) SetDatabases(pools map[string]*sql.DB) {
	db := &r.files.(*guestFS).db
	db.pools = maps.Clone(pools)
	db.connections = make(map[int]*sql.Conn)
}

// Guest SQL can leave session state (including transactions) on the wire.
// Never return that state to a different VM or to the embedding host.
func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}

func (db *dbState) release() {
	for _, conn := range db.connections {
		discard(conn)
	}
}

type response = map[string]any

func (db *dbState) run(driver string, id int, action, query string, args []any) response {
	fail := func(msg string) response { return response{"error": msg} }
	if db.ctx == nil {
		return fail("database unavailable")
	}
	ctx, cancel := context.WithTimeout(db.ctx, 10*time.Second)
	defer cancel()
	if action == "connect" {
		pool := db.pools[driver]
		if pool == nil || (driver != "pg" && driver != "mysql2") {
			return fail("database not configured by host")
		}
		if len(db.connections) >= 8 {
			return fail("connection limit reached")
		}
		conn, err := pool.Conn(ctx)
		if err != nil {
			return fail("database connection failed")
		}
		db.next++
		db.connections[db.next] = conn
		return response{"id": db.next}
	}
	conn := db.connections[id]
	if conn == nil {
		return fail("connection closed")
	}
	if action == "close" {
		delete(db.connections, id)
		discard(conn)
		return response{}
	}
	for i, arg := range args {
		switch v := arg.(type) {
		case json.Number:
			if n, err := v.Int64(); err == nil {
				args[i] = n
			} else if f, err := v.Float64(); err == nil {
				args[i] = f
			} else {
				return fail("invalid number")
			}
		case map[string]any:
			encoded, ok := v["blob"].(string)
			if driver != "sqlite3" || !ok || len(v) != 1 {
				return fail("invalid SQL parameter")
			}
			blob, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				return fail("invalid SQLite blob")
			}
			args[i] = blob
		case nil, bool, string:
		default:
			return fail("invalid SQL parameter")
		}
	}
	if action == "exec" {
		res, err := conn.ExecContext(ctx, query, args...)
		if err != nil {
			return fail(err.Error())
		}
		affected, _ := res.RowsAffected()
		last, _ := res.LastInsertId()
		return response{"affected": affected, "last_id": last, "fields": []string{}, "rows": [][]any{}}
	}
	if action != "query" {
		return fail("invalid operation")
	}
	rows, err := conn.QueryContext(ctx, query, args...)
	if err != nil {
		return fail(err.Error())
	}
	defer rows.Close()
	fields, err := rows.Columns()
	if err != nil {
		return fail(err.Error())
	}
	data := [][]any{}
	size := 0
	for rows.Next() {
		values := make([]any, len(fields))
		dest := make([]any, len(fields))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return fail(err.Error())
		}
		for i, v := range values {
			if b, ok := v.([]byte); ok {
				if driver == "sqlite3" {
					v = response{"blob": base64.StdEncoding.EncodeToString(b)}
				} else {
					v = string(b)
				}
			}
			if v != nil && driver == "pg" {
				if flag, ok := v.(bool); ok {
					if flag {
						v = "t"
					} else {
						v = "f"
					}
				} else {
					v = fmt.Sprint(v)
				}
			}
			values[i] = v
		}
		encoded, err := json.Marshal(values)
		if err != nil {
			return fail("unsupported result type")
		}
		size += len(encoded)
		if len(data) >= 10000 || size > 8<<20 {
			return fail("SQL result limit exceeded")
		}
		data = append(data, values)
	}
	if err := rows.Err(); err != nil {
		return fail(err.Error())
	}
	return response{"rows": data, "fields": fields, "affected": len(data)}
}
