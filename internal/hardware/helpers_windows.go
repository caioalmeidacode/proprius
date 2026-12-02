//go:build windows

package hardware

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"

	"proprius/internal/win32"
	"proprius/scripts"
)

var helpers struct {
	sync.Mutex
	sensors *exec.Cmd
	stopped bool
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: win32.CreateNoWindow}
}

func powershell(ctx context.Context, script string) *exec.Cmd {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(exe); err != nil {
		exe = "powershell.exe"
	}
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	hideWindow(cmd)
	return cmd
}

func runInventoryScript() (rawInventory, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	out, err := powershell(ctx, scripts.Inventory).Output()
	var raw rawInventory
	if len(out) == 0 {
		if err == nil {
			err = errors.New("o PowerShell não devolveu dados")
		}
		return raw, errors.New("não foi possível ler o inventário do Windows: " + err.Error())
	}
	if err := decodeJSON(out, &raw); err != nil {
		return raw, errors.New("inventário do Windows ilegível: " + err.Error())
	}
	return raw, nil
}

func runSlowSensors(set func(slowSensors)) {
	script := "$parentPid = " + strconv.Itoa(os.Getpid()) + "\n" + scripts.Sensors
	for {
		helpers.Lock()
		if helpers.stopped {
			helpers.Unlock()
			return
		}
		cmd := powershell(context.Background(), script)
		stdout, err := cmd.StdoutPipe()
		if err == nil {
			err = cmd.Start()
		}
		if err != nil {
			helpers.Unlock()
			return
		}
		helpers.sensors = cmd
		helpers.Unlock()
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1<<20), 8<<20)
		for sc.Scan() {
			var s slowSensors
			if decodeJSON(sc.Bytes(), &s) == nil {
				set(s)
			}
		}
		cmd.Wait()
		time.Sleep(15 * time.Second)
	}
}

func nvidiaSMI() string {
	for _, p := range []string{
		filepath.Join(os.Getenv("SystemRoot"), "System32", "nvidia-smi.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe"),
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func runNvidia(set func([]NvidiaGPU)) {
	exe := nvidiaSMI()
	if exe == "" {
		return
	}
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		cmd := exec.CommandContext(ctx, exe, "--query-gpu="+nvidiaQuery, "--format=csv,noheader,nounits")
		hideWindow(cmd)
		out, err := cmd.Output()
		cancel()
		if err == nil {
			set(parseNvidia(string(out)))
		}
		time.Sleep(2 * time.Second)
	}
}

func StopHelpers() {
	helpers.Lock()
	defer helpers.Unlock()
	helpers.stopped = true
	if helpers.sensors != nil && helpers.sensors.Process != nil {
		helpers.sensors.Process.Kill()
	}
}
