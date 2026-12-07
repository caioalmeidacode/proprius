package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"proprius/internal/api"
	"proprius/internal/computer"
	"proprius/internal/fan"
	"proprius/internal/hardware"
	"proprius/internal/server"
	"proprius/internal/shell"
	"proprius/web"
)

func main() {
	noWindow := flag.Bool("no-window", false, "serve the interface without opening a window")
	fanMode := flag.Bool("fan", false, "keep the graphics card fans on the saved curve, without a window")
	flag.Parse()

	root := shell.DataRoot()
	os.MkdirAll(root, 0o755)
	if *fanMode {
		if shell.Claim("fan") {
			fan.Run(root, fan.Actions{Shutdown: computer.Shutdown, Abort: computer.AbortShutdown})
		}
		return
	}
	sessionPath := filepath.Join(root, "session.json")

	var prev shell.Session
	if b, err := os.ReadFile(sessionPath); err == nil && json.Unmarshal(b, &prev) == nil && prev.Port > 0 {
		c := http.Client{Timeout: 800 * time.Millisecond}
		if resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", prev.Port)); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				shell.OpenWindow(root, fmt.Sprintf("http://127.0.0.1:%d/?t=%s", prev.Port, prev.Token))
				return
			}
		}
	}

	tb := make([]byte, 16)
	rand.Read(tb)
	token := hex.EncodeToString(tb)

	mux := http.NewServeMux()
	events := server.NewHub()
	monitor := hardware.NewMonitor(events)
	fans := fan.Service{
		Root:    root,
		Startup: func(on bool) error { return shell.SetStartup(on, "-fan") },
		Spawn:   func() error { return shell.StartBackground("-fan") },
	}
	go fans.Resume()
	api.Register(mux, token, monitor, events, fans)
	files := http.FileServer(http.FS(web.Files))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".woff2") {
			w.Header().Set("Cache-Control", "public, max-age=31536000")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})

	ln, err := server.Listen()
	if err != nil {
		shell.Fatal("Não foi possível iniciar o servidor local:\n" + err.Error())
	}
	port := ln.Addr().(*net.TCPAddr).Port
	b, _ := json.Marshal(shell.Session{Port: port, Token: token})
	os.WriteFile(sessionPath, b, 0o600)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)

	go monitor.Run()

	url := fmt.Sprintf("http://127.0.0.1:%d/?t=%s", port, token)
	if *noWindow {
		fmt.Println("Proprius:", url)
		select {}
	}
	shell.OpenWindow(root, url)

	start := time.Now()
	for {
		time.Sleep(2 * time.Second)
		ever, idle := events.Idle()
		if events.Count() > 0 || (!ever && time.Since(start) < 90*time.Second) || (ever && idle < 6*time.Second) {
			continue
		}
		break
	}
	hardware.StopHelpers()
	os.Remove(sessionPath)
}
