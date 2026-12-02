package shell

import (
	"os"
	"path/filepath"
	"runtime"
)

type Session struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func DataRoot() string {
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
