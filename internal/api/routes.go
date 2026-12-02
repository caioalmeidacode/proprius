package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"proprius/internal/hardware"
	"proprius/internal/server"
)

func Register(mux *http.ServeMux, token, version string, monitor *hardware.Monitor, events *server.Hub) {
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Proprius") != token && r.URL.Query().Get("t") != token {
				server.WriteError(w, 403, "não autorizado")
				return
			}
			h(w, r)
		}
	}

	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		server.WriteJSON(w, map[string]string{"app": "proprius", "version": version})
	})

	mux.HandleFunc("GET /api/inventory", auth(func(w http.ResponseWriter, r *http.Request) {
		server.WriteJSON(w, monitor.Inventory())
	}))

	mux.HandleFunc("POST /api/refresh", auth(func(w http.ResponseWriter, r *http.Request) {
		go monitor.LoadInventory()
		server.WriteJSON(w, map[string]bool{"ok": true})
	}))

	mux.HandleFunc("GET /api/events", auth(func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			server.WriteError(w, 500, "stream indisponível")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch := events.Subscribe()
		defer events.Unsubscribe(ch)
		send := func(typ string, v any) {
			b, _ := json.Marshal(server.Event{Type: typ, Data: v})
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
		send("hello", map[string]string{"version": version})
		if inv := monitor.Inventory(); inv.Ready {
			send("inventory", inv)
		}
		if l := monitor.Live(); l.T > 0 {
			send("live", l)
		}
		keep := time.NewTicker(15 * time.Second)
		defer keep.Stop()
		for {
			select {
			case b := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", b)
				fl.Flush()
			case <-keep.C:
				fmt.Fprint(w, ": keep\n\n")
				fl.Flush()
			case <-r.Context().Done():
				return
			}
		}
	}))
}
