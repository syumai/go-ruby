package internal

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"reflect"
	"strings"

	"github.com/syumai/rubywasm2go"
	"github.com/ugorji/go/codec"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// A normal or custom reactor must fail to compile in this profile.
const _ = wasm2go.NoExternalGems

func (f *guestFS) extension(q serviceRequest) response {
	switch q.Op {
	case "password":
		return password(q.Action, q.Secret, q.Hash, q.Cost)
	case "msgpack":
		return messagePack(q.Action, q.Payload)
	case "sql":
		if q.Driver == "sqlite3" && q.Action == "connect" {
			db := &f.db
			if db.ctx == nil || len(db.connections) >= 8 {
				return response{"error": "SQLite connection unavailable"}
			}
			c, err := memoryDatabase(db.ctx)
			if err != nil {
				return response{"error": err.Error()}
			}
			db.next++
			db.connections[db.next] = c
			return response{"id": db.next}
		}
	}
	return nil
}

// Never pass a guest-controlled file name, URI or connection option to SQLite.
// The authorizer runs for every compiled statement, including nested SQL.
func memoryDatabase(ctx context.Context) (*sql.Conn, error) {
	pool, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	// Keep only the dedicated physical connection for this guest.
	defer pool.Close()
	c, err := pool.Conn(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = c.ExecContext(ctx, "PRAGMA temp_store=MEMORY; PRAGMA max_page_count=8192; PRAGMA trusted_schema=OFF"); err == nil {
		_, err = sqlite.Limit(c, sqlite3.SQLITE_LIMIT_LENGTH, 8<<20)
	}
	if err == nil {
		err = c.Raw(func(driver any) error {
			auth, ok := driver.(sqlite.AuthorizerRegisterer)
			if !ok {
				return errors.New("SQLite authorizer unavailable")
			}
			return auth.RegisterAuthorizer(func(action sqlite.AuthorizerActionCode, _, fn, _, _ string) sqlite.AuthorizerReturnCode {
				switch action {
				case sqlite.AuthAttach, sqlite.AuthDetach, sqlite.AuthPragma, sqlite.AuthCreateVTable, sqlite.AuthDropVTable:
					return sqlite.AuthorizerDeny
				case sqlite.AuthFunction:
					switch strings.ToLower(fn) {
					case "load_extension", "readfile", "writefile", "fts3_tokenizer":
						return sqlite.AuthorizerDeny
					}
				}
				return sqlite.AuthorizerOK
			})
		})
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func messagePack(action, payload string) response {
	bad := response{"error": "invalid or unsupported MessagePack value"}
	if len(payload) > 1<<20 {
		return bad
	}
	var h codec.MsgpackHandle
	h.MapType = reflect.TypeOf(map[string]any{})
	h.MaxDepth = 64
	h.MaxInitLen = 256
	h.WriteExt = true
	h.RawToString = true
	var value any
	switch action {
	case "pack":
		var j codec.JsonHandle
		j.MapType = h.MapType
		j.MaxDepth = 64
		if codec.NewDecoderBytes([]byte(payload), &j).Decode(&value) != nil {
			return bad
		}
		var data []byte
		if codec.NewEncoderBytes(&data, &h).Encode(value) != nil {
			return bad
		}
		return response{"data": base64.StdEncoding.EncodeToString(data)}
	case "unpack":
		data, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return bad
		}
		d := codec.NewDecoderBytes(data, &h)
		if d.Decode(&value) != nil || d.NumBytesRead() != len(data) {
			return bad
		}
		return response{"value": value}
	}
	return bad
}
