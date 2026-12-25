package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"proprius/internal/computer"
	"proprius/internal/hardware"
	"proprius/internal/overlay"
	"proprius/internal/pawnio"
	"proprius/internal/server"
)

func Register(mux *http.ServeMux, token string, monitor *hardware.Monitor, events *server.Hub, screen *overlay.Service) {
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
		server.WriteJSON(w, map[string]string{"app": "proprius"})
	})

	mux.HandleFunc("GET /api/inventory", auth(func(w http.ResponseWriter, r *http.Request) {
		server.WriteJSON(w, monitor.Inventory())
	}))

	mux.HandleFunc("POST /api/refresh", auth(func(w http.ResponseWriter, r *http.Request) {
		go monitor.LoadInventory()
		server.WriteJSON(w, map[string]bool{"ok": true})
	}))

	mux.HandleFunc("GET /api/computer", auth(func(w http.ResponseWriter, r *http.Request) {
		server.WriteJSON(w, computer.Current())
	}))

	mux.HandleFunc("POST /api/computer/name", auth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			server.WriteError(w, 400, "pedido inválido")
			return
		}
		n, err := computer.Rename(req.Name)
		if err != nil {
			server.WriteError(w, 400, err.Error())
			return
		}
		server.WriteJSON(w, n)
	}))

	mux.HandleFunc("POST /api/computer/restart", auth(func(w http.ResponseWriter, r *http.Request) {
		if err := computer.Restart(); err != nil {
			server.WriteError(w, 500, err.Error())
			return
		}
		server.WriteJSON(w, map[string]bool{"ok": true})
	}))

	mux.HandleFunc("POST /api/cpu-sensor", auth(func(w http.ResponseWriter, r *http.Request) {
		err := pawnio.Install()
		if err != nil && !errors.Is(err, pawnio.ErrRestart) {
			server.WriteError(w, 500, err.Error())
			return
		}
		server.WriteJSON(w, map[string]bool{"restart": err != nil})
	}))

	mux.HandleFunc("GET /api/overlay", auth(func(w http.ResponseWriter, r *http.Request) {
		server.WriteJSON(w, screen.Status())
	}))

	mux.HandleFunc("POST /api/overlay", auth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Active bool `json:"active"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			server.WriteError(w, 400, "pedido inválido")
			return
		}
		st, err := screen.Set(req.Active)
		if err != nil {
			server.WriteError(w, 500, err.Error())
			return
		}
		server.WriteJSON(w, st)
	}))

	mux.HandleFunc("POST /api/overlay/fix", auth(func(w http.ResponseWriter, r *http.Request) {
		st, err := screen.Fix()
		if err != nil {
			server.WriteError(w, 500, err.Error())
			return
		}
		server.WriteJSON(w, st)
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
