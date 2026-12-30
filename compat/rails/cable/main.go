// Exercise the actual Rails subscriber and broadcast path over two connections.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Second)
	defer stop()
	address := os.Args[1]
	dial := func(origin string) (*websocket.Conn, error) {
		c, _, err := websocket.Dial(ctx, "ws://"+address+"/cable", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{origin}}, Subprotocols: []string{"actioncable-v1-json"}})
		return c, err
	}
	if c, err := dial("https://other.invalid"); err == nil {
		c.CloseNow()
		panic("unexpected cross-origin upgrade")
	}
	read := func(c *websocket.Conn) map[string]any {
		for {
			var obj map[string]any
			check(wsjson.Read(ctx, c, &obj))
			if obj["type"] != "ping" {
				return obj
			}
		}
	}
	id := `{"channel":"RoomChannel"}`
	subscribe := func() *websocket.Conn {
		c, err := dial("http://" + address)
		check(err)
		if c.Subprotocol() != "actioncable-v1-json" || read(c)["type"] != "welcome" {
			panic("missing welcome")
		}
		check(wsjson.Write(ctx, c, map[string]string{"command": "subscribe", "identifier": id}))
		if read(c)["type"] != "confirm_subscription" {
			panic("subscription failed")
		}
		return c
	}
	a := subscribe()
	defer a.CloseNow()
	b := subscribe()
	defer b.CloseNow()
	data, _ := json.Marshal(map[string]string{"action": "speak", "text": "こんにちは"})
	check(wsjson.Write(ctx, a, map[string]string{"command": "message", "identifier": id, "data": string(data)}))
	for _, c := range []*websocket.Conn{a, b} {
		event := read(c)
		if event["identifier"] != id || event["message"].(map[string]any)["text"] != "こんにちは" {
			panic("unexpected broadcast")
		}
	}
	fmt.Println("PASS Action Cable origin, subscription and broadcast")
}
