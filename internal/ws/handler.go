package ws

import (
	"configsync/internal/config"
	"context"
	"encoding/json"
	"net/http"

	"nhooyr.io/websocket"
)

type watchMessage struct {
	Watch []string `json:"watch"`
}

func Handler(store *config.Store, hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			InsecureSkipVerify: true,
		})
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")

		ctx := context.Background()
		hub.Add(conn, ctx)
		defer hub.Remove(conn)

		//Send initial config
		cfg := store.Get()
		payload, _ := json.Marshal(cfg)
		_ = conn.Write(ctx, websocket.MessageText, payload)

		for {
			_, msg, err := conn.Read(ctx)
			if err != nil {
				return
			}

			var watch watchMessage
			if err := json.Unmarshal(msg, &watch); err == nil && len(watch.Watch) > 0 {
				hub.SetWatch(conn, watch.Watch)
			}
		}
	}
}
