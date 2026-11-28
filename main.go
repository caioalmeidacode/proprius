package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const appVersion = "1.0.0-alpha.1"

//go:embed web
var webFS embed.FS

//go:embed scripts/inventory.ps1
var inventoryScript string

//go:embed scripts/sensors.ps1
var sensorsScript string

type session struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func dataRoot() string {
	if d := os.Getenv("PROPRIUS_DATA"); d != "" {
		return d
	}
	if runtime.GOOS == "windows" {
		if ad := os.Getenv("LOCALAPPDATA"); ad != "" {
			return filepath.Join(ad, "Proprius")
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".proprius")
	}
	return "proprius-data"
}

func main() {
	noWindow := flag.Bool("no-window", false, "serve the interface without opening a window")
	flag.Parse()

	root := dataRoot()
	os.MkdirAll(root, 0o755)
	sessionPath := filepath.Join(root, "session.json")

	var prev session
	if b, err := os.ReadFile(sessionPath); err == nil && json.Unmarshal(b, &prev) == nil && prev.Port > 0 {
		c := http.Client{Timeout: 800 * time.Millisecond}
		if resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", prev.Port)); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				openWindow(root, fmt.Sprintf("http://127.0.0.1:%d/?t=%s", prev.Port, prev.Token))
				return
			}
		}
	}

	tb := make([]byte, 16)
	rand.Read(tb)
	token := hex.EncodeToString(tb)

	mux := http.NewServeMux()
	registerAPI(mux, token)
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".woff2") {
			w.Header().Set("Cache-Control", "public, max-age=31536000")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})

	ln, err := listenLocal()
	if err != nil {
		fatal("Não foi possível iniciar o servidor local:\n" + err.Error())
	}
	port := ln.Addr().(*net.TCPAddr).Port
	b, _ := json.Marshal(session{Port: port, Token: token})
	os.WriteFile(sessionPath, b, 0o600)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)

	go monitor.run()

	url := fmt.Sprintf("http://127.0.0.1:%d/?t=%s", port, token)
	if *noWindow {
		fmt.Println("Proprius:", url)
		select {}
	}
	openWindow(root, url)

	start := time.Now()
	for {
		time.Sleep(2 * time.Second)
		ever, idle := hub.Idle()
		if hub.Count() > 0 || (!ever && time.Since(start) < 90*time.Second) || (ever && idle < 6*time.Second) {
			continue
		}
		break
	}
	stopHelpers()
	os.Remove(sessionPath)
}

func listenLocal() (net.Listener, error) {
	for _, p := range []int{47650, 47651, 47652} {
		if ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err == nil {
			return ln, nil
		}
	}
	return net.Listen("tcp", "127.0.0.1:0")
}
