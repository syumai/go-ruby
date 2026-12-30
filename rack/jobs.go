package rack

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
)

// Tick executes one due WASI::Jobs callback under the Rack worker lock.
// Deliver the optional result after releasing the worker so peers can call back.
func (h *Handler) Tick(ctx context.Context) ([]byte, error) {
	r, err := h.eval(ctx, `require 'wasi/jobs'; [WASI::Jobs.tick.to_s].pack('m0')`)
	if err != nil {
		return nil, err
	}
	if r.Exception != "" {
		return nil, errors.New(r.Exception)
	}
	var encoded string
	if err = json.Unmarshal([]byte(r.Value), &encoded); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(encoded)
}
