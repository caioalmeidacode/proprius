//go:build windows

package shell

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"

	"proprius/internal/win32"
)

const (
	taskName           = "Proprius"
	errorAlreadyExists = 183
	detachedProcess    = 0x00000008
	newProcessGroup    = 0x00000200
)

var (
	instanceKernel32 = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW = instanceKernel32.NewProc("CreateMutexW")
)

func Claim(name string) bool {
	h, _, err := procCreateMutexW.Call(0, 0, win32.PtrOf(win32.Utf16Ptr(`Local\Proprius.`+name)))
	if h == 0 {
		return false
	}
	return err != syscall.Errno(errorAlreadyExists)
}

func StartBackground(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: win32.CreateNoWindow | detachedProcess | newProcessGroup}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func schtasks(args ...string) ([]byte, error) {
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "schtasks.exe")
	if _, err := os.Stat(exe); err != nil {
		exe = "schtasks.exe"
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: win32.CreateNoWindow}
	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return out, errors.New(msg)
		}
	}
	return out, err
}

func startupRegistered() bool {
	_, err := schtasks("/Query", "/TN", taskName)
	return err == nil
}

func SetStartup(enabled bool, args ...string) error {
	if !enabled {
		if !startupRegistered() {
			return nil
		}
		_, err := schtasks("/Delete", "/TN", taskName, "/F")
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	u, err := user.Current()
	if err != nil {
		return err
	}
	f, err := os.CreateTemp("", "proprius-task-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(utf16File(taskXML(u.Username, exe, strings.Join(args, " "))))
	f.Close()
	if err != nil {
		return err
	}
	_, err = schtasks("/Create", "/TN", taskName, "/XML", f.Name(), "/F")
	return err
}

func xmlText(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func taskXML(account, exe, args string) string {
	return `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Proprius em segundo plano</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <UserId>` + xmlText(account) + `</UserId>
    </LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <UserId>` + xmlText(account) + `</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>false</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>4</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>` + xmlText(exe) + `</Command>
      <Arguments>` + xmlText(args) + `</Arguments>
    </Exec>
  </Actions>
</Task>
`
}

func utf16File(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2+len(u)*2)
	b[0], b[1] = 0xFF, 0xFE
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[2+i*2:], v)
	}
	return b
}
