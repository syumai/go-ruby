package rack

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
)

//go:embed cable.rb
var cableBridge string

func (h *Handler) serveCable(w http.ResponseWriter, req *http.Request, env []byte) {
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	id := hex.EncodeToString(makeRandomID())
	code := fmt.Sprintf("GoRack::Cable.open(GoRack.instance_variable_get(:@app),'%s',JSON.parse('%s'.unpack1('m0')))", id, base64.StdEncoding.EncodeToString(env))
	r, err := h.eval(ctx, code)
	if err != nil || r.Exception != "" || r.Value != "true" {
		http.Error(w, "Cable connection rejected", http.StatusForbidden)
		return
	}
	defer func() {
		end, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		h.eval(end, fmt.Sprintf("GoRack::Cable.step('%s',:close)", id))
	}()
	conn, err := websocket.Accept(w, req, &websocket.AcceptOptions{Subprotocols: []string{"actioncable-v1-json"}})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(65536)
	input := make(chan []byte)
	go func() {
		defer close(input)
		for {
			typ, msg, e := conn.Read(ctx)
			if e != nil || typ != websocket.MessageText || !utf8.Valid(msg) {
				return
			}
			select {
			case input <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()
	poll := time.NewTicker(100 * time.Millisecond)
	defer poll.Stop()
	cmd := "start"
	var msg []byte
	for {
		closed, frames, e := h.cableStep(ctx, id, cmd, msg)
		if e != nil {
			return
		}
		for _, frame := range frames {
			timeout, stop := context.WithTimeout(ctx, 5*time.Second)
			e = conn.Write(timeout, websocket.MessageText, []byte(frame))
			stop()
			if e != nil {
				return
			}
		}
		if closed {
			return
		}
		select {
		case <-h.done:
			return
		case <-ctx.Done():
			return
		case <-poll.C:
			cmd, msg = "tick", nil
		case data, ok := <-input:
			if !ok {
				return
			}
			cmd, msg = "message", data
		}
	}
}

func makeRandomID() []byte {
	var id [16]byte
	rand.Read(id[:])
	return id[:]
}

func (h *Handler) cableStep(ctx context.Context, id, cmd string, msg []byte) (bool, []string, error) {
	r, err := h.eval(ctx, fmt.Sprintf("GoRack::Cable.step('%s',:%s,'%s'.unpack1('m0'))", id, cmd, base64.StdEncoding.EncodeToString(msg)))
	if err != nil {
		return false, nil, err
	}
	if r.Exception != "" {
		return false, nil, errors.New(r.Exception)
	}
	var encoded string
	if err = json.Unmarshal([]byte(r.Value), &encoded); err != nil {
		return false, nil, err
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return false, nil, err
	}
	var closed bool
	var frames []string
	tuple := []any{&closed, &frames}
	err = json.Unmarshal(data, &tuple)
	return closed, frames, err
}
