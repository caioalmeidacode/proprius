package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func registerAPI(mux *http.ServeMux, token string) {
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Proprius") != token && r.URL.Query().Get("t") != token {
				httpErr(w, 403, "não autorizado")
				return
			}
			h(w, r)
		}
	}

	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, map[string]string{"app": "proprius", "version": appVersion})
	})

	mux.HandleFunc("GET /api/inventory", auth(func(w http.ResponseWriter, r *http.Request) {
		writeOK(w, monitor.Inventory())
	}))

	mux.HandleFunc("POST /api/refresh", auth(func(w http.ResponseWriter, r *http.Request) {
		go monitor.loadInventory()
		writeOK(w, map[string]bool{"ok": true})
	}))

	mux.HandleFunc("GET /api/events", auth(func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			httpErr(w, 500, "stream indisponível")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch := hub.Subscribe()
		defer hub.Unsubscribe(ch)
		send := func(typ string, v any) {
			b, _ := json.Marshal(Event{Type: typ, Data: v})
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
		send("hello", map[string]string{"version": appVersion})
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

func writeOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
