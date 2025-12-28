package main

import (
	"configsync/internal/config"
	"configsync/internal/ws"
	"encoding/json"
	"log"
	"net/http"
)

type rollbackRequest struct {
	Version int `json:"version"`
}

func main() {

	store := config.NewStore()
	hub := ws.NewHub()

	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		cfg := store.Get()
		_ = json.NewEncoder(w).Encode(cfg)
	})

	http.HandleFunc("/config/update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if !config.RequireAPIKey(w, r) {
			return
		}

		var data map[string]string
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}

		updated, changed := store.Update(data)
		payload, _ := json.Marshal(updated)
		hub.BroadcastIfMatch(payload, changed)

		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/config/rollback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if !config.RequireAPIKey(w, r) {
			return
		}

		var req rollbackRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Version <= 0 {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}

		rolled, changed, ok := store.RollbackTo(req.Version)
		if !ok {
			http.Error(w, "unknwon version", http.StatusNotFound)
			return
		}

		payload, _ := json.Marshal(rolled)
		hub.BroadcastIfMatch(payload, changed)

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(rolled)
	})

	http.HandleFunc("/ws", ws.Handler(store, hub))

	log.Println("configsync running on :8087")
	log.Fatal(http.ListenAndServe(":8087", nil))
}
