package gruby

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/syumai/go-ruby/rack"
)

func runJobs(ctx context.Context, h *rack.Handler, interval time.Duration, port int, secret string, log io.Writer) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	client := &http.Client{Transport: &http.Transport{}, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	var pending []byte
	attempts := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if len(pending) == 0 {
				data, err := h.Tick(ctx)
				if err != nil {
					if ctx.Err() == nil {
						fmt.Fprintln(log, "job:", err)
					}
					continue
				}
				if len(data) == 0 {
					continue
				}
				if port == 0 || len(data) > 65536 {
					fmt.Fprintln(log, "job delivery disabled or too large")
					continue
				}
				pending = data
			}
			req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("http://127.0.0.1:%d/inbox", port), bytes.NewReader(pending))
			if err != nil {
				return
			}
			req.Host = fmt.Sprintf("localhost:%d", port)
			req.Header.Set("Content-Type", "application/activity+json")
			req.Header.Set("Authorization", "Bearer "+secret)
			resp, err := client.Do(req)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode/100 != 2 {
					err = fmt.Errorf("inbox HTTP %d", resp.StatusCode)
				}
			}
			attempts++
			if err != nil {
				fmt.Fprintln(log, "job delivery:", err)
				if attempts < 5 {
					continue
				}
			}
			pending = nil
			attempts = 0
		}
	}
}
